package absensi

import (
	"errors"
	"testing"
)

func TestKodeUntukSlot(t *testing.T) {
	for slot, want := range map[string]string{"masuk": "IMS", "pulang": "IPC"} {
		got, err := KodeUntukSlot(slot)
		if err != nil || got != want {
			t.Fatalf("KodeUntukSlot(%q) = %q, %v; mau %q", slot, got, err, want)
		}
	}
	if _, err := KodeUntukSlot("lain"); err == nil {
		t.Fatal("slot tidak dikenal harus ditolak")
	}
}

func TestValidasiKodeAbsen(t *testing.T) {
	if _, err := ValidasiKodeAbsen("", "2026-12-01", "masuk"); err == nil {
		t.Fatal("karyawan kosong harus ditolak")
	}
	if _, err := ValidasiKodeAbsen("K1", "01-12-2026", "masuk"); err == nil {
		t.Fatal("tanggal dengan format salah harus ditolak")
	}
	k, err := ValidasiKodeAbsen("K1", "2026-12-01", "pulang")
	if err != nil || k.Kode != "IPC" || k.Slot != "pulang" {
		t.Fatalf("ValidasiKodeAbsen pulang = %+v, %v; mau kode IPC", k, err)
	}
}

func TestMemStoreKode(t *testing.T) {
	s := NewMemStore()
	if err := s.KodeSimpan(KodeAbsen{Karyawan: "K1", Tanggal: "2026-12-01", Slot: "masuk", Kode: "IMS"}); err != nil {
		t.Fatal(err)
	}
	if err := s.KodeSimpan(KodeAbsen{Karyawan: "K1", Tanggal: "2026-12-01", Slot: "pulang", Kode: "IPC"}); err != nil {
		t.Fatal(err)
	}
	list, _ := s.KodeList("2026-12-01", "2026-12-31")
	if len(list) != 2 {
		t.Fatalf("slot berbeda harus tersimpan dua-duanya, dapat %d", len(list))
	}
	// Simpan lagi pada slot yang sama menggantikan kode lama, tidak menambah baris.
	if err := s.KodeSimpan(KodeAbsen{Karyawan: "K1", Tanggal: "2026-12-01", Slot: "masuk", Kode: "IPC"}); err != nil {
		t.Fatal(err)
	}
	list, _ = s.KodeList("2026-12-01", "2026-12-31")
	if len(list) != 2 {
		t.Fatalf("slot yang sama harus diganti, bukan ditambah; dapat %d baris", len(list))
	}
	if err := s.KodeHapus("K1", "2026-12-01", "pulang"); err != nil {
		t.Fatal(err)
	}
	if err := s.KodeHapus("K1", "2026-12-01", "pulang"); !errors.Is(err, ErrKodeTidakAda) {
		t.Fatalf("hapus kedua harus ErrKodeTidakAda, dapat %v", err)
	}
	list, _ = s.KodeList("2026-12-02", "2026-12-31")
	if len(list) != 0 {
		t.Fatalf("rentang tanpa data harus kosong, dapat %d", len(list))
	}
}
