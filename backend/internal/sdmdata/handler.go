package sdmdata

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/absensi"
	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/master"
)

const (
	pageGaji     = "sdm/gaji"
	pageIzin     = "sdm/pengajuan-cuti-izin-sakit"
	pagePerjadin = "sdm/perjalanan-dinas"
	entityKelola = "karyawan" // Admin SDM dan Manajer SDM: memutuskan pengajuan, melihat semua
	entityGaji   = "gaji"     // Admin SDM dan Manajer SDM: melihat dan mengubah gaji
	maksAlasan   = 500
)

// Handler melayani /api/sdm/*. Semua rute harus dibungkus auth.Handler.Protect.
type Handler struct {
	store  Store
	master master.Repo
	absen  absensi.Store // rekap absensi, dipakai untuk jumlah keterlambatan di slip gaji
}

func NewHandler(store Store, m master.Repo, absen absensi.Store) *Handler {
	return &Handler{store: store, master: m, absen: absen}
}

func writeJSON(w http.ResponseWriter, status int, v any) { auth.WriteJSON(w, status, v) }

func writeErr(w http.ResponseWriter, err error) {
	var ie InputError
	switch {
	case errors.As(err, &ie):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrNotFound), errors.Is(err, master.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Data tidak ditemukan"})
	case errors.Is(err, ErrSudahPutus), errors.Is(err, ErrSudahAda), errors.Is(err, ErrPeriodeTerkunci):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		log.Printf("kesalahan sdmdata: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Terjadi kesalahan di server. Coba lagi nanti."})
	}
}

// akses memeriksa halaman dan mengembalikan user + kode karyawan miliknya ("" bila akunnya tidak terhubung).
func (h *Handler) akses(w http.ResponseWriter, r *http.Request, page string) (auth.User, string, bool) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, page) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke halaman ini"})
		return u, "", false
	}
	me := ""
	if k, err := h.master.KaryawanByUsername(u.Username); err == nil {
		me, _ = k["kode"].(string)
	} else if !errors.Is(err, master.ErrNotFound) {
		writeErr(w, err)
		return u, "", false
	}
	return u, me, true
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 3<<20)).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return false
	}
	return true
}

// ---- Gaji ----

type gajiRow struct {
	Kode          string `json:"kode"`
	NIP           string `json:"nip"`
	Nama          string `json:"nama"`
	Jabatan       string `json:"jabatan"`
	Departemen    string `json:"departemen"` // nama unit pelayanan karyawan; "Pusat" bila tidak punya unit
	Penempatan    string `json:"penempatan"`
	StatusKerja   string `json:"status_kerja"`
	Status        string `json:"status"`
	NoRekening    string `json:"no_rekening"`
	Total         int64  `json:"total"`
	GajiPokok     int64  `json:"gaji_pokok"`
	Tunjangan     int64  `json:"tunjangan"`
	TunjJabatan   int64  `json:"tunj_jabatan"`
	TunjMakan     int64  `json:"tunj_makan"`
	TunjTransport int64  `json:"tunj_transport"`
	PKWTAwal      string `json:"pkwt_awal"`
	PKWTAkhir     string `json:"pkwt_akhir"`
}

