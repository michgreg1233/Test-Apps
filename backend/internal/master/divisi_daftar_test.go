package master

import "testing"

// Divisi karyawan: daftar terbaru (Mich, 2026-12-22) diterima; nilai lama yang sudah dihapus ditolak.
func TestDivisiDaftarTerbaru(t *testing.T) {
	baru := []string{"Bisnis", "Collection & Banpot", "Jaringan Pemasaran Area Bandung", "Kepatuhan & Kelembagaan", "Keuangan", "Operasional", "SDM", "ASDIR"}
	if len(DivisiList) != len(baru) {
		t.Fatalf("DivisiList berisi %d divisi, seharusnya %d", len(DivisiList), len(baru))
	}
	for _, d := range baru {
		if _, _, err := validate("karyawan", map[string]string{"nama": "Uji", "divisi": d}); err != nil {
			t.Errorf("divisi %q harus diterima: %v", d, err)
		}
	}
	lama := []string{"BISNIS", "KEUANGAN", "MCS", "OPERASIONAL", "SDM & SARANA", "KESEKRETARIATAN"}
	for _, d := range lama {
		if _, _, err := validate("karyawan", map[string]string{"nama": "Uji", "divisi": d}); err == nil {
			t.Errorf("divisi lama %q seharusnya ditolak", d)
		}
	}
}
