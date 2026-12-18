package auth

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Profil saya: setiap user boleh mengubah nama, kata sandi, dan foto profilnya sendiri.
// Username dan role tidak bisa diubah di sini (hanya oleh Administrator).

// maksFoto: batas ukuran data URL foto (karakter). Foto dikecilkan di browser sebelum dikirim.
const maksFoto = 300_000

var prefixFoto = []string{"data:image/jpeg;base64,", "data:image/png;base64,", "data:image/webp;base64,"}

type profilRequest struct {
	Nama     string `json:"nama"`
	Password string `json:"password"` // kosong = tidak diganti
}

// UpdateProfile: PUT /api/profile
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	me, _ := CurrentUser(r)
	var req profilRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	if req.Password != "" && len(req.Password) < minPassword {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Kata sandi minimal 8 karakter"})
		return
	}
	if err := h.users.Update(me.Username, req.Nama, me.Role, req.Password); err != nil {
		writeErr(w, err)
		return
	}
	updated, err := h.users.Get(me.Username)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profileOf(updated))
}

// SetWarnaSidebar: PUT /api/profile/warna-sidebar {warna} → menyimpan warna sidebar user sendiri.
// warna kosong = kembali ke warna bawaan; #rrggbb atau gradasi #rrggbb,#rrggbb.
func (h *Handler) SetWarnaSidebar(w http.ResponseWriter, r *http.Request) {
	me, _ := CurrentUser(r)
	var req struct {
		Warna string `json:"warna"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	if !ValidWarna(req.Warna) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Warna harus berbentuk #rrggbb atau gradasi #rrggbb,#rrggbb"})
		return
	}
	if err := h.users.SetWarnaSidebar(me.Username, req.Warna); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"warna_sidebar": req.Warna})
}

// GetFoto: GET /api/profile/foto → {foto}
func (h *Handler) GetFoto(w http.ResponseWriter, r *http.Request) {
	me, _ := CurrentUser(r)
	foto, err := h.users.GetFoto(me.Username)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"foto": foto})
}

type fotoRequest struct {
	Foto string `json:"foto"`
}

// SetFoto: PUT /api/profile/foto dengan {foto: "data:image/...;base64,..."}
func (h *Handler) SetFoto(w http.ResponseWriter, r *http.Request) {
	me, _ := CurrentUser(r)
	var req fotoRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maksFoto+1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Foto harus JPG, PNG, atau WebP dengan ukuran kecil"})
		return
	}
	if !validFoto(req.Foto) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Foto harus JPG, PNG, atau WebP dan tidak lebih dari 300 KB"})
		return
	}
	if err := h.users.SetFoto(me.Username, req.Foto); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"foto": req.Foto})
}

// DeleteFoto: DELETE /api/profile/foto
func (h *Handler) DeleteFoto(w http.ResponseWriter, r *http.Request) {
	me, _ := CurrentUser(r)
	if err := h.users.SetFoto(me.Username, ""); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// validFoto: kosong (hapus) atau data URL gambar JPG/PNG/WebP yang tidak terlalu besar.
func validFoto(foto string) bool {
	if foto == "" {
		return true
	}
	if len(foto) > maksFoto {
		return false
	}
	for _, p := range prefixFoto {
		if strings.HasPrefix(foto, p) && len(foto) > len(p) {
			return true
		}
	}
	return false
}
