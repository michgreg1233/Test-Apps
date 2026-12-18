package lembur

import (
	"testing"
	"time"

	"github.com/koperasi-cempaka/backend/internal/absensi"
)

func wib(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 9, 0, 0, 0, absensi.WIB)
}

func TestEhLibur(t *testing.T) {
	tambahan := Libur{"2026-12-16": true} // Rabu, tanggal merah tambahan
	cases := []struct {
		name string
		t    time.Time
		want bool
	}{
		{"senin kerja", wib(2026, 12, 14), false},
		{"sabtu tgl 5 (minggu pertama) kerja", wib(2026, 12, 5), false},
		{"sabtu tgl 12 libur", wib(2026, 12, 12), true},
		{"minggu libur", wib(2026, 12, 13), true},
		{"rabu tanggal merah libur", wib(2026, 12, 16), true},
		{"sabtu 2 januari kerja", wib(2027, 1, 2), false},
	}
	for _, c := range cases {
		if got := EhLibur(c.t, tambahan); got != c.want {
			t.Errorf("%s: EhLibur = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestValidasiJam(t *testing.T) {
	tambahan := Libur{"2026-12-16": true}
	cases := []struct {
		name    string
		t       time.Time
		jam     float64
		wantErr bool
	}{
		{"kerja 4 jam", wib(2026, 12, 14), 4, false},
		{"kerja 4,5 jam ditolak", wib(2026, 12, 14), 4.5, true},
		{"kerja 0 jam ditolak", wib(2026, 12, 14), 0, true},
		{"kerja 0,25 jam ditolak", wib(2026, 12, 14), 0.25, true},
		{"kerja 0,5 jam", wib(2026, 12, 14), 0.5, false},
		{"libur 8 jam", wib(2026, 12, 13), 8, false},
		{"libur 8,5 jam ditolak", wib(2026, 12, 13), 8.5, true},
		{"tanggal merah dihitung libur (8 jam)", wib(2026, 12, 16), 8, false},
		{"tanggal merah 4,5 jam boleh (hari libur)", wib(2026, 12, 16), 4.5, false},
		{"tanggal merah 8,5 jam ditolak", wib(2026, 12, 16), 8.5, true},
	}
	for _, c := range cases {
		err := ValidasiJam(c.t, c.jam, tambahan)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", c.name, err, c.wantErr)
		}
	}
}

func TestMemStoreAlurManajer(t *testing.T) {
	s := NewMemStore()
	if err := s.Tambah([]Pengajuan{{Karyawan: "K-1", Tanggal: "2026-12-14", Jam: 2, Status: StatusDisetujui}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Tambah([]Pengajuan{{Karyawan: "K-2", Tanggal: "2026-12-14", Jam: 1, Status: StatusDiajukan}}); err != nil {
		t.Fatal(err)
	}
	list, _ := s.List("")
	if len(list) != 2 {
		t.Fatalf("jumlah = %d, want 2", len(list))
	}
	kode := ""
	for _, r := range list {
		if r.Karyawan == "K-2" {
			kode = r.Kode
		}
	}
	if err := s.Putus(kode, StatusDisetujui, "mgr"); err != nil {
		t.Fatalf("Putus: %v", err)
	}
	if err := s.Putus(kode, StatusDitolak, "mgr"); err != ErrSudahDiputus {
		t.Fatalf("putus kedua: err = %v, want ErrSudahDiputus", err)
	}
	if err := s.Putus("LBR-999999", StatusDitolak, "mgr"); err != ErrTidakAda {
		t.Fatalf("kode tidak ada: err = %v, want ErrTidakAda", err)
	}
}
