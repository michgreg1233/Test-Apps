// Package lembur mengatur pengajuan lembur (total jam, tanpa nilai rupiah).
//
// Aturan (Mich, 2026-12-18):
//   - Hari libur: Sabtu dan Minggu, kecuali Sabtu tanggal 1–7 (hari kerja), ditambah tanggal
//     merah dan libur lain dari tombol Hari Libur di menu Absensi.
//   - Batas jam per entri: hari kerja maksimal 4 jam, hari libur maksimal 8 jam.
//   - Jam dihitung per 0,5 jam.
//   - Karyawan mengajukan sendiri (perlu disetujui Manajer SDM), atau Manajer SDM langsung
//     mencatat untuk banyak karyawan sekaligus (langsung disetujui).
package lembur

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/koperasi-cempaka/backend/internal/absensi"
)

const (
	MaksJamKerja = 4.0
	MaksJamLibur = 8.0

	StatusDiajukan  = "Diajukan"
	StatusDisetujui = "Disetujui"
	StatusDitolak   = "Ditolak"
)

// Libur: tanggal (YYYY-MM-DD) yang ditandai dari tombol Hari Libur. Nilai true berarti libur,
// false berarti hari kerja tambahan (dihitung kerja walau Sabtu atau Minggu).
type Libur map[string]bool

// NewLibur mengubah daftar hari libur absensi menjadi Libur.
func NewLibur(list []absensi.HariLibur) Libur {
	out := Libur{}
	for _, h := range list {
		out[h.Tanggal] = !h.KerjaTambahan
	}
	return out
}

// EhLibur melaporkan apakah tanggal t dihitung hari libur.
func EhLibur(t time.Time, tambahan Libur) bool {
	t = t.In(absensi.WIB)
	if v, ok := tambahan[t.Format("2006-01-02")]; ok {
		return v
	}
	return !absensi.HariKerja(t)
}

// MaksJam: batas jam lembur untuk satu tanggal.
func MaksJam(t time.Time, tambahan Libur) float64 {
	if EhLibur(t, tambahan) {
		return MaksJamLibur
	}
	return MaksJamKerja
}

// ValidasiJam memeriksa jumlah jam lembur untuk satu tanggal.
func ValidasiJam(t time.Time, jam float64, tambahan Libur) error {
	if jam <= 0 {
		return absensi.ErrInput("Jumlah jam lembur harus lebih dari 0")
	}
	if math.Mod(jam*2, 1) != 0 {
		return absensi.ErrInput("Jumlah jam lembur harus kelipatan 0,5 jam")
	}
	if maks := MaksJam(t, tambahan); jam > maks {
		jenis := "hari kerja"
		if EhLibur(t, tambahan) {
			jenis = "hari libur"
		}
		return absensi.ErrInput(fmt.Sprintf("Lembur pada %s maksimal %s jam", jenis, strconv.FormatFloat(maks, 'f', -1, 64)))
	}
	return nil
}

// ParseTanggal membaca tanggal YYYY-MM-DD menurut WIB.
func ParseTanggal(s string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", s, absensi.WIB)
	if err != nil {
		return time.Time{}, absensi.ErrInput("Tanggal tidak valid")
	}
	return t, nil
}
