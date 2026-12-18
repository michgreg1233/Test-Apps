// Package sdmdata: data SDM untuk menu SDM > Gaji, Pengajuan Cuti-Izin-Sakit, dan
// Pengajuan Perjalanan Dinas (Mich, 2026-12-16).
//
// Hak akses:
//   - Gaji: hanya Admin SDM dan Manajer SDM (KelolaData "gaji").
//   - Pengajuan cuti/izin/sakit dan perjalanan dinas: semua karyawan membuat pengajuan dan
//     melihat pengajuannya sendiri; Admin SDM dan Manajer SDM melihat semua dan memutuskan.
//   - Bukti penggunaan dana perjalanan dinas diunggah pemilik pengajuan atau Admin/Manajer SDM.
package sdmdata

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrNotFound   = errors.New("Data tidak ditemukan")
	ErrSudahPutus = errors.New("Pengajuan ini sudah diputuskan")
)

// InputError: isian tidak valid (HTTP 400).
type InputError string

func (e InputError) Error() string { return string(e) }

// Gaji adalah gaji dan masa PKWT satu karyawan. Tanggal dalam format YYYY-MM-DD, kosong bila belum diisi.
type Gaji struct {
	Karyawan      string `json:"karyawan"`
	NIP           string `json:"nip"`
	Nama          string `json:"nama"`
	Total         int64  `json:"total"`
	GajiPokok     int64  `json:"gaji_pokok"`
	Tunjangan     int64  `json:"tunjangan"`
	TunjJabatan   int64  `json:"tunj_jabatan"`
	TunjMakan     int64  `json:"tunj_makan"`
	TunjTransport int64  `json:"tunj_transport"`
	PKWTAwal      string `json:"pkwt_awal"`
	PKWTAkhir     string `json:"pkwt_akhir"`
}

// Izin adalah pengajuan cuti, izin, atau sakit.
type Izin struct {
	Kode        string `json:"kode"`
	Karyawan    string `json:"karyawan"`
	Nama        string `json:"nama,omitempty"`
	Jenis       string `json:"jenis"` // Cuti | Izin | Sakit
	Mulai       string `json:"mulai"`
	Selesai     string `json:"selesai"`
	Alasan      string `json:"alasan"`
	Status      string `json:"status"` // Diajukan | Disetujui | Ditolak
	Catatan     string `json:"catatan,omitempty"`
	DiputusOleh string `json:"diputus_oleh,omitempty"`
}

// Bukti adalah berkas bukti penggunaan dana. Data (data URL) tidak ikut daftar.
type Bukti struct {
	ID    int64  `json:"id"`
	Nama  string `json:"nama"`
	Jenis string `json:"jenis"`
	Data  string `json:"-"`
}

// Perjadin adalah pengajuan perjalanan dinas.
type Perjadin struct {
	Kode        string  `json:"kode"`
	Karyawan    string  `json:"karyawan"`
	Nama        string  `json:"nama,omitempty"`
	Tujuan      string  `json:"tujuan"`
	Berangkat   string  `json:"berangkat"`
	Kembali     string  `json:"kembali"`
	Keperluan   string  `json:"keperluan"`
	Nominal     int64   `json:"nominal"`
	Status      string  `json:"status"`
	Catatan     string  `json:"catatan,omitempty"`
	DiputusOleh string  `json:"diputus_oleh,omitempty"`
	Bukti       []Bukti `json:"bukti"`
	BisaUnggah  bool    `json:"bisa_unggah"` // hanya pemilik pengajuan yang boleh mengunggah bukti
}

const (
	StatusDiajukan  = "Diajukan"
	StatusDisetujui = "Disetujui"
	StatusDitolak   = "Ditolak"
	maksBuktiBytes  = 2 * 1024 * 1024
)

var jenisIzin = []string{"Cuti", "Izin", "Sakit"}

// ValidasiTanggal: format YYYY-MM-DD, dan selesai tidak sebelum mulai.
func ValidasiRentang(mulai, selesai, labelMulai, labelSelesai string) error {
	a, err := time.Parse("2006-01-02", mulai)
	if err != nil {
		return InputError(labelMulai + " harus berformat tanggal")
	}
	b, err := time.Parse("2006-01-02", selesai)
	if err != nil {
		return InputError(labelSelesai + " harus berformat tanggal")
	}
	if b.Before(a) {
		return InputError(labelSelesai + " tidak boleh sebelum " + strings.ToLower(labelMulai))
	}
	return nil
}

// RentangPeriode: periode gaji "YYYY-MM" → tanggal pertama dan terakhir bulan itu (YYYY-MM-DD).
func RentangPeriode(periode string) (string, string, error) {
	awal, err := time.Parse("2006-01", periode)
	if err != nil {
		return "", "", InputError("Periode harus berformat YYYY-MM")
	}
	akhir := awal.AddDate(0, 1, -1)
	return awal.Format("2006-01-02"), akhir.Format("2006-01-02"), nil
}

func ValidasiIzin(jenis string) error {
	for _, j := range jenisIzin {
		if j == jenis {
			return nil
		}
	}
	return InputError("Jenis harus salah satu dari: Cuti, Izin, Sakit")
}

// ValidasiBukti: berkas gambar atau PDF, maksimal 2 MB.
func ValidasiBukti(nama, data string) (string, error) {
	nama = strings.TrimSpace(nama)
	if nama == "" {
		return "", InputError("Nama berkas wajib diisi")
	}
	if len(nama) > 120 {
		return "", InputError("Nama berkas maksimal 120 karakter")
	}
	jenis := ""
	for _, p := range []string{"image/jpeg", "image/png", "image/webp", "application/pdf"} {
		if strings.HasPrefix(data, "data:"+p+";base64,") {
			jenis = p
		}
	}
	if jenis == "" {
		return "", InputError("Berkas harus JPEG, PNG, WebP, atau PDF")
	}
	if len(data) > maksBuktiBytes*4/3+64 {
		return "", InputError("Berkas maksimal 2 MB")
	}
	return jenis, nil
}

// ValidasiGaji: nominal tidak negatif, dan PKWT akhir tidak sebelum PKWT awal bila keduanya diisi.
// IsiBagian menghitung ulang rincian gaji (pokok, tunjangan, dan bagiannya) dari Total.
func (g *Gaji) IsiBagian() {
	b := BagikanTotal(g.Total)
	g.GajiPokok = b.GajiPokok
	g.TunjJabatan = b.TunjJabatan
	g.TunjMakan = b.TunjMakan
	g.TunjTransport = b.TunjTransport
	g.Tunjangan = b.TunjJabatan + b.TunjMakan + b.TunjTransport
}

func ValidasiGaji(g Gaji) error {
	if g.Total < 0 {
		return InputError("Total gaji tidak boleh negatif")
	}
	if g.PKWTAwal != "" || g.PKWTAkhir != "" {
		if err := ValidasiRentang(g.PKWTAwal, g.PKWTAkhir, "Tanggal awal PKWT", "Tanggal akhir PKWT"); err != nil {
			return err
		}
	}
	return nil
}
