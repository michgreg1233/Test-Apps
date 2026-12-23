package master

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// pages: halaman (menu/submenu) yang wajib boleh dibuka untuk membaca tiap entity.
var pages = map[string]string{
	"users":           "profile/daftar-user",
	"roles":           "profile/daftar-role",
	"sub-roles":       "profile/daftar-sub-role",
	"bank":            "profile/daftar-bank",
	"area-pelayanan":  "profile/daftar-area-pelayanan",
	"unit-pelayanan":  "profile/daftar-unit-pelayanan",
	"mitra":           "profile/daftar-mitra",
	"account-officer": "profile/daftar-account-officer",
	"karyawan":        "sdm/data-karyawan",
	"pengajuan":       "pelayanan/daftar-pengajuan",
}

// Handler melayani /api/master/{entity}. Semua rute harus dibungkus auth.Handler.Protect.
type Handler struct {
	users auth.Users
	store Repo
	db    bool // true = PostgreSQL, false = memori
}

func NewHandler(users auth.Users, store Repo) *Handler {
	_, isMem := store.(*Store)
	return &Handler{users: users, store: store, db: !isMem}
}

// allowed memeriksa entity dikenal dan user boleh membukanya.
func allowed(w http.ResponseWriter, r *http.Request) (string, auth.User, bool) {
	entity := r.PathValue("entity")
	u, _ := auth.CurrentUser(r)
	page, ok := pages[entity]
	if !ok {
		auth.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Data tidak ditemukan"})
		return "", u, false
	}
	if !auth.CanView(u, page) && !bolehBacaPengajuanVerifikator(entity, u) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke data ini"})
		return "", u, false
	}
	return entity, u, true
}

// bolehBacaPengajuanVerifikator: akun dengan akses Daftar Verifikasi boleh MEMBACA daftar pengajuan
// (popup Periksa, Mich 2026-12-22). Hanya baca: penulisan tetap dicek di manager() dengan kunci pelayanan/daftar-pengajuan.
func bolehBacaPengajuanVerifikator(entity string, u auth.User) bool {
	return entity == "pengajuan" && punyaBacaVerifikasi(u)
}

// punyaBacaVerifikasi: akun Daftar Verifikasi atau Daftar Komite boleh MEMBACA data pengajuan dan berkasnya
// (popup Periksa yang sama, Mich 2026-12-22). Tulis tetap dicek dengan kunci masing-masing.
func punyaBacaVerifikasi(u auth.User) bool {
	return auth.CanView(u, halamanVerifikasi) || auth.CanView(u, halamanKomite)
}

// List: GET /api/master/{entity} → {rows, contoh, bisa_kelola}
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	entity, u, ok := allowed(w, r)
	if !ok {
		return
	}
	rows := []Row{}
	sample := !h.db // data contoh hanya di mode memori
	switch entity {
	case "users":
		sample = false
		list, err := h.users.List()
		if err != nil {
			writeErr(w, err)
			return
		}
		for _, x := range list {
			rn, _ := auth.RoleByKode(x.Role)
			sn, _ := auth.SubRoleByKode(x.SubRole)
			rows = append(rows, Row{"kode": x.Kode, "username": x.Username, "nama": x.Name, "role": x.Role, "role_nama": rn.Nama, "subrole": x.SubRole, "subrole_nama": sn.Nama, "status": "Aktif"})
		}
	case "roles":
		sample = false
		for _, x := range auth.Roles() {
			rows = append(rows, Row{"kode": x.Kode, "prefix": x.Prefix, "nama": x.Nama, "deskripsi": x.Deskripsi, "akses": x.Akses, "kelola": x.Kelola, "tebakan": x.Tebakan, "kustom": x.Kustom})
		}
	case "sub-roles":
		sample = false
		for _, x := range auth.SubRoles() {
			rows = append(rows, Row{"kode": x.Kode, "nama": x.Nama, "deskripsi": x.Deskripsi, "akses": x.Akses, "tebakan": x.Tebakan})
		}
	default:
		var err error
		if rows, err = h.store.List(entity); err != nil {
			writeErr(w, err)
			return
		}
		if entity == "karyawan" {
			if err := h.isiAkun(rows); err != nil {
				writeErr(w, err)
				return
			}
		}
	}
	if err := h.tambahNamaUnit(entity, rows); err != nil {
		writeErr(w, err)
		return
	}
	manage := auth.CanManageEntity(u, entity) && (entity == "users" || Editable(entity))
	auth.WriteJSON(w, http.StatusOK, map[string]any{"rows": rows, "contoh": sample, "bisa_kelola": manage, "database": h.db})
}