// ListGaji: GET /api/sdm/gaji → seluruh karyawan terdaftar dengan gaji dan PKWT-nya.
func (h *Handler) ListGaji(w http.ResponseWriter, r *http.Request) {
	u, _, ok := h.akses(w, r, pageGaji)
	if !ok {
		return
	}
	if !auth.CanManageEntity(u, entityGaji) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Gaji hanya bisa dilihat Admin SDM dan Manajer SDM"})
		return
	}
	karyawan, err := h.master.List("karyawan")
	if err != nil {
		writeErr(w, err)
		return
	}
	gaji, err := h.store.ListGaji()
	if err != nil {
		writeErr(w, err)
		return
	}
	unitNama, err := h.namaUnit()
	if err != nil {
		writeErr(w, err)
		return
	}
	rows := make([]gajiRow, 0, len(karyawan))
	for _, k := range karyawan {
		kode, _ := k["kode"].(string)
		departemen := str(k["penempatan"])
		if n, ok := unitNama[str(k["unit"])]; ok {
			departemen = n
		} else if departemen == master.PenempatanPusat {
			departemen = "Pusat"
		}
		row := gajiRow{Kode: kode, NIP: str(k["nip"]), Nama: str(k["nama"]), Jabatan: str(k["jabatan"]), NoRekening: str(k["no_rekening"]),
			Departemen: departemen, Penempatan: str(k["penempatan"]), StatusKerja: str(k["status_kerja"]), Status: str(k["status"])}
		if g, ok := gaji[kode]; ok {
			row.Total, row.GajiPokok, row.Tunjangan = g.Total, g.GajiPokok, g.Tunjangan
			row.TunjJabatan, row.TunjMakan, row.TunjTransport = g.TunjJabatan, g.TunjMakan, g.TunjTransport
			row.PKWTAwal, row.PKWTAkhir = g.PKWTAwal, g.PKWTAkhir
		}
		rows = append(rows, row)
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": rows, "bisa_ubah": true})
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

// namaUnit: kode unit pelayanan → nama unit.
func (h *Handler) namaUnit() (map[string]string, error) {
	list, err := h.master.List("unit-pelayanan")
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(list))
	for _, u := range list {
		kode, _ := u["kode"].(string)
		out[kode] = str(u["nama"])
	}
	return out, nil
}

// Keterlambatan: GET /api/sdm/gaji/{kode}/keterlambatan?periode=YYYY-MM
// Menghitung jumlah absen masuk yang terlambat selama satu periode gaji (bulan kalender WIB).
func (h *Handler) Keterlambatan(w http.ResponseWriter, r *http.Request) {
	u, _, ok := h.akses(w, r, pageGaji)
	if !ok {
		return
	}
	if !auth.CanManageEntity(u, entityGaji) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Data gaji hanya bisa dilihat Admin SDM dan Manajer SDM"})
		return
	}
	periode := r.URL.Query().Get("periode")
	dari, sampai, err := RentangPeriode(periode)
	if err != nil {
		writeErr(w, err)
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if _, err := h.master.Karyawan(kode); err != nil {
		writeErr(w, err)
		return
	}
	list, err := h.absen.Rekap(dari, sampai)
	if err != nil {
		writeErr(w, err)
		return
	}
	jumlah := 0
	for _, a := range list {
		if a.Karyawan == kode && a.Terlambat {
			jumlah++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"periode": periode, "dari": dari, "sampai": sampai, "jumlah_terlambat": jumlah})
}

// SetGaji: PUT /api/sdm/gaji/{kode} {total, pkwt_awal, pkwt_akhir}
func (h *Handler) SetGaji(w http.ResponseWriter, r *http.Request) {
	u, _, ok := h.akses(w, r, pageGaji)
	if !ok {
		return
	}
	if !auth.CanManageEntity(u, entityGaji) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Gaji hanya bisa diubah Admin SDM dan Manajer SDM"})
		return
	}
	var in struct {
		Total     int64  `json:"total"`
		PKWTAwal  string `json:"pkwt_awal"`
		PKWTAkhir string `json:"pkwt_akhir"`
	}
	if !decode(w, r, &in) {
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if _, err := h.master.Karyawan(kode); err != nil {
		writeErr(w, err)
		return
	}
	g := Gaji{Karyawan: kode, Total: in.Total,
		PKWTAwal: strings.TrimSpace(in.PKWTAwal), PKWTAkhir: strings.TrimSpace(in.PKWTAkhir)}
	if err := ValidasiGaji(g); err != nil {
		writeErr(w, err)
		return
	}
	g.IsiBagian()
	if err := h.store.SetGaji(g); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"kode": kode})
}

// ---- Pengajuan cuti, izin, sakit ----

