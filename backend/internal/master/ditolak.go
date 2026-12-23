package master

import (
	"net/http"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Daftar SLIK Ditolak dan Approval Ditolak ada di menu Pelayanan (Mich, 2026-12-22).
// Aksesnya dicek per submenu: pelayanan/slik-ditolak dan pelayanan/approval-ditolak.
// Role Bank (USER_BANK, ADMIN_BANK) tidak punya kedua kunci itu, jadi ditolak di API ini.
const (
	halamanSlikDitolak     = "pelayanan/slik-ditolak"
	halamanApprovalDitolak = "pelayanan/approval-ditolak"
)

// saringDitolak: pengajuan yang ditolak di tahap tertentu.
//
//	slik:     status SLIK = Reject (Daftar SLIK Ditolak).
//	approval: ditolak di tahap approval bank (Approval Ditolak).
func saringDitolak(rows []Row, tahap string) []Row {
	out := []Row{}
	for _, b := range rows {
		switch tahap {
		case "slik":
			if teksBaris(b, "status_slik") == "Reject" {
				out = append(out, b)
			}
		case "approval":
			if teksBaris(b, "ditolak_tahap") == "approval" {
				out = append(out, b)
			}
		}
	}
	return out
}

// DaftarDitolak: GET /api/pengajuan/ditolak?tahap=slik|approval → {"rows": [...]}. Hanya membaca.
func (h *Handler) DaftarDitolak(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	tahap := r.URL.Query().Get("tahap")
	var halaman string
	switch tahap {
	case "slik":
		halaman = halamanSlikDitolak
	case "approval":
		halaman = halamanApprovalDitolak
	default:
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Tahap harus slik atau approval"})
		return
	}
	if !auth.CanView(u, halaman) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke halaman ini"})
		return
	}
	rows, err := h.store.List("pengajuan")
	if err != nil {
		writeErr(w, err)
		return
	}
	out := saringDitolak(rows, tahap)
	if err := h.tambahNamaUnit("pengajuan", out); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"rows": out})
}
