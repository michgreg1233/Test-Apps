package auth

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// Users adalah penyimpanan akun. Ada dua implementasi:
//   - UserStore (memori, hilang saat server dimulai ulang), dipakai bila DATABASE_URL kosong
//   - PGUsers (PostgreSQL), dipakai bila DATABASE_URL diisi
type Users interface {
	Create(username, password, name, role string) error
	Update(username, name, role, password string) error
	Delete(username string) error
	Authenticate(username, password string) (User, error) // ErrBadLogin bila salah
	Get(username string) (User, error)                    // ErrUserNotFound bila tidak ada
	List() ([]User, error)
	SetFoto(username, foto string) error // foto "" = hapus
	GetFoto(username string) (string, error)
	SetWarnaSidebar(username, warna string) error // warna harus sudah lolos ValidWarna
	SetSubRole(username, subrole string) error    // subrole "" = tidak punya sub-role
}

// User adalah akun pengguna aplikasi.
type User struct {
	Kode         string `json:"kode"` // otomatis: awalan role + nomor urut, mis. KEU-001
	Username     string `json:"username"`
	Name         string `json:"name"`
	Role         string `json:"role"`
	SubRole      string `json:"subrole"` // sub-role tambahan (mis. KARYAWAN), kosong = tidak ada
	passwordHash []byte
	foto         string // data URL foto profil; tidak ikut JSON daftar user
	WarnaSidebar string // warna sidebar pilihan user (#rrggbb), kosong = bawaan; dikirim lewat Profile
}

// InputError adalah kesalahan isian dari pengguna (HTTP 400).
type InputError string

func (e InputError) Error() string { return string(e) }

var (
	ErrUserExists   = errors.New("Username sudah dipakai")
	ErrUserNotFound = errors.New("User tidak ditemukan")
	ErrLastAdmin    = errors.New("Harus tetap ada minimal satu user dengan role Asisten Direktur")
	ErrBadLogin     = errors.New("Username atau kata sandi salah")
)

var usernameRe = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)

// UserStore menyimpan user di memori.
type UserStore struct {
	mu    sync.RWMutex
	users map[string]*User
	seq   map[string]int // nomor urut terakhir per awalan role (tidak dipakai ulang)
}

func NewUserStore() *UserStore {
	return &UserStore{users: map[string]*User{}, seq: map[string]int{}}
}

// nextKode membuat kode user berikutnya untuk role. Harus dipanggil saat s.mu terkunci.
func (s *UserStore) nextKode(role string) string {
	prefix := rolePrefix(role)
	s.seq[prefix]++
	return formatKode(prefix, s.seq[prefix])
}

func normUsername(u string) string { return strings.ToLower(strings.TrimSpace(u)) }

func rolePrefix(role string) string {
	r, _ := RoleByKode(role)
	if r.Prefix == "" {
		return r.Kode
	}
	return r.Prefix
}

func formatKode(prefix string, n int) string { return fmt.Sprintf("%s-%03d", prefix, n) }

