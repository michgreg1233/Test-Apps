package master

import (
	"testing"
	"time"
)

func TestWaktuTahapDari(t *testing.T) {
	dibuat := time.Date(2026, 12, 19, 8, 0, 0, 0, time.UTC)
	lengkap := dibuat.Add(3 * time.Hour)
	slik := lengkap.Add(5 * time.Hour)
	kini := slik.Add(2 * time.Hour)

	// Masih di Pelengkapan: hanya Bisnis yang berjalan.
	t1 := waktuTahapDari(Row{"created_at": dibuat}, kini)
	if t1.Bisnis != 10 || t1.Bank != 0 || t1.Ops != 0 {
		t.Fatalf("pelengkapan: %+v", t1)
	}
	// Sudah Approve, belum SLIK: Bisnis berhenti, Bank berjalan.
	t2 := waktuTahapDari(Row{"created_at": dibuat, "lengkap_pada": lengkap.Format(time.RFC3339)}, kini)
	if t2.Bisnis != 3 || t2.Bank != 7 || t2.Ops != 0 {
		t.Fatalf("slik belum: %+v", t2)
	}
	// Sudah SLIK: Bank berhenti, Ops berjalan.
	t3 := waktuTahapDari(Row{"created_at": dibuat, "lengkap_pada": lengkap, "slik_diperiksa_pada": slik}, kini)
	if t3.Bisnis != 3 || t3.Bank != 5 || t3.Ops != 0 {
		t.Fatalf("slik selesai, belum verifikator: %+v", t3)
	}
	// Bank dan Ops jalan bersamaan: Ops mulai saat masuk verifikator, Bank tetap sampai SLIK selesai.
	masuk := lengkap.Add(4 * time.Hour)
	t4b := waktuTahapDari(Row{"created_at": dibuat, "lengkap_pada": lengkap, "verifikator_diambil_pada": masuk.Format(time.RFC3339)}, kini)
	if t4b.Bank != 7 || t4b.Ops != 3 {
		t.Fatalf("bank dan ops bersamaan: %+v", t4b)
	}
	// Waktu pembuatan tidak terbaca: semua nol.
	t5 := waktuTahapDari(Row{}, kini)
	if t5.Bisnis != nil || t5.Bank != nil || t5.Ops != nil {
		t.Fatalf("tanpa created_at: %+v", t5)
	}
}
