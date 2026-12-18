package absensi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// LiburList: GET /api/absensi/libur. Dibuka semua role yang boleh membuka absensi.
// "kelola" menandai pengguna yang boleh menambah dan menghapus (Admin SDM / Manajer SDM).
func (h *Handler) LiburList(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, pageAbsensi) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke absensi"})
		return
	}
	list, err := h.store.LiburList()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"libur": list, "kelola": auth.CanManageEntity(u, "karyawan")})
}

// LiburSimpan: POST /api/absensi/libur {tanggal: "YYYY-MM-DD", keterangan} (Admin SDM / Manajer SDM).
func (h *Handler) LiburSimpan(w http.ResponseWriter, r *http.Request) {
	if !h.kelola(w, r) {
		return
	}
	var in HariLibur
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	in.Tanggal = strings.TrimSpace(in.Tanggal)
	in.Keterangan = strings.TrimSpace(in.Keterangan)
	if !tanggalValid(in.Tanggal) {
		writeErr(w, ErrInput("Tanggal libur tidak valid"))
		return
	}
	if in.Keterangan == "" {
		writeErr(w, ErrInput("Keterangan libur wajib diisi"))
		return
	}
	if len(in.Keterangan) > 100 {
		writeErr(w, ErrInput("Keterangan libur maksimal 100 karakter"))
		return
	}
	if err := h.store.LiburSimpan(in); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, in)
}

// LiburHapus: DELETE /api/absensi/libur/{tanggal} (Admin SDM / Manajer SDM).
func (h *Handler) LiburHapus(w http.ResponseWriter, r *http.Request) {
	if !h.kelola(w, r) {
		return
	}
	tanggal := r.PathValue("tanggal")
	if !tanggalValid(tanggal) {
		writeErr(w, ErrInput("Tanggal libur tidak valid"))
		return
	}
	if err := h.store.LiburHapus(tanggal); err != nil {
		if errors.Is(err, ErrLiburTidakAda) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