// prepareNew memvalidasi isian user baru dan membuat hash kata sandi.
func prepareNew(username, password, name, role string) (string, string, string, []byte, error) {
	username = normUsername(username)
	if !usernameRe.MatchString(username) {
		return "", "", "", nil, InputError("Username harus 3–32 karakter: huruf kecil, angka, titik, garis bawah, atau tanda minus")
	}
	name, role, err := checkFields(name, role)
	if err != nil {
		return "", "", "", nil, err
	}
	if password == "" {
		return "", "", "", nil, InputError("Kata sandi wajib diisi")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return username, name, role, hash, err
}

// prepareUpdate memvalidasi isian ubah user; hash nil berarti kata sandi tidak diganti.
func prepareUpdate(name, role, password string) (string, string, []byte, error) {
	name, role, err := checkFields(name, role)
	if err != nil || password == "" {
		return name, role, nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return name, role, hash, err
}

func checkFields(name, role string) (string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", InputError("Nama wajib diisi")
	}
	if len(name) > 100 {
		return "", "", InputError("Nama maksimal 100 karakter")
	}
	r, ok := RoleByKode(role)
	if !ok {
		return "", "", InputError("Role tidak dikenal")
	}
	return name, r.Kode, nil
}

// Create menambah user baru. Gagal bila username sudah ada.
func (s *UserStore) Create(username, password, name, role string) error {
	username, name, role, hash, err := prepareNew(username, password, name, role)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[username]; ok {
		return ErrUserExists
	}
	s.users[username] = &User{Kode: s.nextKode(role), Username: username, Name: name, Role: role, passwordHash: hash}
	return nil
}

// Update mengubah nama, role, dan (bila tidak kosong) kata sandi user.
// Bila role berubah, user mendapat kode baru sesuai awalan role barunya.
func (s *UserStore) Update(username, name, role, password string) error {
	username = normUsername(username)
	name, role, hash, err := prepareUpdate(name, role, password)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.users[username]
	if !ok {
		return ErrUserNotFound
	}
	if old.Role == RoleAdmin && role != RoleAdmin && s.countAdmins() <= 1 {
		return ErrLastAdmin
	}
	if hash == nil {
		hash = old.passwordHash
	}
	kode := old.Kode
	if role != old.Role {
		kode = s.nextKode(role) // kode mengikuti role baru
	}
	s.users[username] = &User{Kode: kode, Username: username, Name: name, Role: role, SubRole: old.SubRole, passwordHash: hash, WarnaSidebar: old.WarnaSidebar}
	return nil
}

// Delete menghapus user. Admin terakhir tidak bisa dihapus.
func (s *UserStore) Delete(username string) error {
	username = normUsername(username)
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[username]
	if !ok {
		return ErrUserNotFound
	}
	if u.Role == RoleAdmin && s.countAdmins() <= 1 {
		return ErrLastAdmin
	}
	delete(s.users, username)
	return nil
}

// countAdmins harus dipanggil saat s.mu terkunci.
func (s *UserStore) countAdmins() int {
	n := 0
	for _, u := range s.users {
		if u.Role == RoleAdmin {
			n++
		}
	}
	return n
}

// dummyHash dipakai agar waktu respons sama saat username tidak ditemukan.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

func (s *UserStore) Authenticate(username, password string) (User, error) {
	s.mu.RLock()
	u, ok := s.users[normUsername(username)]
	s.mu.RUnlock()
	if !ok {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return User{}, ErrBadLogin
	}
	if bcrypt.CompareHashAndPassword(u.passwordHash, []byte(password)) != nil {
		return User{}, ErrBadLogin
	}
	return *u, nil
}

func (s *UserStore) Get(username string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[normUsername(username)]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return *u, nil
}

// List mengembalikan semua pengguna, urut berdasarkan username.
func (s *UserStore) List() ([]User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]User, 0, len(s.users))
	for _, u := range s.users {
		out = append(out, *u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Username < out[j].Username })
	return out, nil
}

// SetFoto menyimpan foto profil user (memori).
func (s *UserStore) SetFoto(username, foto string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[normUsername(username)]
	if !ok {
		return ErrUserNotFound
	}
	u.foto = foto
	return nil
}

// GetFoto mengembalikan foto profil user (memori).
func (s *UserStore) GetFoto(username string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[normUsername(username)]
	if !ok {
		return "", ErrUserNotFound
	}
	return u.foto, nil
}

// SetWarnaSidebar menyimpan warna sidebar user (memori).
func (s *UserStore) SetWarnaSidebar(username, warna string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[normUsername(username)]
	if !ok {
		return ErrUserNotFound
	}
	u.WarnaSidebar = warna
	return nil
}

// checkSubRole memastikan sub-role kosong atau dikenal.
func checkSubRole(subrole string) (string, error) {
	subrole = strings.ToUpper(strings.TrimSpace(subrole))
	if subrole == "" {
		return "", nil
	}
	if _, ok := SubRoleByKode(subrole); !ok {
		return "", InputError("Sub-role tidak dikenal")
	}
	return subrole, nil
}

// SetSubRole menyimpan sub-role user (memori).
func (s *UserStore) SetSubRole(username, subrole string) error {
	subrole, err := checkSubRole(subrole)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[normUsername(username)]
	if !ok {
		return ErrUserNotFound
	}
	u.SubRole = subrole
	return nil
}
