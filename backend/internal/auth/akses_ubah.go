package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// Hak akses role dan sub-role bisa diubah Administrator (Daftar Role/Sub-Role › Akses menu). Perubahan disimpan
// di tabel role_akses (PostgreSQL) dan langsung berlaku. Tanpa database, perubahan hanya di memori.
// Role Administrator tidak bisa diubah.

var (
	aksesMu     sync.RWMutex
	aksesUbahan = map[string][]string{} // kode role → daftar akses pengganti
	simpanAkses = func(kode string, akses []string) error { return nil }
	polaAkses   = regexp.MustCompile(`^[a-z0-9-]+/(\*|[a-z0-9-]+)$`)
)

// denganAkses mengganti akses role dengan hasil ubahan admin bila ada.
func denganAkses(r Role) Role {
	aksesMu.RLock()
	defer aksesMu.RUnlock()
	if a, ok := aksesUbahan[r.Kode]; ok {
		r.Akses = append([]string{}, a...)
	}
	return r
}

// UbahAkses menyimpan daftar akses baru untuk satu role.
func UbahAkses(kode string, akses []string) error {
	kode = strings.ToUpper(strings.TrimSpace(kode))
	if _, ok := RoleByKode(kode); !ok {
		if _, ok := SubRoleByKode(kode); !ok {
			return InputError("Role tidak dikenal")
		}
	}
	if kode == RoleAdmin {
		return InputError("Akses Asisten Direktur tidak bisa diubah")
	}
	var bersih []string
	seen := map[string]bool{}
	for _, a := range akses {
		a = strings.TrimSpace(a)
		if !polaAkses.MatchString(a) {
			return InputError(fmt.Sprintf("Akses %q tidak dikenal", a))
		}
		if !seen[a] {
			seen[a] = true
			bersih = append(bersih, a)
		}
	}
	if bersih == nil {
		bersih = []string{}
	}
	aksesMu.Lock()
	defer aksesMu.Unlock()
	lama, ada := aksesUbahan[kode]
	aksesUbahan[kode] = bersih
	if err := simpanAkses(kode, bersih); err != nil {
		if ada {
			aksesUbahan[kode] = lama
		} else {
			delete(aksesUbahan, kode)
		}
		return err
	}
	return nil
}

// MuatAksesPG memuat hak akses ubahan admin dari PostgreSQL dan menyiapkan penyimpanannya.
func MuatAksesPG(pool *pgxpool.Pool) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := pool.Query(ctx, `SELECT kode, akses FROM role_akses`)
	if err != nil {
		return err
	}
	defer rows.Close()
	muat := map[string][]string{}
	for rows.Next() {
		var kode string
		var akses []string
		if err := rows.Scan(&kode, &akses); err != nil {
			return err
		}
		muat[kode] = akses
	}
	if err := rows.Err(); err != nil {
		return err
	}
	aksesMu.Lock()
	aksesUbahan = muat
	simpanAkses = func(kode string, akses []string) error {
		ctx, cancel := db.Ctx()
		defer cancel()
		_, err := pool.Exec(ctx, `INSERT INTO role_akses (kode, akses, diubah) VALUES ($1, $2, now())
			ON CONFLICT (kode) DO UPDATE SET akses = EXCLUDED.akses, diubah = now()`, kode, akses)
		return err
	}
	aksesMu.Unlock()
	return nil
}

// SetRoleAkses: PUT /api/roles/{kode}/akses dengan {akses: ["menu/submenu", "menu/*", ...]}. Khusus Administrator.
func (h *Handler) SetRoleAkses(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	var req struct {
		Akses []string `json:"akses"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	if err := UbahAkses(r.PathValue("kode"), req.Akses); err != nil {
		writeErr(w, err)
		return
	}
	role, ok := RoleByKode(r.PathValue("kode"))
	if !ok {
		role, _ = SubRoleByKode(r.PathValue("kode"))
	}
	writeJSON(w, http.StatusOK, role)
}
