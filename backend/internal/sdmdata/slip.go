package sdmdata

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/master"
)

// Status periode gaji. Periode draf bisa diisi; periode yang sudah disubmit terkunci total.
const (
	StatusPeriodeDraf   = "draf"
	StatusPeriodeSubmit = "submit"
)

var (
	ErrSudahAda        = errors.New("Periode ini sudah dibuat")
	ErrPeriodeTerkunci = errors.New("Periode sudah disubmit dan terkunci")
)

// PeriodeMaster: satu periode gaji (bulan dan tahun). Periode lama yang tidak ada di sini tidak tampil dan tidak bisa diubah.
type PeriodeMaster struct {
	Periode       string `json:"periode"` // YYYY-MM
	Status        string `json:"status"`
	TanggalSubmit string `json:"tanggal_submit"`
}

// Slip: salinan slip gaji satu karyawan untuk satu periode, dibuat saat periode disubmit. Tidak berubah setelahnya.
type Slip struct {
	Periode         string `json:"periode"`
	Kode            string `json:"kode"`
	NIP             string `json:"nip"`
	Nama            string `json:"nama"`
	Jabatan         string `json:"jabatan"`
	Departemen      string `json:"departemen"`
	GajiPokok       int64  `json:"gaji_pokok"`
	TunjJabatan     int64  `json:"tunj_jabatan"`
	TunjMakan       int64  `json:"tunj_makan"`
	TunjTransport   int64  `json:"tunj_transport"`
	Bonus           int64  `json:"bonus"`
	Lembur          int64  `json:"lembur"`
	Terlambat       int    `json:"terlambat"`
	PotonganAbsensi int64  `json:"potongan_absensi"`
	PotonganLainnya int64  `json:"potongan_lainnya"`
	GajiBersih      int64  `json:"gaji_bersih"`
	NoRekening      string `json:"no_rekening"`
	MetodeBayar     string `json:"metode_bayar"`
}

// departemenKaryawan: nama unit pelayanan karyawan; "Pusat" bila tanpa unit (sama dengan Slip Gaji).
func departemenKaryawan(k map[string]any, unitNama map[string]string) string {
	departemen := str(k["penempatan"])
	if n, ok := unitNama[str(k["unit"])]; ok {
		departemen = n
	} else if departemen == master.PenempatanPusat {
		departemen = "Pusat"
	}
	return departemen
}

// aksesPeriode: hak lihat dan ubah periode gaji dan slip (sama dengan data gaji).
func (h *Handler) aksesPeriode(w http.ResponseWriter, r *http.Request) bool {
	u, _, ok := h.akses(w, r, pagePeriodeGaji)
	if !ok {
		return false
	}
	if !auth.CanManageEntity(u, entityGaji) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Periode gaji hanya bisa diakses Admin SDM dan Manajer SDM"})
		return false
	}
	return true
}

// ListPeriodeMaster: GET /api/sdm/periode → daftar periode gaji.
func (h *Handler) ListPeriodeMaster(w http.ResponseWriter, r *http.Request) {
	if !h.aksesPeriode(w, r) {
		return
	}
	list, err := h.store.ListPeriodeMaster()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": list})
}

// CreatePeriodeMaster: POST /api/sdm/periode {bulan, tahun} → membuat periode draf baru.
func (h *Handler) CreatePeriodeMaster(w http.ResponseWriter, r *http.Request) {
	if !h.aksesPeriode(w, r) {
		return
	}
	var in struct {
		Bulan int `json:"bulan"`
		Tahun int `json:"tahun"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Bulan < 1 || in.Bulan > 12 {
		writeErr(w, InputError("Bulan harus antara 1 sampai 12"))
		return
	}
	if in.Tahun < 2000 || in.Tahun > 2100 {
		writeErr(w, InputError("Tahun tidak valid"))
		return
	}
	periode := fmt.Sprintf("%04d-%02d", in.Tahun, in.Bulan)
	if err := h.store.CreatePeriodeMaster(periode); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"periode": periode})
}

// SubmitPeriode: POST /api/sdm/periode/{periode}/submit → membekukan data dan membuat slip semua karyawan.
func (h *Handler) SubmitPeriode(w http.ResponseWriter, r *http.Request) {
	if !h.aksesPeriode(w, r) {
		return
	}
	periode := r.PathValue("periode")
	if _, _, err := RentangPeriode(periode); err != nil {
		writeErr(w, err)
		return
	}
	m, err := h.store.GetPeriodeMaster(periode)
	if err != nil {
		writeErr(w, err)
		return
	}
	if m.Status == StatusPeriodeSubmit {
		writeErr(w, ErrPeriodeTerkunci)
		return
	}
	rows, _, err := h.hitungPeriode(periode)
	if err != nil {
		writeErr(w, err)
		return
	}
	slips := make([]Slip, 0, len(rows))
	for _, row := range rows {
		slips = append(slips, Slip{Periode: periode, Kode: row.Kode, NIP: row.NIP, Nama: row.Nama, Jabatan: row.Jabatan, Departemen: row.Departemen,
			GajiPokok: row.GajiPokok, TunjJabatan: row.TunjJabatan, TunjMakan: row.TunjMakan, TunjTransport: row.TunjTransport,
			Bonus: row.Bonus, Lembur: row.Lembur, Terlambat: row.Terlambat, PotonganAbsensi: row.PotonganTerlambat,
			PotonganLainnya: row.PotonganManual, GajiBersih: row.GajiBersih, NoRekening: row.NoRekening, MetodeBayar: row.MetodeBayar})
	}
	if err := h.store.SubmitPeriode(periode, slips, time.Now().Format("2006-01-02")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"periode": periode, "jumlah_slip": len(slips)})
}

// ListSlip: GET /api/sdm/slip?periode=YYYY-MM → slip semua karyawan untuk periode yang sudah disubmit.
func (h *Handler) ListSlip(w http.ResponseWriter, r *http.Request) {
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
		writeErr(w, err)
		return
	}
	slips, err := h.store.ListSlip(periode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"periode": periode, "status": m.Status, "rows": slips})
}

// pageSlipSaya: halaman slip gaji milik karyawan yang sedang login (sub-role Karyawan).
const pageSlipSaya = "sdm/slip-saya"

// ListSlipSaya: GET /api/slip/saya → slip gaji karyawan yang sedang login, dari semua periode yang sudah disubmit.
// Hanya slip milik sendiri yang dikirim; akun yang belum terhubung ke data karyawan tidak mendapat apa-apa.
func (h *Handler) ListSlipSaya(w http.ResponseWriter, r *http.Request) {
	_, me, ok := h.akses(w, r, pageSlipSaya)
	if !ok {
		return
	}
	if me == "" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Akun ini belum terhubung ke data karyawan"})
		return
	}
	periode, err := h.store.ListPeriodeMaster()
	if err != nil {
		writeErr(w, err)
		return
	}
	out := []Slip{}
	for _, m := range periode {
		if m.Status != StatusPeriodeSubmit {
			continue
		}
		slips, err := h.store.ListSlip(m.Periode)
		if err != nil {
			writeErr(w, err)
			return
		}
		for _, s := range slips {
			if s.Kode == me {
				out = append(out, s)
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": out})
}
