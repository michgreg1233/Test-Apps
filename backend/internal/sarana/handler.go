package sarana

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Handler melayani /api/sarana/*. Semua rute harus dibungkus auth.Handler.Protect.
type Handler struct {
	store     Store
	publicURL string // mis. http://192.168.1.10:8080 (dari PUBLIC_URL); kosong = ikut alamat permintaan
}

func NewHandler(store Store, publicURL string) *Handler {
	return &Handler{store: store, publicURL: strings.TrimRight(publicURL, "/")}
}

// izin: membaca data butuh hak menu; mengubah data butuh hak kelola sarana.
func izin(w http.ResponseWriter, r *http.Request, ubah bool) bool {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, Page) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke sarana prasarana"})
		return false
	}
	if ubah && !auth.CanManageEntity(u, Entity) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses untuk mengubah sarana prasarana"})
		return false
	}
	return true
}

func writeErr(w http.ResponseWriter, err error) {
	var ie ErrInput
	switch {
	case errors.As(err, &ie):
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		auth.WriteJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrDuplikat), errors.Is(err, ErrMasihDipakai):
		auth.WriteJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		log.Printf("kesalahan sarana: %v", err)
		auth.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Terjadi kesalahan di server. Coba lagi nanti."})
	}
}

func baca(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(v); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return false
	}
	return true
}

// ListBarang: GET /api/sarana/barang → {rows, bisa_kelola}
func (h *Handler) ListBarang(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, false) {
		return
	}
	rows, err := h.store.ListBarang()
	if err != nil {
		writeErr(w, err)
		return
	}
	u, _ := auth.CurrentUser(r)
	auth.WriteJSON(w, http.StatusOK, map[string]any{"rows": rows, "bisa_kelola": auth.CanManageEntity(u, Entity)})
}

// CreateBarang: POST /api/sarana/barang
func (h *Handler) CreateBarang(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, true) {
		return
	}
	var in Barang
	if !baca(w, r, &in) {
		return
	}
	b, err := ValidasiBarang(in)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.store.CreateBarang(b); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusCreated, b)
}

// UpdateBarang: PUT /api/sarana/barang/{kode} (kode tidak bisa diubah)
func (h *Handler) UpdateBarang(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, true) {
		return
	}
	var in Barang
	if !baca(w, r, &in) {
		return
	}
	kode := r.PathValue("kode")
	in.Kode = kode
	b, err := ValidasiBarang(in)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.store.UpdateBarang(kode, b); err != nil {
		writeErr(w, err)
		return
	}
	saved, err := h.store.GetBarang(kode)
	if err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, saved)
}

// DeleteBarang: DELETE /api/sarana/barang/{kode}
func (h *Handler) DeleteBarang(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, true) {
		return
	}
	if err := h.store.DeleteBarang(r.PathValue("kode")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListUnit: GET /api/sarana/barang/{kode}/unit → {barang, rows, bisa_kelola}
func (h *Handler) ListUnit(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, false) {
		return
	}
	kode := r.PathValue("kode")
	b, err := h.store.GetBarang(kode)
	if err != nil {
		writeErr(w, err)
		return
	}
	rows, err := h.store.ListUnit(kode)
	if err != nil {
		writeErr(w, err)
		return
	}
	u, _ := auth.CurrentUser(r)
	auth.WriteJSON(w, http.StatusOK, map[string]any{"barang": b, "rows": rows, "bisa_kelola": auth.CanManageEntity(u, Entity)})
}

// AddUnit: POST /api/sarana/barang/{kode}/unit  body: {lokasi}
func (h *Handler) AddUnit(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, true) {
		return
	}
	var in struct {
		Lokasi string `json:"lokasi"`
	}
	if !baca(w, r, &in) {
		return
	}
	lokasi, err := ValidasiLokasi(in.Lokasi)
	if err != nil {
		writeErr(w, err)
		return
	}
	unit, err := h.store.AddUnit(r.PathValue("kode"), lokasi)
	if err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusCreated, unit)
}

// GetUnit: GET /api/sarana/unit/{kode} → halaman yang dibuka saat QR di-scan.
func (h *Handler) GetUnit(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, false) {
		return
	}
	unit, err := h.store.GetUnit(r.PathValue("kode"))
	if err != nil {
		writeErr(w, err)
		return
	}
	b, err := h.store.GetBarang(unit.Barang)
	if err != nil {
		writeErr(w, err)
		return
	}
	u, _ := auth.CurrentUser(r)
	auth.WriteJSON(w, http.StatusOK, map[string]any{"unit": unit, "barang": b, "bisa_kelola": auth.CanManageEntity(u, Entity)})
}

// GetFoto: GET /api/sarana/unit/{kode}/foto → {foto}
func (h *Handler) GetFoto(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, false) {
		return
	}
	foto, err := h.store.GetFoto(r.PathValue("kode"))
	if err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"foto": foto})
}

// SetFoto: PUT /api/sarana/unit/{kode}/foto  body: {foto: "data:image/...;base64,..."}
func (h *Handler) SetFoto(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, true) {
		return
	}
	var in struct {
		Foto string `json:"foto"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maksFoto+4096)).Decode(&in); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	if err := ValidasiFoto(in.Foto); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.store.SetFoto(r.PathValue("kode"), in.Foto); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"foto": in.Foto})
}

// DeleteFoto: DELETE /api/sarana/unit/{kode}/foto
func (h *Handler) DeleteFoto(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, true) {
		return
	}
	if err := h.store.SetFoto(r.PathValue("kode"), ""); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UpdateUnit: PUT /api/sarana/unit/{kode}  body: {lokasi}
func (h *Handler) UpdateUnit(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, true) {
		return
	}
	var in struct {
		Lokasi string `json:"lokasi"`
	}
	if !baca(w, r, &in) {
		return
	}
	lokasi, err := ValidasiLokasi(in.Lokasi)
	if err != nil {
		writeErr(w, err)
		return
	}
	kode := r.PathValue("kode")
	if err := h.store.UpdateUnit(kode, lokasi); err != nil {
		writeErr(w, err)
		return
	}
	unit, err := h.store.GetUnit(kode)
	if err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, unit)
}

// DeleteUnit: DELETE /api/sarana/unit/{kode}
func (h *Handler) DeleteUnit(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, true) {
		return
	}
	if err := h.store.DeleteUnit(r.PathValue("kode")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// QR: GET /api/sarana/unit/{kode}/qr → gambar SVG yang berisi alamat halaman unit.
func (h *Handler) QR(w http.ResponseWriter, r *http.Request) {
	if !izin(w, r, false) {
		return
	}
	kode := r.PathValue("kode")
	if _, err := h.store.GetUnit(kode); err != nil {
		writeErr(w, err)
		return
	}
	qr, err := BuatQR(h.alamatUnit(r, kode))
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Write([]byte(qr.SVG()))
}

// alamatUnit: alamat halaman unit yang disimpan di QR. Bila PUBLIC_URL kosong, memakai
// alamat yang dipakai browser (mis. http://localhost:8080), jadi HP perlu PUBLIC_URL.
func (h *Handler) alamatUnit(r *http.Request, kode string) string {
	base := h.publicURL
	if base == "" {
		skema := "http"
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			skema = "https"
		}
		base = skema + "://" + r.Host
	}
	return base + "/sdm/sarana-prasarana/unit/" + kode
}
