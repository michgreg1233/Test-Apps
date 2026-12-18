package master

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// BuatAkun: POST /api/master/karyawan/{kode}/akun {username, password, role}
// Membuat akun login untuk karyawan Pusat yang aktif dan belum punya akun.
// Hanya Admin SDM / Manajer SDM (atau Administrator); mereka tidak bisa memberi role Administrator.
func (h *Handler) BuatAkun(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanManageEntity(u, "karyawan") {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses untuk membuat akun karyawan"})
		return
	}
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	if len(in.Password) < 8 {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Kata sandi minimal 8 karakter"})
		return
	}
	role, ok := auth.RoleByKode(in.Role)
	if !ok {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Role tidak dikenal"})
		return
	}
	if role.Kode == auth.RoleAdmin && !auth.CanManage(u) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Role Administrator hanya bisa diberikan oleh Administrator"})
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	k, err := h.store.Karyawan(kode)
	if err != nil {
		writeErr(w, err)
		return
	}
	if k["penempatan"] != PenempatanPusat {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Akun login hanya untuk karyawan Koperasi CBD Pusat"})
		return
	}
	if k["status"] != "Aktif" {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Akun hanya bisa dibuat untuk karyawan yang berstatus Aktif"})
		return
	}
	if _, punya := k["username"]; punya {
		auth.WriteJSON(w, http.StatusConflict, map[string]string{"error": "Karyawan ini sudah punya akun login"})
		return
	}
	nama, _ := k["nama"].(string)
	if err := h.users.Create(in.Username, in.Password, nama, role.Kode); err != nil {
		writeErr(w, err)
		return
	}
	created, err := h.users.Get(strings.ToLower(strings.TrimSpace(in.Username)))
	if err != nil {
		writeErr(w, err)
		return
	}
	// Karyawan pusat yang punya akun wajib absen: akun otomatis mendapat sub-role Karyawan.
	if err := h.users.SetSubRole(created.Username, auth.SubRoleKaryawan); err != nil {
		_ = h.users.Delete(created.Username)
		writeErr(w, err)
		return
	}
	if err := h.store.SetAkun(kode, created.Username); err != nil {
		_ = h.users.Delete(created.Username) // jangan sampai ada akun tanpa karyawan
		writeErr(w, err)
		return
	}
	row, err := h.store.Karyawan(kode)
	if err != nil {
		writeErr(w, err)
		return
	}
	row["akun_role"], row["akun_role_nama"] = role.Kode, role.Nama
	row["akun"] = in.Username + " (" + role.Nama + ")"
	auth.WriteJSON(w, http.StatusCreated, row)
}
