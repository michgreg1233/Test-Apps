package absensi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/master"
)

const pageAbsensi = "sdm/absensi"

// Handler melayani /api/absensi/*. Semua rute harus dibungkus auth.Handler.Protect.
type Handler struct {
	store  Store
	master master.Repo
}

func NewHandler(store Store, m master.Repo) *Handler { return &Handler{store: store, master: m} }

// karyawanSaya mengambil data karyawan yang terhubung ke akun yang sedang login.
// Hanya karyawan Pusat yang berstatus Aktif yang boleh absen.
func (h *Handler) karyawanSaya(w http.ResponseWriter, r *http.Request) (master.Row, bool) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, pageAbsensi) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke absensi"})
		return nil, false
	}
	k, err := h.master.KaryawanByUsername(u.Username)
	if errors.Is(err, master.ErrNotFound) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Akun ini belum terhubung ke data karyawan"})
		return nil, false
	}
	if err != nil {
		writeErr(w, err)
		return nil, false
	}
	if k["penempatan"] != master.PenempatanPusat {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Absensi hanya untuk karyawan Koperasi CBD Pusat"})
		return nil, false
	}
	if k["status"] != "Aktif" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Status karyawan tidak aktif, absensi tidak bisa dilakukan"})
		return nil, false
	}
	return k, true
}

func writeJSON(w http.ResponseWriter, status int, v any) { auth.WriteJSON(w, status, v) }

func writeErr(w http.ResponseWriter, err error) {
	var ie ErrInput
	var oor ErrOutOfRange
	switch {
	case errors.As(err, &ie), errors.As(err, &oor):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrSudahAbsen), errors.Is(err, ErrSudahPulang):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrBelumMasuk), errors.Is(err, ErrLokasiTidakAda):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		log.Printf("kesalahan absensi: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Terjadi kesalahan di server. Coba lagi nanti."})
	}
}

// Hari: GET /api/absensi/hari-ini → status absen hari ini untuk karyawan yang login.
func (h *Handler) Hari(w http.ResponseWriter, r *http.Request) {
	k, ok := h.karyawanSaya(w, r)
	if !ok {
		return
	}
	now := time.Now().In(WIB)
	tanggal := Tanggal(now)
	rec, err := h.store.Get(k["kode"].(string), tanggal)
	if err != nil {
		writeErr(w, err)
		return
	}
	lokasi, err := h.store.LokasiList()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"karyawan":     map[string]any{"kode": k["kode"], "nama": k["nama"], "jabatan": k["jabatan"]},
		"tanggal":      tanggal,
		"hari_kerja":   HariKerja(now),
		"lokasi":       lokasi,
		"radius_meter": RadiusMeter,
		"record":       rec,
	})
}

// absenIn: isian JSON absen dari perangkat.
type absenIn struct {
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
	Foto string  `json:"foto"`
}

func decodeAbsen(w http.ResponseWriter, r *http.Request) (Absen, bool) {
	var in absenIn
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return Absen{}, false
	}
	return Absen{Lokasi: Lokasi{Lat: in.Lat, Lng: in.Lng}, Foto: in.Foto}, true
}

// Masuk: POST /api/absensi/masuk {lat, lng, foto}
func (h *Handler) Masuk(w http.ResponseWriter, r *http.Request) {
	k, ok := h.karyawanSaya(w, r)
	if !ok {
		return
	}
	absen, ok := decodeAbsen(w, r)
	if !ok {
		return
	}
	now := time.Now().In(WIB)
	if !HariKerja(now) {
		writeErr(w, ErrInput("Hari ini bukan hari kerja"))
		return
	}
	daftar, err := h.store.LokasiList()
	if err != nil {
		writeErr(w, err)
		return
	}
	lok, jarak, err := validasiAbsen(absen, daftar)
	if err != nil {
		writeErr(w, err)
		return
	}
	kode, _ := k["kode"].(string)
	nama, _ := k["nama"].(string)
	rec := Record{
		Karyawan: kode, Nama: nama, Tanggal: Tanggal(now), JamMasuk: &now,
		LatMasuk: absen.Lokasi.Lat, LngMasuk: absen.Lokasi.Lng, JarakMasuk: jarak,
		LokasiMasuk: lok.Nama, Terlambat: Terlambat(now), FotoMasuk: absen.Foto,
	}
	if err := h.store.Masuk(rec); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"record": rec.public()})
}

