package auth

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// Izin per user (Daftar User › Izin): centang kelola data, seperti "Kelola karyawan". Bila ada, daftar ini
// menggantikan izin kelola bawaan role user itu. Izin gaji hanya boleh untuk Admin dan Manajer SDM.
// Disimpan di tabel user_izin (PostgreSQL). Izin "Kelola" penuh (kelola user dan semua data) tidak bisa diberikan di sini.

// IzinKelola: data yang boleh dikelola lewat izin per user, beserta keterangannya untuk layar.
var IzinKelola = []struct{ Kode, Label string }{
	{"karyawan", "Kelola data karyawan (termasuk akun login)"},
	{"sarana", "Kelola sarana prasarana"},
	{"gaji", "Kelola gaji (hanya Admin dan Manajer SDM)"},
	{"pengajuan", "Kelola pengajuan pelayanan"},
	{"bank", "Kelola Daftar Bank"},
	{"area-pelayanan", "Kelola Daftar Area Pelayanan"},
	{"unit-pelayanan", "Kelola Daftar Unit Pelayanan"},
	{"mitra", "Kelola Daftar Mitra"},
	{"account-officer", "Kelola Daftar Account Officer"},
	{"verifikasi-periksa", "Periksa pengajuan di Daftar Verifikasi"},
	{"verifikasi-setujui", "Setujui pengajuan di Daftar Verifikasi"},
	{"komite-setujui", "Setujui pengajuan di Daftar Komite"},
}

// roleBolehGaji: role yang boleh mengelola gaji (sama dengan aturan tanpaGaji).
var roleBolehGaji = map[string]bool{RoleAdmin: true, "MANAJER_SDM": true, "MANAGER_SDM_SARANA": true, "MANAGER_KEUANGAN": true}

var (
	izinUserMu     sync.RWMutex
	izinUserUbahan = map[string][]string{}
	simpanIzinUser = func(username string, izin []string) error { return nil }
	hapusIzinUser  = func(username string) error { return nil }
)

func izinUserDari(username string) ([]string, bool) {
	izinUserMu.RLock()
	defer izinUserMu.RUnlock()
	a, ok := izinUserUbahan[normUsername(username)]
	if !ok {
		return nil, false
	}
	return append([]string{}, a...), true
}

// bersihkanIzin memastikan hanya izin yang dikenal yang tersimpan, tanpa duplikat.
func bersihkanIzin(izin []string) ([]string, error) {
	dikenal := map[string]bool{}
	for _, p := range IzinKelola {
		dikenal[p.Kode] = true
	}
	bersih := []string{}
	seen := map[string]bool{}
	for _, i := range izin {
		i = strings.ToLower(strings.TrimSpace(i))
		if !dikenal[i] {
			return nil, InputError("Izin " + i + " tidak dikenal")
		}
		if !seen[i] {
			seen[i] = true
			bersih = append(bersih, i)
		}
	}
	return bersih, nil
}

// UbahIzinUser menyimpan izin khusus untuk satu user.
func UbahIzinUser(username string, izin []string) error {
	username = normUsername(username)
	bersih, err := bersihkanIzin(izin)
	if err != nil {
		return err
	}
	izinUserMu.Lock()
	defer izinUserMu.Unlock()
	lama, ada := izinUserUbahan[username]
	izinUserUbahan[username] = bersih
	if err := simpanIzinUser(username, bersih); err != nil {
		if ada {
			izinUserUbahan[username] = lama
		} else {
			delete(izinUserUbahan, username)
		}
		return err
	}
	return nil
}

// HapusIzinUser mengembalikan izin user ke izin bawaan role-nya.
func HapusIzinUser(username string) error {
	username = normUsername(username)
	izinUserMu.Lock()
	defer izinUserMu.Unlock()
	lama, ada := izinUserUbahan[username]
	delete(izinUserUbahan, username)
	if err := hapusIzinUser(username); err != nil {
		if ada {
			izinUserUbahan[username] = lama
		}
		return err
	}
	return nil
}