// ListIzin: GET /api/sdm/izin. Karyawan hanya melihat pengajuannya sendiri.
func (h *Handler) ListIzin(w http.ResponseWriter, r *http.Request) {
	u, me, ok := h.akses(w, r, pageIzin)
	if !ok {
		return
	}
	list, err := h.store.ListIzin()
	if err != nil {
		writeErr(w, err)
		return
	}
	kelola := auth.CanManageEntity(u, entityKelola)
	out := []Izin{}
	for _, i := range list {
		if kelola || (me != "" && i.Karyawan == me) {
			out = append(out, i)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": out, "bisa_putus": kelola, "bisa_pilih_karyawan": kelola})
}

// CreateIzin: POST /api/sdm/izin {karyawan?, jenis, mulai, selesai, alasan}
func (h *Handler) CreateIzin(w http.ResponseWriter, r *http.Request) {
	u, me, ok := h.akses(w, r, pageIzin)
	if !ok {
		return
	}
	var in struct {
		Karyawan string `json:"karyawan"`
		Jenis    string `json:"jenis"`
		Mulai    string `json:"mulai"`
		Selesai  string `json:"selesai"`
		Alasan   string `json:"alasan"`
	}
	if !decode(w, r, &in) {
		return
	}
	pemohon, ok := h.pemohon(w, u, me, in.Karyawan)
	if !ok {
		return
	}
	if err := ValidasiIzin(in.Jenis); err != nil {
		writeErr(w, err)
		return
	}
	if err := ValidasiRentang(in.Mulai, in.Selesai, "Tanggal mulai", "Tanggal selesai"); err != nil {
		writeErr(w, err)
		return
	}
	alasan := strings.TrimSpace(in.Alasan)
	if alasan == "" || len(alasan) > maksAlasan {
		writeErr(w, InputError("Alasan wajib diisi, maksimal 500 karakter"))
		return
	}
	created, err := h.store.CreateIzin(Izin{Karyawan: pemohon, Jenis: in.Jenis, Mulai: in.Mulai, Selesai: in.Selesai, Alasan: alasan})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// pemohon: karyawan yang mengajukan. Admin/Manajer SDM boleh memilih karyawan lain.
func (h *Handler) pemohon(w http.ResponseWriter, u auth.User, me, pilih string) (string, bool) {
	if pilih != "" && auth.CanManageEntity(u, entityKelola) {
		kode := strings.ToUpper(strings.TrimSpace(pilih))
		if _, err := h.master.Karyawan(kode); err != nil {
			writeErr(w, err)
			return "", false
		}
		return kode, true
	}
	if me == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Akun ini belum terhubung ke data karyawan"})
		return "", false
	}
	return me, true
}

// PutusIzin: PUT /api/sdm/izin/{kode}/keputusan {status, catatan}
func (h *Handler) PutusIzin(w http.ResponseWriter, r *http.Request) {
	u, me, ok := h.akses(w, r, pageIzin)
	if !ok {
		return
	}
	if !auth.CanManageEntity(u, entityKelola) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya Admin SDM dan Manajer SDM yang memutuskan pengajuan"})
		return
	}
	var in struct {
		Status  string `json:"status"`
		Catatan string `json:"catatan"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Status != StatusDisetujui && in.Status != StatusDitolak {
		writeErr(w, InputError("Status harus Disetujui atau Ditolak"))
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	list, err := h.store.ListIzin()
	if err != nil {
		writeErr(w, err)
		return
	}
	for _, i := range list {
		if i.Kode == kode && i.Karyawan == me && me != "" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Pengajuan sendiri tidak bisa diputuskan sendiri"})
			return
		}
	}
	if err := h.store.PutusIzin(kode, in.Status, strings.TrimSpace(in.Catatan), u.Name); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"kode": kode, "status": in.Status})
}

// ---- Perjalanan dinas ----

// ListPerjadin: GET /api/sdm/perjadin (metadata bukti saja).
func (h *Handler) ListPerjadin(w http.ResponseWriter, r *http.Request) {
	u, me, ok := h.akses(w, r, pagePerjadin)
	if !ok {
		return
	}
	list, err := h.store.ListPerjadin()
	if err != nil {
		writeErr(w, err)
		return
	}
	kelola := auth.CanManageEntity(u, entityKelola)
	out := []Perjadin{}
	for _, p := range list {
		if kelola || (me != "" && p.Karyawan == me) {
			p.BisaUnggah = me != "" && p.Karyawan == me
			out = append(out, p)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": out, "bisa_putus": kelola, "bisa_pilih_karyawan": kelola})
}

// CreatePerjadin: POST /api/sdm/perjadin {karyawan?, tujuan, berangkat, kembali, keperluan, nominal}
func (h *Handler) CreatePerjadin(w http.ResponseWriter, r *http.Request) {
	u, me, ok := h.akses(w, r, pagePerjadin)
	if !ok {
		return
	}
	var in struct {
		Karyawan  string `json:"karyawan"`
		Tujuan    string `json:"tujuan"`
		Berangkat string `json:"berangkat"`
		Kembali   string `json:"kembali"`
		Keperluan string `json:"keperluan"`
		Nominal   int64  `json:"nominal"`
	}
	if !decode(w, r, &in) {
		return
	}
	pemohon, ok := h.pemohon(w, u, me, in.Karyawan)
	if !ok {
		return
	}
	tujuan, keperluan := strings.TrimSpace(in.Tujuan), strings.TrimSpace(in.Keperluan)
	if tujuan == "" || keperluan == "" || len(tujuan) > 200 || len(keperluan) > maksAlasan {
		writeErr(w, InputError("Tujuan dan keperluan wajib diisi (tujuan maksimal 200, keperluan maksimal 500 karakter)"))
		return
	}
	if err := ValidasiRentang(in.Berangkat, in.Kembali, "Tanggal keberangkatan", "Tanggal kembali"); err != nil {
		writeErr(w, err)
		return
	}
	if in.Nominal < 0 {
		writeErr(w, InputError("Nominal biaya tidak boleh negatif"))
		return
	}
	created, err := h.store.CreatePerjadin(Perjadin{Karyawan: pemohon, Tujuan: tujuan, Berangkat: in.Berangkat,
		Kembali: in.Kembali, Keperluan: keperluan, Nominal: in.Nominal})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// PutusPerjadin: PUT /api/sdm/perjadin/{kode}/keputusan {status, catatan}
func (h *Handler) PutusPerjadin(w http.ResponseWriter, r *http.Request) {
	u, me, ok := h.akses(w, r, pagePerjadin)
	if !ok {
		return
	}
	if !auth.CanManageEntity(u, entityKelola) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya Admin SDM dan Manajer SDM yang memutuskan pengajuan"})
		return
	}
	var in struct {
		Status  string `json:"status"`
		Catatan string `json:"catatan"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Status != StatusDisetujui && in.Status != StatusDitolak {
		writeErr(w, InputError("Status harus Disetujui atau Ditolak"))
		return
	}
	if in.Status == StatusDitolak && strings.TrimSpace(in.Catatan) == "" {
		writeErr(w, InputError("Alasan penolakan wajib diisi"))
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	owner, err := h.store.PemilikPerjadin(kode)
	if err != nil {
		writeErr(w, err)
		return
	}
	if me != "" && owner == me {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Pengajuan sendiri tidak bisa diputuskan sendiri"})
		return
	}
	if err := h.store.PutusPerjadin(kode, in.Status, strings.TrimSpace(in.Catatan), u.Name); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"kode": kode, "status": in.Status})
}

// bolehBukti: pemilik pengajuan atau Admin/Manajer SDM. Bila hanyaPemilik, hanya pemilik yang lolos
// (dipakai untuk unggah: Admin/Manajer SDM hanya melihat bukti, tidak mengunggah).
func (h *Handler) bolehBukti(w http.ResponseWriter, r *http.Request, hanyaPemilik bool) (string, bool) {
	u, me, ok := h.akses(w, r, pagePerjadin)
	if !ok {
		return "", false
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	owner, err := h.store.PemilikPerjadin(kode)
	if err != nil {
		writeErr(w, err)
		return "", false
	}
	if owner != me && (hanyaPemilik || !auth.CanManageEntity(u, entityKelola)) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya pemilik pengajuan yang bisa mengunggah bukti"})
		return "", false
	}
	return kode, true
}

// UploadBukti: POST /api/sdm/perjadin/{kode}/bukti {nama, data}
func (h *Handler) UploadBukti(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.bolehBukti(w, r, true)
	if !ok {
		return
	}
	var in struct {
		Nama string `json:"nama"`
		Data string `json:"data"`
	}
	if !decode(w, r, &in) {
		return
	}
	jenis, err := ValidasiBukti(in.Nama, in.Data)
	if err != nil {
		writeErr(w, err)
		return
	}
	b, err := h.store.AddBukti(kode, Bukti{Nama: strings.TrimSpace(in.Nama), Jenis: jenis, Data: in.Data})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, Bukti{ID: b.ID, Nama: b.Nama, Jenis: b.Jenis})
}