// Pulang: POST /api/absensi/pulang {lat, lng, foto}
func (h *Handler) Pulang(w http.ResponseWriter, r *http.Request) {
	k, ok := h.karyawanSaya(w, r)
	if !ok {
		return
	}
	absen, ok := decodeAbsen(w, r)
	if !ok {
		return
	}
	now := time.Now().In(WIB)
	daftar, err := h.store.LokasiList()
	if err != nil {
		writeErr(w, err)
		return
	}
	lok, jarak, err := validasiAbsen(absen, daftar)
	if err != nil {
		writeErr(w, err)
		return
	}
	kode, _ := k["kode"].(string)
	tanggal := Tanggal(now)
	if err := h.store.Pulang(kode, tanggal, now, absen.Lokasi, lok.Nama, jarak, absen.Foto); err != nil {
		writeErr(w, err)
		return
	}
	rec, err := h.store.Get(kode, tanggal)
	if err != nil {
		writeErr(w, err)
		return
	}
	if rec == nil {
		writeErr(w, ErrBelumMasuk)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"record": rec.public()})
}

// public: data absensi tanpa foto (foto diambil lewat endpoint foto).
func (r Record) public() Record {
	r.FotoMasuk, r.FotoPulang = "", ""
	return r
}

// Rekap: GET /api/absensi/rekap?dari=YYYY-MM-DD&sampai=YYYY-MM-DD (Admin SDM / Manajer SDM).
func (h *Handler) Rekap(w http.ResponseWriter, r *http.Request) {
	if !h.kelola(w, r) {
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
	list, err := h.store.Rekap(dari, sampai)
	if err != nil {
		writeErr(w, err)
		return
	}
	karyawan, err := h.master.List("karyawan")
	if err != nil {
		writeErr(w, err)
		return
	}
	nama := map[string]string{}
	for _, k := range karyawan {
		nama[k["kode"].(string)], _ = k["nama"].(string)
	}
	for i := range list {
		list[i].Nama = nama[list[i].Karyawan]
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": list})
}

// Foto: GET /api/absensi/foto?karyawan=&tanggal=&jenis=masuk|pulang (Admin SDM / Manajer SDM).
func (h *Handler) Foto(w http.ResponseWriter, r *http.Request) {
	if !h.kelola(w, r) {
		return
	}
	q := r.URL.Query()
	jenis := q.Get("jenis")
	if jenis != "masuk" && jenis != "pulang" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Jenis foto harus masuk atau pulang"})
		return
	}
	foto, err := h.store.Foto(strings.ToUpper(q.Get("karyawan")), q.Get("tanggal"), jenis)
	if err != nil {
		writeErr(w, err)
		return
	}
	if foto == "" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Foto tidak ditemukan"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"foto": foto})
}

// LokasiList: GET /api/absensi/lokasi, dibuka semua role yang boleh membuka absensi.
func (h *Handler) LokasiList(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, pageAbsensi) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke absensi"})
		return
	}
	list, err := h.store.LokasiList()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"lokasi": list, "radius_meter": RadiusMeter, "kelola": auth.CanManageEntity(u, "karyawan")})
}

// LokasiTambah: POST /api/absensi/lokasi {nama, lokasi: "lat, lng"} (Admin SDM / Manajer SDM).
func (h *Handler) LokasiTambah(w http.ResponseWriter, r *http.Request) {
	if !h.kelola(w, r) {
		return
	}
	var in struct {
		Nama   string `json:"nama"`
		Lokasi string `json:"lokasi"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	nama := strings.TrimSpace(in.Nama)
	if nama == "" {
		writeErr(w, ErrInput("Nama lokasi wajib diisi"))
		return
	}
	if len(nama) > 100 {
		writeErr(w, ErrInput("Nama lokasi maksimal 100 karakter"))
		return
	}
	l, err := parseLokasi(in.Lokasi)
	if err != nil {
		writeErr(w, err)
		return
	}
	k, err := h.store.LokasiTambah(nama, l)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, k)
}

// LokasiHapus: DELETE /api/absensi/lokasi/{kode} (Admin SDM / Manajer SDM).
func (h *Handler) LokasiHapus(w http.ResponseWriter, r *http.Request) {
	if !h.kelola(w, r) {
		return
	}
	if err := h.store.LokasiHapus(strings.ToUpper(r.PathValue("kode"))); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseLokasi(s string) (Lokasi, error) {
	parts := strings.Split(strings.TrimSpace(s), ",")
	if len(parts) != 2 {
		return Lokasi{}, ErrInput("Lokasi harus berformat \"lat, lng\" (salin dari Google Maps)")
	}
	lat, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	lng, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	l := Lokasi{Lat: lat, Lng: lng}
	if err1 != nil || err2 != nil || !l.valid() {
		return Lokasi{}, ErrInput("Koordinat lokasi tidak valid")
	}
	return l, nil
}

// kelola: hanya role yang boleh mengelola data karyawan (Admin SDM, Manajer SDM, Administrator).
func (h *Handler) kelola(w http.ResponseWriter, r *http.Request) bool {
	u, _ := auth.CurrentUser(r)
	if !auth.CanManageEntity(u, "karyawan") {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses untuk mengelola absensi"})
		return false
	}
	return true
}