func (h *Handler) manager(w http.ResponseWriter, r *http.Request) (string, bool) {
	entity, u, ok := allowed(w, r)
	if !ok {
		return "", false
	}
	if entity == "pengajuan" {
		// Form Pengajuan diisi tim cabang: cukup punya akses ke halaman pengajuan.
		if !auth.CanView(u, pages[entity]) {
			auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses untuk mengubah data ini"})
			return "", false
		}
	} else if !auth.CanManageEntity(u, entity) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses untuk mengubah data ini"})
		return "", false
	}
	return entity, true
}

func writeErr(w http.ResponseWriter, err error) {
	var ie InputError
	var ce ConflictError
	status := http.StatusInternalServerError
	switch {
	case errors.As(err, &ie):
		status = http.StatusBadRequest
	case errors.As(err, &ce):
		status = http.StatusConflict
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
	default:
		log.Printf("kesalahan server: %v", err)
		auth.WriteJSON(w, status, map[string]string{"error": "Terjadi kesalahan di server. Coba lagi nanti."})
		return
	}
	auth.WriteJSON(w, status, map[string]string{"error": err.Error()})
}

// decodeValues membaca isian JSON menjadi teks; daftar (produk, kantor bayar) dikirim sebagai JSON.
func decodeValues(w http.ResponseWriter, r *http.Request) (map[string]string, bool) {
	var in map[string]any
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return nil, false
	}
	vals := map[string]string{}
	for k, v := range in {
		switch x := v.(type) {
		case string:
			vals[k] = x
		case float64:
			vals[k] = strconv.FormatFloat(x, 'f', -1, 64)
		case []any:
			b, _ := json.Marshal(x)
			vals[k] = string(b)
		}
	}
	return vals, true
}

// Create: POST /api/master/{entity}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	entity, ok := h.manager(w, r)
	if !ok {
		return
	}
	vals, ok := decodeValues(w, r)
	if !ok {
		return
	}
	row, err := h.store.Create(entity, vals)
	if err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusCreated, row)
}

// Update: PUT /api/master/{entity}/{kode} (saat ini untuk bank)
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	entity, ok := h.manager(w, r)
	if !ok {
		return
	}
	vals, ok := decodeValues(w, r)
	if !ok {
		return
	}
	row, err := h.store.Update(entity, r.PathValue("kode"), vals)
	if err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, row)
}

// Delete: DELETE /api/master/{entity}/{kode}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	entity, ok := h.manager(w, r)
	if !ok {
		return
	}
	if err := h.store.Delete(entity, strings.TrimSpace(r.PathValue("kode"))); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// isiAkun menambahkan role akun login (akun_role, akun_role_nama) ke baris karyawan yang punya akun.
func (h *Handler) isiAkun(rows []Row) error {
	list, err := h.users.List()
	if err != nil {
		return err
	}
	role := map[string]string{}
	for _, u := range list {
		role[u.Username] = u.Role
	}
	for _, r := range rows {
		u, _ := r["username"].(string)
		if u == "" {
			continue
		}
		rk, ok := role[u]
		if !ok { // akun sudah dihapus (mode memori)
			delete(r, "username")
			continue
		}
		rn, _ := auth.RoleByKode(rk)
		r["akun_role"], r["akun_role_nama"] = rk, rn.Nama
		r["akun"] = u + " (" + rn.Nama + ")"
	}
	return nil
}