// Bukti: GET /api/sdm/perjadin/{kode}/bukti/{id} → berkas untuk dilihat atau diunduh.
func (h *Handler) Bukti(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.bolehBukti(w, r, false)
	if !ok {
		return
	}
	var id int64
	for _, c := range r.PathValue("id") {
		if c < '0' || c > '9' {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Data tidak ditemukan"})
			return
		}
		id = id*10 + int64(c-'0')
	}
	b, err := h.store.GetBukti(kode, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": b.ID, "nama": b.Nama, "jenis": b.Jenis, "data": b.Data})
}

// ---- Periode gaji ----

const pagePeriodeGaji = "sdm/periode-gaji"

// periodeRow: satu baris tabel Periode Gaji. Baris total memakai Kode kosong.
type periodeRow struct {
	Kode                string `json:"kode"`
	NIP                 string `json:"nip"`
	Nama                string `json:"nama"`
	NoRekening          string `json:"no_rekening"`
	MetodeBayar         string `json:"metode_bayar"`
	Divisi              string `json:"divisi"`
	Jabatan             string `json:"jabatan"`
	Departemen          string `json:"departemen"`
	GajiPokok           int64  `json:"gaji_pokok"`
	Tunjangan           int64  `json:"tunjangan"`
	TunjJabatan         int64  `json:"tunj_jabatan"`
	TunjMakan           int64  `json:"tunj_makan"`
	TunjTransport       int64  `json:"tunj_transport"`
	TunjKomunikasi      int64  `json:"tunj_komunikasi"`
	Bonus               int64  `json:"bonus"`
	Lembur              int64  `json:"lembur"`
	Terlambat           int    `json:"terlambat"`
	PotonganTerlambat   int64  `json:"potongan_terlambat"`
	PotonganManual      int64  `json:"potongan_manual"`
	Potongan            int64  `json:"potongan"`
	BPJSKesehatan       int64  `json:"bpjs_kesehatan"`
	BPJSKetenagakerjaan int64  `json:"bpjs_ketenagakerjaan"`
	PPh                 int64  `json:"pph"`
	Iuran               int64  `json:"iuran"`
	PotonganPinjaman    int64  `json:"potongan_pinjaman"`
	GajiBersih          int64  `json:"gaji_bersih"`
}

func (r *periodeRow) tambah(o periodeRow) {
	r.GajiPokok += o.GajiPokok
	r.Tunjangan += o.Tunjangan
	r.TunjKomunikasi += o.TunjKomunikasi
	r.Bonus += o.Bonus
	r.Lembur += o.Lembur
	r.Potongan += o.Potongan
	r.PotonganTerlambat += o.PotonganTerlambat
	r.BPJSKesehatan += o.BPJSKesehatan
	r.BPJSKetenagakerjaan += o.BPJSKetenagakerjaan
	r.PPh += o.PPh
	r.Iuran += o.Iuran
	r.PotonganPinjaman += o.PotonganPinjaman
	r.GajiBersih += o.GajiBersih
}

// hitungPeriode: gaji, bonus, lembur, potongan, dan gaji bersih tiap karyawan untuk satu periode.
// Dipakai tampilan Periode Gaji dan saat periode disubmit (membuat slip).
func (h *Handler) hitungPeriode(periode string) ([]periodeRow, periodeRow, error) {
	karyawan, err := h.master.List("karyawan")
	if err != nil {
		return nil, periodeRow{}, err
	}
	gaji, err := h.store.ListGaji()
	if err != nil {
		return nil, periodeRow{}, err
	}
	tambahan, err := h.store.ListTambahan(periode)
	if err != nil {
		return nil, periodeRow{}, err
	}
	unitNama, err := h.namaUnit()
	if err != nil {
		return nil, periodeRow{}, err
	}
	dari, sampai, _ := RentangPeriode(periode)
	absen, err := h.absen.Rekap(dari, sampai)
	if err != nil {
		return nil, periodeRow{}, err
	}
	terlambat := map[string]int{}
	for _, a := range absen {
		if a.Terlambat {
			terlambat[a.Karyawan]++
		}
	}
	var total periodeRow
	rows := make([]periodeRow, 0, len(karyawan))
	for _, k := range karyawan {
		kode, _ := k["kode"].(string)
		g := gaji[kode]
		t := tambahan[kode]
		jumlahTerlambat := terlambat[kode]
		potTerlambat := PotonganTerlambat(g.GajiPokok, jumlahTerlambat)
		// Potongan absensi otomatis ditambahkan ke potongan manual sebelum dihitung gaji bersih.
		manual := t.Potongan
		t.Potongan += potTerlambat
		// Metode bayar slip selalu Transfer. Kolom metode_bayar karyawan tidak dipakai lagi (data lama tetap di database).
		metode := "TRANSFER"
		row := periodeRow{Kode: kode, NIP: str(k["nip"]), Nama: str(k["nama"]), NoRekening: str(k["no_rekening"]), MetodeBayar: metode,
			Divisi: str(k["divisi"]), Jabatan: str(k["jabatan"]), Departemen: departemenKaryawan(k, unitNama),
			GajiPokok: g.GajiPokok, Tunjangan: g.Tunjangan,
			TunjJabatan: g.TunjJabatan, TunjMakan: g.TunjMakan, TunjTransport: g.TunjTransport,
			TunjKomunikasi: t.TunjKomunikasi, Bonus: t.Bonus, Lembur: t.Lembur, Potongan: t.Potongan,
			BPJSKesehatan: t.BPJSKesehatan, BPJSKetenagakerjaan: t.BPJSKetenagakerjaan, PPh: t.PPh, Iuran: t.Iuran,
			PotonganPinjaman: t.PotonganPinjaman, GajiBersih: GajiBersih(g, t),
			Terlambat: jumlahTerlambat, PotonganTerlambat: potTerlambat, PotonganManual: manual}
		rows = append(rows, row)
		total.tambah(row)
	}
	return rows, total, nil
}

// ListPeriode: GET /api/sdm/periode-gaji?periode=YYYY-MM → data periode beserta status dan baris total.
// Hanya periode yang sudah dibuat di daftar periode yang bisa dibuka.
func (h *Handler) ListPeriode(w http.ResponseWriter, r *http.Request) {
	if !h.aksesPeriode(w, r) {
		return
	}
	periode := r.URL.Query().Get("periode")
	if _, _, err := RentangPeriode(periode); err != nil {
		writeErr(w, err)
		return
	}
	m, err := h.store.GetPeriodeMaster(periode)
	if err != nil {
		writeErr(w, InputError("Periode ini belum dibuat di daftar periode gaji"))
		return
	}
	rows, total, err := h.hitungPeriode(periode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"periode": periode, "status": m.Status, "rows": rows, "total": total})
}

