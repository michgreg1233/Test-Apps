package lembur

import (
	"net/http"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// LemburDisetujui: satu lembur yang sudah disetujui, dipakai untuk tanda L pada Ekspor PDF Absensi.
type LemburDisetujui struct {
	Karyawan string  `json:"karyawan"`
	Tanggal  string  `json:"tanggal"`
	Jam      float64 `json:"jam"`
}

// Disetujui: GET /api/lembur/disetujui?dari=YYYY-MM-DD&sampai=YYYY-MM-DD → lembur yang sudah disetujui pada rentang tanggal.
// Aksesnya sama seperti rekap absensi: hanya bagi yang bisa mengelola data karyawan.
func (h *Handler) Disetujui(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanManageEntity(u, "karyawan") {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses untuk melihat lembur absensi"})
		return
	}
	dari, sampai := r.URL.Query().Get("dari"), r.URL.Query().Get("sampai")
	if _, err := time.Parse("2006-01-02", dari); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tanggal awal tidak valid"})
		return
	}
	if _, err := time.Parse("2006-01-02", sampai); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tanggal akhir tidak valid"})
		return
	}
	rows, err := h.store.List("")
	if err != nil {
		writeErr(w, err)
		return
	}
	out := []LemburDisetujui{}
	for _, p := range rows {
		if p.Status != StatusDisetujui || p.Tanggal < dari || p.Tanggal > sampai {
			continue
		}
		out = append(out, LemburDisetujui{Karyawan: p.Karyawan, Tanggal: p.Tanggal, Jam: p.Jam})
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": out})
}
