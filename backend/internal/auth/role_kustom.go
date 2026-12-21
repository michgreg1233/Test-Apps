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

// Role buatan (Daftar Role › Tambah Role, Mich 2026-12-19). Kode role dan awalan kode user dibuat otomatis
// dari nama. Hak akses awal disalin dari role lain, lalu bisa diubah lewat Akses menu (tabel role_akses).
// Role buatan tidak punya Kelola dan izin data master. Pembatas gaji (tanpaGaji) tetap berlaku.
// Disimpan di tabel role_kustom (PostgreSQL), atau hanya di memori bila tanpa database.

var (
	kustomMu               sync.RWMutex
	rolesKustom            []Role
	simpanRoleKustom       = func(r Role) error { return nil }
	hapusRoleKustom        = func(kode string) error { return nil }
	ubahDetailRoleKustomDB = func(kode, nama, deskripsi string) error { return nil }
)

var bukanHurufKode = regexp.MustCompile(`[^A-Z0-9]+`)

// MuatRoleKustomPG memuat role buatan dari PostgreSQL dan menyiapkan penyimpanannya.
func MuatRoleKustomPG(pool *pgxpool.Pool) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := pool.Query(ctx, `SELECT kode, nama, prefix, deskripsi, akses FROM role_kustom ORDER BY dibuat, kode`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var muat []Role
	for rows.Next() {
		var r Role
		if err := rows.Scan(&r.Kode, &r.Nama, &r.Prefix, &r.Deskripsi, &r.Akses); err != nil {
			return err
		}
		r.Kustom = true
		muat = append(muat, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	kustomMu.Lock()
	rolesKustom = muat
	simpanRoleKustom = func(r Role) error {
		ctx, cancel := db.Ctx()
		defer cancel()
		_, err := pool.Exec(ctx, `INSERT INTO role_kustom (kode, nama, prefix, deskripsi, akses) VALUES ($1, $2, $3, $4, $5)`,
			r.Kode, r.Nama, r.Prefix, r.Deskripsi, r.Akses)
		return err
	}
	ubahDetailRoleKustomDB = func(kode, nama, deskripsi string) error {
		ctx, cancel := db.Ctx()
		defer cancel()
		_, err := pool.Exec(ctx, `UPDATE role_kustom SET nama = $2, deskripsi = $3 WHERE kode = $1`, kode, nama, deskripsi)
		return err
	}
	hapusRoleKustom = func(kode string) error {
		ctx, cancel := db.Ctx()
		defer cancel()
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx) // tidak berpengaruh bila sudah di-commit
		if _, err := tx.Exec(ctx, `DELETE FROM role_akses WHERE kode = $1`, kode); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM role_kustom WHERE kode = $1`, kode); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	kustomMu.Unlock()
	return nil
}

// kodeRoleDariNama: huruf besar; spasi dan tanda baca menjadi "_" (mis. "Staf Audit" → STAF_AUDIT).
func kodeRoleDariNama(nama string) string {
	return strings.Trim(bukanHurufKode.ReplaceAllString(strings.ToUpper(nama), "_"), "_")
}

// awalanRoleDariNama mencari awalan 3 huruf yang belum dipakai. Dicoba dari huruf pertama nama dulu,
// lalu kombinasi huruf lain dalam urutan nama (mis. "Staf Audit" → STA, lalu STF, lalu SAU).
func awalanRoleDariNama(nama string, dipakai func(string) bool) (string, bool) {
	var huruf []rune
	for _, c := range strings.ToUpper(nama) {
		if c >= 'A' && c <= 'Z' {
			huruf = append(huruf, c)
		}
	}
	n := len(huruf)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				p := string([]rune{huruf[i], huruf[j], huruf[k]})
				if !dipakai(p) {
					return p, true
				}
			}
		}
	}
	return "", false
}

// TambahRoleKustom membuat role baru. Hak akses awal disalin dari role salinDari.
func TambahRoleKustom(nama, salinDari string) (Role, error) {
	nama = strings.TrimSpace(nama)
	if len(nama) < 3 || len(nama) > 60 {
		return Role{}, InputError("Nama role harus 3–60 karakter")
	}
	src, ok := RoleByKode(salinDari)
	if !ok {
		return Role{}, InputError("Role yang hak aksesnya disalin tidak dikenal")
	}
	base := kodeRoleDariNama(nama)
	if base == "" {
		return Role{}, InputError("Nama role harus memuat huruf atau angka")
	}

	kustomMu.Lock()
	defer kustomMu.Unlock()
	daftar := semuaRoleTanpaKunci()
	kodeDipakai := func(k string) bool {
		for _, r := range daftar {
			if r.Kode == k {
				return true
			}
		}
		for _, s := range subRoles {
			if s.Kode == k {
				return true
			}
		}
		return false
	}
	prefixDipakai := func(p string) bool {
		for _, r := range daftar {
			if r.Prefix == p {
				return true
			}
		}
		return false
	}

	// Kode tidak boleh sama dengan role bawaan atau jabatan (Mich, 2026-12-21): tolak, jangan diberi akhiran.
	kode := base
	if kodeDipakai(kode) {
		return Role{}, InputError(fmt.Sprintf("Kode %s sudah dipakai role lain. Ganti nama role agar kodenya berbeda.", base))
	}
	prefix, ok := awalanRoleDariNama(nama, prefixDipakai)
	if !ok {
		return Role{}, InputError("Nama role harus memuat minimal 3 huruf, dan awalan kodenya belum dipakai. Coba nama lain.")
	}

	r := Role{
		Kode:      kode,
		Prefix:    prefix,
		Nama:      nama,
		Deskripsi: "Role buatan. Hak akses awal disalin dari " + src.Nama + ", bisa diubah lewat Akses menu.",
		Akses:     append([]string{}, src.Akses...),
		Kustom:    true,
	}
	if err := simpanRoleKustom(r); err != nil {
		return Role{}, err
	}
	rolesKustom = append(rolesKustom, r)
	return r, nil
}

// HapusRoleKustom menghapus role buatan beserta hak aksesnya. Role bawaan dan role jabatan tidak bisa dihapus.
func HapusRoleKustom(kode string) error {
	kode = strings.ToUpper(strings.TrimSpace(kode))
	kustomMu.Lock()
	defer kustomMu.Unlock()
	idx := -1
	for i, r := range rolesKustom {
		if r.Kode == kode {
			idx = i
			break
		}
	}
	if idx < 0 {
		return InputError("Hanya role buatan yang bisa dihapus")
	}
	if err := hapusRoleKustom(kode); err != nil {
		return err
	}
	rolesKustom = append(rolesKustom[:idx:idx], rolesKustom[idx+1:]...)
	aksesMu.Lock()
	delete(aksesUbahan, kode)
	aksesMu.Unlock()
	return nil
}

// CreateRole: POST /api/roles {nama, salin_dari}. Khusus role yang boleh mengelola data master.
func (h *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	var req struct {
		Nama      string `json:"nama"`
		SalinDari string `json:"salin_dari"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	role, err := TambahRoleKustom(req.Nama, req.SalinDari)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, role)
}

// UbahDetailRole: PUT /api/roles/{kode}/detail {nama, deskripsi}. Hanya Asisten Direktur (ASDIR).
// Hanya role buatan yang bisa diubah. Kode dan awalan kode user tidak ikut diubah.
func (h *Handler) UbahDetailRole(w http.ResponseWriter, r *http.Request) {
	u, _ := CurrentUser(r)
	if u.Role != RoleAdmin {
		WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya Asisten Direktur yang bisa mengubah detail role"})
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	var body struct {
		Nama      string `json:"nama"`
		Deskripsi string `json:"deskripsi"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, InputError("Data tidak valid"))
		return
	}
	nama := strings.TrimSpace(body.Nama)
	deskripsi := strings.TrimSpace(body.Deskripsi)
	if n := len([]rune(nama)); n < 3 || n > 60 {
		writeErr(w, InputError("Nama role harus 3 sampai 60 karakter"))
		return
	}
	if len([]rune(deskripsi)) > 300 {
		writeErr(w, InputError("Deskripsi maksimal 300 karakter"))
		return
	}
	if err := UbahDetailRoleKustom(kode, nama, deskripsi); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UbahDetailRoleKustom mengubah nama dan deskripsi role buatan. Kode yang sama dengan role bawaan ditolak,
// supaya hak akses role bawaan tidak tertukar (lihat catatan kode role bentrok).
func UbahDetailRoleKustom(kode, nama, deskripsi string) error {
	kustomMu.Lock()
	defer kustomMu.Unlock()
	for _, b := range roles {
		if b.Kode == kode {
			return InputError("Kode role ini sama dengan role bawaan, jadi detailnya tidak bisa diubah di sini")
		}
	}
	idx := -1
	for i, r := range rolesKustom {
		if r.Kode == kode {
			idx = i
			break
		}
	}
	if idx < 0 {
		return InputError("Hanya role buatan yang bisa diubah detailnya")
	}
	if err := ubahDetailRoleKustomDB(kode, nama, deskripsi); err != nil {
		return err
	}
	rolesKustom[idx].Nama = nama
	rolesKustom[idx].Deskripsi = deskripsi
	return nil
}

// DeleteRole: DELETE /api/roles/{kode}. Role yang masih dipakai akun tidak bisa dihapus.
func (h *Handler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireManager(w, r); !ok {
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	list, err := h.users.List()
	if err != nil {
		writeErr(w, err)
		return
	}
	n := 0
	for _, u := range list {
		if u.Role == kode {
			n++
		}
	}
	if n > 0 {
		writeErr(w, InputError(fmt.Sprintf("Role ini masih dipakai %d akun. Pindahkan akun itu ke role lain dulu.", n)))
		return
	}
	if err := HapusRoleKustom(kode); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
