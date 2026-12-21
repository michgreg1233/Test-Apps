package master

import (
	"time"
)

// Waktu per tahap pengajuan (Mich, 2026-12-19), dihitung dalam jam penuh:
//   - Bisnis: dari pengajuan dibuat sampai Approve di Pelengkapan Data / Berkas (lengkap_pada).
//   - Bank: dari lengkap_pada sampai pemeriksaan SLIK selesai (slik_diperiksa_pada).
//   - Ops: dari verifikator_diambil_pada sampai sekarang (verifikator dan komite).
// Yang belum sampai tahapnya bernilai 0; tahap yang sedang berjalan dihitung sampai kini.

// waktuPenuh: kolom waktu yang disimpan lengkap (RFC3339), bukan hanya tanggal.
var waktuPenuh = map[string]bool{
	"lengkap_pada":             true,
	"slik_diperiksa_pada":      true,
	"verifikator_diambil_pada": true,
	"komite_masuk_pada":        true,
}

// TahapWaktu: lama tiap tahap dalam jam penuh.
type TahapWaktu struct {
	Bisnis any
	Bank   any
	Ops    any
}

// waktuDari: membaca nilai waktu dari penyimpanan memori (string RFC3339) atau PostgreSQL (time.Time).
func waktuDari(v any) (time.Time, bool) {
	switch x := v.(type) {
	case time.Time:
		return x, !x.IsZero()
	case string:
		t, err := time.Parse(time.RFC3339, x)
		if err != nil {
			return time.Time{}, false
		}
		return t, true
	}
	return time.Time{}, false
}

// waktuTahapDari menghitung Bisnis, Bank, dan Ops dalam jam penuh. nil bila waktu pembuatan tidak terbaca.
func waktuTahapDari(baris Row, kini time.Time) TahapWaktu {
	dibuat, ok := waktuDari(baris["created_at"])
	if !ok {
		return TahapWaktu{}
	}
	lengkap, sudahLengkap := waktuDari(baris["lengkap_pada"])
	slik, sudahSlik := waktuDari(baris["slik_diperiksa_pada"])

	var hasil TahapWaktu
	akhirBisnis := kini
	if sudahLengkap {
		akhirBisnis = lengkap
	}
	hasil.Bisnis = jamPenuh(akhirBisnis.Sub(dibuat))

	if sudahLengkap {
		akhirBank := kini
		if sudahSlik {
			akhirBank = slik
		}
		hasil.Bank = jamPenuh(akhirBank.Sub(lengkap))
	} else {
		hasil.Bank = 0
	}

	// Ops berjalan sendiri: mulai saat pengajuan masuk verifikator, tidak dihentikan oleh Bank (Mich, 2026-12-21).
	if masuk, sudahMasuk := waktuDari(baris["verifikator_diambil_pada"]); sudahMasuk {
		hasil.Ops = jamPenuh(kini.Sub(masuk))
	} else {
		hasil.Ops = 0
	}
	return hasil
}

// jamPenuh: selisih dalam jam penuh, tidak pernah negatif.
func jamPenuh(d time.Duration) int {
	jam := int(d.Hours())
	if jam < 0 {
		return 0
	}
	return jam
}
