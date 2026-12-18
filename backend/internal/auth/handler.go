package auth

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type Handler struct {
	users    Users
	sessions *Manager
	karyawan KaryawanSync // opsional: mencatat user Karyawan di daftar karyawan
}

// KaryawanSync dipanggil setelah user dibuat/diubah dengan sub-role Karyawan.
// Diisi dari main.go lewat SetKaryawanSync (paket master), supaya auth tidak mengimpor master.
type KaryawanSync interface {
	PastikanKaryawan(username, nama string) error
}

func NewHandler(u Users, s *Manager) *Handler {
	return &Handler{users: u, sessions: s}
}

// SetKaryawanSync memasang penyinkron data karyawan untuk user ber-sub-role Karyawan.
func (h *Handler) SetKaryawanSync(k KaryawanSync) {
	h.karyawan = k
}

// sinkronKaryawan memastikan user ber-sub-role Karyawan punya data di daftar karyawan.
func (h *Handler) sinkronKaryawan(u User) error {
	if h.karyawan == nil || u.SubRole != SubRoleKaryawan {
		return nil
	}
	return h.karyawan.PastikanKaryawan(u.Username, u.Name)
}

// Profile adalah data user yang dikirim ke frontend, termasuk hak aksesnya.
type Profile struct {
	Kode        string   `json:"kode"`
	Username    string   `json:"username"`
	Name        string   `json:"name"`
	Role        string   `json:"role"`
	SubRole     string   `json:"subrole"`
	SubRoleNama string   `json:"subrole_nama"`
	RoleNama    string   `json:"role_nama"`
	Akses       []string `json:"akses"`
	Kelola      bool     `json:"kelola"`
	// KelolaData: data master yang boleh dikelola role ini (mis. "karyawan" untuk Admin SDM).
	KelolaData []string `json:"kelola_data"`
	// WarnaSidebar: warna sidebar pilihan user (#rrggbb), kosong = bawaan (lihat tema.go).
	WarnaSidebar string `json:"warna_sidebar"`
}

func profileOf(u User) Profile {
	r, _ := EfektifRole(u) // akses sudah menggabungkan sub-role
	sub, _ := SubRoleByKode(u.SubRole)
	akses := r.Akses
	if akses == nil {
		akses = []string{}
	}
	return Profile{Kode: u.Kode, Username: u.Username, Name: u.Name, Role: u.Role, RoleNama: r.Nama, SubRole: u.SubRole, SubRoleNama: sub.Nama, Akses: akses, Kelola: r.Kelola, KelolaData: r.KelolaData, WarnaSidebar: warnaOf(u.WarnaSidebar)}
}

type userCtxKey struct{}

// Protect mewajibkan sesi valid DAN user yang masih ada. User yang dihapus
// langsung kehilangan akses; perubahan role langsung berlaku.
func (h *Handler) Protect(next http.Handler) http.Handler {
	return h.sessions.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := h.users.Get(usernameFrom(r))
		if err != nil && !errors.Is(err, ErrUserNotFound) {
			writeErr(w, err)
			return
		}
		if err != nil {
			h.sessions.Clear(w)
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Sesi tidak valid, silakan login ulang"})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userCtxKey{}, u)))
	}))
}

// CurrentUser mengembalikan user yang sedang login (hanya di dalam Protect).
func CurrentUser(r *http.Request) (User, bool) {
	u, ok := r.Context().Value(userCtxKey{}).(User)
	return u, ok
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	u, err := h.users.Authenticate(req.Username, req.Password)
	if errors.Is(err, ErrBadLogin) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": ErrBadLogin.Error()})
		return
	} else if err != nil {
		writeErr(w, err)
		return
	}
	h.sessions.Issue(w, u.Username)
	writeJSON(w, http.StatusOK, profileOf(u))
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	h.sessions.Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, _ := CurrentUser(r)
	writeJSON(w, http.StatusOK, profileOf(u))
}

// ---- Kelola user (khusus role dengan Kelola = true) ----

type userRequest struct {
	Username string  `json:"username"`
	Nama     string  `json:"nama"`
	Role     string  `json:"role"`
	Password string  `json:"password"`
	Subrole  *string `json:"subrole"` // nil = tidak diubah; "" = hapus sub-role
}

const minPassword = 8

func (h *Handler) requireManager(w http.ResponseWriter, r *http.Request) (User, bool) {
	u, _ := CurrentUser(r)
	if !CanManage(u) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses untuk mengelola user"})
		return u, false
	}
	return u, true
}

func decodeUser(w http.ResponseWriter, r *http.Request) (userRequest, bool) {
	var req userRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return req, false
	}
	if req.Password != "" && len(req.Password) < minPassword {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Kata sandi minimal 8 karakter"})
		return req, false
	}
	return req, true
}

func writeErr(w http.ResponseWriter, err error) {
	var ie InputError
	status := http.StatusInternalServerError
	switch {
	case errors.As(err, &ie):
		status = http.StatusBadRequest
	case errors.Is(err, ErrUserNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrUserExists), errors.Is(err, ErrLastAdmin):
		status = http.StatusConflict
	default:
		// Jangan tampilkan detail kesalahan server/database ke pengguna.
		log.Printf("kesalahan server: %v", err)
		writeJSON(w, status, map[string]string{"error": "Terjadi kesalahan di server. Coba lagi nanti."})
		return
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

// CreateUser: POST /api/users {username, nama, role, password}
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	req, ok := decodeUser(w, r)
	if !ok {
		return
	}
	if err := h.users.Create(req.Username, req.Password, req.Nama, req.Role); err != nil {
		writeErr(w, err)
		return
	}
	if req.Subrole != nil {
		if err := h.users.SetSubRole(req.Username, *req.Subrole); err != nil {
			writeErr(w, err)
			return
		}
	}
	u, err := h.users.Get(req.Username)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.sinkronKaryawan(u); err != nil {
		_ = h.users.Delete(u.Username) // jangan ada user Karyawan tanpa data karyawan
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, profileOf(u))
}

// UpdateUser: PUT /api/users/{username} {nama, role, password?}
func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	me, ok := h.requireManager(w, r)
	if !ok {
		return
	}
	req, ok := decodeUser(w, r)
	if !ok {
		return
	}
	target := normUsername(r.PathValue("username"))
	if target == me.Username {
		if rk, _ := RoleByKode(req.Role); rk.Kode != me.Role {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tidak bisa mengubah role akun sendiri"})
			return
		}
	}
	if err := h.users.Update(target, req.Nama, req.Role, req.Password); err != nil {
		writeErr(w, err)
		return
	}
	if req.Subrole != nil {
		if err := h.users.SetSubRole(target, *req.Subrole); err != nil {
			writeErr(w, err)
			return
		}
	}
	u, _ := h.users.Get(target)
	if err := h.sinkronKaryawan(u); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profileOf(u))
}

// DeleteUser: DELETE /api/users/{username}
func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	me, ok := h.requireManager(w, r)
	if !ok {
		return
	}
	target := normUsername(r.PathValue("username"))
	if target == me.Username {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tidak bisa menghapus akun sendiri"})
		return
	}
	if err := h.users.Delete(target); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