// SetPeriode: PUT /api/sdm/periode-gaji/{kode}?periode=YYYY-MM {bonus, lembur, potongan}
func (h *Handler) SetPeriode(w http.ResponseWriter, r *http.Request) {
	u, _, ok := h.akses(w, r, pagePeriodeGaji)
	if !ok {
		return
	}
	if !auth.CanManageEntity(u, entityGaji) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Periode gaji hanya bisa diubah Admin SDM dan Manajer SDM"})
		return
	}
	periode := r.URL.Query().Get("periode")
	if _, _, err := RentangPeriode(periode); err != nil {
		writeErr(w, err)
		return
	}
	m, err := h.store.GetPeriodeMaster(periode)
	if err != nil {
		writeErr(w, InputError("Periode ini belum dibuat di daftar periode gaji"))
		return
	}
	if m.Status == StatusPeriodeSubmit {
		writeErr(w, ErrPeriodeTerkunci)
		return
	}
	var in Tambahan
	if !decode(w, r, &in) {
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if _, err := h.master.Karyawan(kode); err != nil {
		writeErr(w, err)
		return
	}
	t := in
	t.Karyawan = kode
	if err := ValidasiTambahan(t); err != nil {
		writeErr(w, err)
		return
	}
	if err := h.store.SetTambahan(periode, t); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"kode": kode, "periode": periode})
}
