package master

import (
	"testing"
	"time"
)

func TestLamaAntrianJam(t *testing.T) {
	kini := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

	if got := lamaAntrianJam(kini.Add(-90*time.Minute).Format(time.RFC3339), kini); got != 1 {
		t.Errorf("1,5 jam lalu: dapat %v, mau 1", got)
	}
	if got := lamaAntrianJam(kini.Add(-3*time.Hour), kini); got != 3 {
		t.Errorf("3 jam lalu (time.Time): dapat %v, mau 3", got)
	}
	if got := lamaAntrianJam(kini.Add(time.Hour).Format(time.RFC3339), kini); got != 0 {
		t.Errorf("waktu di masa depan: dapat %v, mau 0", got)
	}
	if got := lamaAntrianJam(nil, kini); got != nil {
		t.Errorf("tanpa waktu buat: dapat %v, mau nil", got)
	}
	if got := lamaAntrianJam("bukan-waktu", kini); got != nil {
		t.Errorf("waktu tidak terbaca: dapat %v, mau nil", got)
	}
}

func TestNomorVerifikator(t *testing.T) {
	daftar := []pemegangVerifikator{
		{Kode: "SVF-001", Username: "ani", Nama: "Ani"},
		{Kode: "SVF-002", Username: "budi", Nama: "Budi"},
		{Kode: "SVF-003", Username: "cici", Nama: "Cici"},
		{Kode: "SVF-004", Username: "dedi", Nama: "Dedi"},
	}
	if got := nomorVerifikator(daftar, "budi"); got != "2" {
		t.Errorf("budi: dapat %q, mau \"2\"", got)
	}
	if got := nomorVerifikator(daftar, "dedi"); got != "" {
		t.Errorf("urutan ke-4 tidak boleh masuk tabel: dapat %q", got)
	}
	if got := nomorVerifikator(daftar, "tamu"); got != "" {
		t.Errorf("bukan pemegang: dapat %q, mau kosong", got)
	}
	nama := namaVerifikator(daftar)
	if nama["1"] != "Ani" || nama["3"] != "Cici" || len(nama) != 3 {
		t.Errorf("nama verifikator salah: %v", nama)
	}
}
