package simulasi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/master"
)

const page = "pelayanan/simulasi-pinjaman"

// Handler melayani /api/simulasi/*. Rute harus dibungkus auth.Handler.Protect.
type Handler struct{ store master.Repo }

func NewHandler(store master.Repo) *Handler { return &Handler{store: store} }

func (h *Handler) allowed(w http.ResponseWriter, r *http.Request) bool {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, page) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Simulasi Pinjaman"})
		return false
	}
	return true
}

func serverErr(w http.ResponseWriter, err error) {
	log.Printf("kesalahan server: %v", err)
	auth.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Terjadi kesalahan di server. Coba lagi nanti."})
}

// Banks: GET /api/simulasi/bank → pilihan sumber dana (nama bank, limit, kantor bayar, produk)
// dan pilihan dropdown form.
func (h *Handler) Banks(w http.ResponseWriter, r *http.Request) {
	if !h.allowed(w, r) {
		return
	}
	rows, err := h.store.List("bank")
	if err != nil {
		serverErr(w, err)
		return
	}
	banks := make([]map[string]any, 0, len(rows))
	for _, b := range rows {
		kantor, _ := b["kantor_bayar"].([]string)
		if kantor == nil {
			kantor = []string{}
		}
		banks = append(banks, map[string]any{
			"kode": b["kode"], "nama_bank": b["nama_bank"], "limit_bank": b["limit_bank"],
			"kantor_bayar": kantor, "produk": b["produk"], "maks_plafon": b["maks_plafon"], "bop": b["bop"],
		})
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{
		"bank": banks, "jenis_pinjaman": JenisPinjaman, "deviasi_bop": DeviasiBOP, "jenis_pensiunan": JenisPensiunan, "kelompok_pensiun": KelompokPensiun,
		"status_pembiayaan": StatusPembiayaan, "maks_total_bop": master.MaksTotalBOP,
	})
}

// Hitung: POST /api/simulasi/hitung
func (h *Handler) Hitung(w http.ResponseWriter, r *http.Request) {
	if !h.allowed(w, r) {
		return
	}
	var in Input
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	rows, err := h.store.List("bank")
	if err != nil {
		serverErr(w, err)
		return
	}
	var bank master.Row
	for _, b := range rows {
		if strings.EqualFold(b["kode"].(string), strings.TrimSpace(in.SumberDana)) {
			bank = b
		}
	}
	if bank == nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Pilih sumber dana (bank)"})
		return
	}
	hasil, err := Hitung(in, bank)
	var ie InputError
	if errors.As(err, &ie) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": ie.Error()})
		return
	} else if err != nil {
		serverErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, hasil)
}
