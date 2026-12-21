package master

import (
	"net/http"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Dashboard Operasional sementara (Mich, 2026-12-19): total Lama Antrian dan total per divisi (Bisnis, Bank).
// Memakai data waktu yang sudah ada di tiap pengajuan (created_at, lengkap_pada, slik_diperiksa_pada).

const halamanDashboardOperasional = "dashboard/dashboard-operasional"

// DashboardOperasional: GET /api/dashboard/operasional → jumlah pengajuan dan total jam per tahap.
func (h *Handler) DashboardOperasional(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanDashboardOperasional) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Dashboard Operasional"})
		return
	}
	rows, err := h.store.List("pengajuan")
	if err != nil {
		writeErr(w, err)
		return
	}
	kini := time.Now()
	var jumlah, totalLama, totalBisnis, totalBank, totalOps int
	for _, baris := range rows {
		dibuat, ok := waktuDari(baris["created_at"])
		if !ok {
			continue
		}
		t := waktuTahapDari(baris, kini)
		bisnis, _ := t.Bisnis.(int)
		bank, _ := t.Bank.(int)
		ops, _ := t.Ops.(int)
		jumlah++
		totalLama += jamPenuh(kini.Sub(dibuat))
		totalBisnis += bisnis
		totalBank += bank
		totalOps += ops
	}
	auth.WriteJSON(w, http.StatusOK, map[string]int{
		"jumlah":             jumlah,
		"total_lama_antrian": totalLama,
		"total_bisnis":       totalBisnis,
		"total_bank":         totalBank,
		"total_ops":          totalOps,
	})
}
