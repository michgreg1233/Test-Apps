package lembur

import "testing"

// Hari kerja tambahan (Sabtu yang ditandai kerja) tidak dihitung libur, sehingga batas jam 4 jam.
func TestKerjaTambahanBukanLibur(t *testing.T) {
	tambahan := NewLibur(nil)
	tambahan["2026-12-19"] = false
	tgl := wib(2026, 12, 19) // Sabtu tanggal 19
	if EhLibur(tgl, tambahan) {
		t.Fatalf("sabtu tgl 19 yang ditandai kerja tambahan tidak boleh libur")
	}
	if got := MaksJam(tgl, tambahan); got != MaksJamKerja {
		t.Fatalf("maks jam = %v, want %v", got, MaksJamKerja)
	}
	if EhLibur(wib(2026, 12, 26), tambahan) == false {
		t.Fatalf("sabtu tgl 26 tanpa tanda tetap libur")
	}
}
