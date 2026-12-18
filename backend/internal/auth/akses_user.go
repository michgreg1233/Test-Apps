package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// Hak akses per user (Daftar User › Hak akses). Bila ada, daftar ini menggantikan hak akses role dan sub-role
// user itu sepenuhnya. Pembatas gaji (tanpaGaji) tetap berlaku. Disimpan di tabel user_akses (PostgreSQL).
// Asisten Direktur tidak bisa diubah, karena aksesnya penuh.

var (
	aksesUserMu     sync.RWMutex
	aksesUserUbahan = map[string][]string{} // username → daftar akses pengganti
	simpanAksesUser = func(username string, akses []string) error { return nil }
	hapusAksesUser  = func(username string) error { return nil }
)

// aksesUserDari mengembalikan hak akses khusus user bila ada.
func aksesUserDari(username string) ([]string, bool) {
	aksesUserMu.RLock()
	defer aksesUserMu.RUnlock()
	a, ok := aksesUserUbahan[normUsername(username)]
	if !ok {
		return nil, false
	}
	return append([]string{}, a...), true
}

// aksesBawaanUser: hak akses role dan sub-role user tanpa ubahan per user.
func aksesBawaanUser(u User) []string {
	r, ok := RoleByKode(u.Role)
	if !ok {
		return []string{}
	}
	akses := r.Akses
	if sub, ok := SubRoleByKode(u.SubRole); ok && u.SubRole != "" {
		akses = gabung(akses, sub.Akses)
	}
	out := tanpaGaji(u.Role, akses)
	if out == nil {
		out = []string{}
	}
	return out
}

// bersihkanAkses memeriksa pola "menu/submenu" dan membuang duplikat.
func bersihkanAkses(akses []string) ([]string, error) {
	bersih := []string{}
	seen := map[string]bool{}
	for _, a := range akses {
		a = strings.TrimSpace(a)
		if !polaAkses.MatchString(a) {
			return nil, InputError(fmt.Sprintf("Akses %q tidak dikenal", a))
		}
		if !seen[a] {
			seen[a] = true
			bersih = append(bersih, a)
		}
	}
	return bersih, nil
}

// UbahAksesUser menyimpan hak akses khusus untuk satu user.
func UbahAksesUser(username string, akses []string) error {
	username = normUsername(username)
	bersih, err := bersihkanAkses(akses)
	if err != nil {
		return err
	}
	aksesUserMu.Lock()
	defer aksesUserMu.Unlock()
	lama, ada := aksesUserUbahan[username]
	aksesUserUbahan[username] = bersih
	if err := simpanAksesUser(username, bersih); err != nil {
		if ada {
			aksesUserUbahan[username] = lama
		} else {
			delete(aksesUserUbahan, username)
		}
		return err
	}
	return nil
}

// HapusAksesUser mengembalikan user ke hak akses role-nya.
func HapusAksesUser(username string) error {
	username = normUsername(username)
	aksesUserMu.Lock()
	defer aksesUserMu.Unlock()
	lama, ada := aksesUserUbahan[username]
	delete(aksesUserUbahan, username)
	if err := hapusAksesUser(username); err != nil {
		if ada {
			aksesUserUbahan[username] = lama
		}
		return err
	}
	return nil
}

// MuatAksesUserPG memuat hak akses per user dari PostgreSQL dan menyiapkan penyimpanannya.
func MuatAksesUserPG(pool *pgxpool.Pool) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := pool.Query(ctx, `SELECT username, akses FROM user_akses`)
	if err != nil {
		return err
	}
	defer rows.Close()
	muat := map[string][]string{}
	for rows.Next() {
		var username string
		var akses []string
		if err := rows.Scan(&username, &akses); err != nil {
			return err
		}
		muat[username] = akses
	}
	if err := rows.Err(); err != nil {
		return err
	}
	aksesUserMu.Lock()
	aksesUserUbahan = muat
	simpanAksesUser = func(username string, akses []string) error {
		ctx, cancel := db.Ctx()
		defer cancel()
		_, err := pool.Exec(ctx, `INSERT INTO user_akses (username, akses, diubah) VALUES ($1, $2, now())
			ON CONFLICT (username) DO UPDATE SET akses = EXCLUDED.akses, diubah = now()`, username, akses)
		return err
	}
	hapusAksesUser = func(username string) error {
		ctx, cancel := db.Ctx()
		defer cancel()
		_, err := pool.Exec(ctx, `DELETE FROM user_akses WHERE username = $1`, username)
		return err
	}
	aksesUserMu.Unlock()
	return nil
}

// aksesUserJSON: isi respons GET/PUT/DELETE /api/users/{username}/akses.
func aksesUserJSON(u User) map[string]any {
	efektif, _ := EfektifRole(u)
	rn, _ := RoleByKode(u.Role)
	_, diubah := aksesUserDari(u.Username)
	return map[string]any{
		"username":     u.Username,
		"nama":         u.Name,
		"role":         u.Role,
		"role_nama":    rn.Nama,
		"akses":        efektif.Akses,
		"akses_bawaan": aksesBawaanUser(u),
		"diubah":       diubah,
	}
}

// cekTargetAksesUser: user yang hak aksesnya diubah harus ada dan bukan Asisten Direktur.
func (h *Handler) cekTargetAksesUser(w http.ResponseWriter, r *http.Request) (User, bool) {
	target, err := h.users.Get(r.PathValue("username"))
	if err != nil {
		writeErr(w, err)
		return User{}, false
	}
	if target.Role == RoleAdmin {
		writeErr(w, InputError("Hak akses Asisten Direktur tidak bisa diubah"))
		return User{}, false
	}
	return target, true
}

// GetUserAkses: GET /api/users/{username}/akses. Khusus role yang boleh mengelola user.
func (h *Handler) GetUserAkses(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	target, err := h.users.Get(r.PathValue("username"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, aksesUserJSON(target))
}

// SetUserAkses: PUT /api/users/{username}/akses dengan {akses: ["menu/submenu", ...]}.
func (h *Handler) SetUserAkses(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	target, ok := h.cekTargetAksesUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Akses []string `json:"akses"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	if err := UbahAksesUser(target.Username, req.Akses); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, aksesUserJSON(target))
}

// ResetUserAkses: DELETE /api/users/{username}/akses. Hak akses kembali mengikuti role.
func (h *Handler) ResetUserAkses(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	target, ok := h.cekTargetAksesUser(w, r)
	if !ok {
		return
	}
	if err := HapusAksesUser(target.Username); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, aksesUserJSON(target))
}
