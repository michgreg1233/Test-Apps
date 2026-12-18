package master

import (
	"encoding/json"
	"net/http"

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
	if role, ok := auth.RoleByKode(in.Role); ok && role.Kode == auth.RoleAdmin && !auth.CanManage(u) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Role Asisten Direktur hanya bisa diberikan oleh Asisten Direktur"})
		return
	}
	row, err := BuatAkunKaryawan(h.store, h.users, r.PathValue("kode"), in.Username, in.Password, in.Role, auth.CanManage(u))
	if err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusCreated, row)
}