// MuatIzinUserPG memuat izin per user dari PostgreSQL dan menyiapkan penyimpanannya.
func MuatIzinUserPG(pool *pgxpool.Pool) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := pool.Query(ctx, `SELECT username, izin FROM user_izin`)
	if err != nil {
		return err
	}
	defer rows.Close()
	muat := map[string][]string{}
	for rows.Next() {
		var username string
		var izin []string
		if err := rows.Scan(&username, &izin); err != nil {
			return err
		}
		muat[username] = izin
	}
	if err := rows.Err(); err != nil {
		return err
	}
	izinUserMu.Lock()
	izinUserUbahan = muat
	simpanIzinUser = func(username string, izin []string) error {
		ctx, cancel := db.Ctx()
		defer cancel()
		_, err := pool.Exec(ctx, `INSERT INTO user_izin (username, izin, diubah) VALUES ($1, $2, now())
			ON CONFLICT (username) DO UPDATE SET izin = EXCLUDED.izin, diubah = now()`, username, izin)
		return err
	}
	hapusIzinUser = func(username string) error {
		ctx, cancel := db.Ctx()
		defer cancel()
		_, err := pool.Exec(ctx, `DELETE FROM user_izin WHERE username = $1`, username)
		return err
	}
	izinUserMu.Unlock()
	return nil
}

// izinBawaanUser: izin kelola dari role user tanpa ubahan per user.
// izinPenuhUntuk: semua izin kelola yang boleh dimiliki role (dipakai role dengan Kelola penuh, mis. Asisten Direktur).
func izinPenuhUntuk(role string) []string {
	out := []string{}
	for _, p := range IzinKelola {
		if p.Kode == "gaji" && !roleBolehGaji[role] {
			continue
		}
		out = append(out, p.Kode)
	}
	return out
}

func izinBawaanUser(u User) []string {
	r, ok := RoleByKode(u.Role)
	if !ok {
		return []string{}
	}
	if r.Kelola {
		return izinPenuhUntuk(u.Role)
	}
	out := []string{}
	for _, k := range r.KelolaData {
		if k == "gaji" && !roleBolehGaji[u.Role] {
			continue
		}
		out = append(out, k)
	}
	return out
}

// izinJSON: isi respons GET/PUT/DELETE /api/users/{username}/izin.
func izinJSON(u User) map[string]any {
	efektif, _ := EfektifRole(u)
	rn, _ := RoleByKode(u.Role)
	_, diubah := izinUserDari(u.Username)
	pilihan := make([]map[string]string, 0, len(IzinKelola))
	for _, p := range IzinKelola {
		pilihan = append(pilihan, map[string]string{"kode": p.Kode, "label": p.Label})
	}
	izin := efektif.KelolaData
	if efektif.Kelola && !diubah {
		izin = izinPenuhUntuk(u.Role) // Kelola penuh: semua izin dicentang
	}
	if izin == nil {
		izin = []string{}
	}
	return map[string]any{
		"username":    u.Username,
		"nama":        u.Name,
		"role":        u.Role,
		"role_nama":   rn.Nama,
		"izin":        izin,
		"izin_bawaan": izinBawaanUser(u),
		"diubah":      diubah,
		"pilihan":     pilihan,
	}
}

// cekTargetIzinUser: user harus ada dan bukan Asisten Direktur (izinnya sudah penuh).
func (h *Handler) cekTargetIzinUser(w http.ResponseWriter, r *http.Request) (User, bool) {
	target, err := h.users.Get(r.PathValue("username"))
	if err != nil {
		writeErr(w, err)
		return User{}, false
	}
	if target.Role == RoleAdmin {
		writeErr(w, InputError("Izin Asisten Direktur tidak bisa diubah"))
		return User{}, false
	}
	return target, true
}

// GetUserIzin: GET /api/users/{username}/izin.
func (h *Handler) GetUserIzin(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	target, err := h.users.Get(r.PathValue("username"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, izinJSON(target))
}

// SetUserIzin: PUT /api/users/{username}/izin dengan {izin: ["karyawan", ...]}.
func (h *Handler) SetUserIzin(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	target, ok := h.cekTargetIzinUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Izin []string `json:"izin"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	if err := UbahIzinUser(target.Username, req.Izin); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, izinJSON(target))
}

// ResetUserIzin: DELETE /api/users/{username}/izin. Izin kembali mengikuti role.
func (h *Handler) ResetUserIzin(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	target, ok := h.cekTargetIzinUser(w, r)
	if !ok {
		return
	}
	if err := HapusIzinUser(target.Username); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, izinJSON(target))
}
