package master

import (
	"fmt"
	"testing"
)

// Jumlah nasabah AO bertambah 1 saat approval bank disetujui (memori).
// Pengajuan yang hanya dibuat, atau yang ditolak bank, tidak menambah jumlah.
func TestApprovalSetujuiMenambahNasabahAO(t *testing.T) {
	s := NewStore()
	area := kodeAreaUji(t, s)
	kCabang := buatCabangUji(t, s, "CABANG NASABAH", area)
	ao, err := s.Create("account-officer", map[string]string{"nama": "AO Nasabah", "cabang": kCabang})
	if err != nil {
		t.Fatal(err)
	}
	kodeAO := fmt.Sprint(ao["kode"])
	jumlah := func() int {
		rows, _ := s.List("account-officer")
		for _, r := range rows {
			if fmt.Sprint(r["kode"]) == kodeAO {
				return nasabahInt(r["jumlah_nasabah"])
			}
		}
		t.Fatalf("AO %s tidak ditemukan", kodeAO)
		return -1
	}
	buatPengajuan := func() string {
		p, err := s.Create("pengajuan", map[string]string{"nopen": "1", "nama_pensiunan": "A", "ao": kodeAO})
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(p["kode"])
	}
	komiteSetujui := func(kode string) {
		i := s.find("pengajuan", kode)
		s.data["pengajuan"][i]["komite_status"] = komiteDisetujui
	}

	// Pengajuan yang hanya dibuat tidak menambah jumlah.
	kodeSetuju := buatPengajuan()
	if jumlah() != 0 {
		t.Fatalf("pengajuan yang hanya dibuat menambah jumlah nasabah: %d", jumlah())
	}

	// Komite dan bank menyetujui: jumlah +1.
	komiteSetujui(kodeSetuju)
	if err := s.SetujuiApproval(kodeSetuju, "", "tes"); err != nil {
		t.Fatalf("setujui bank: %v", err)
	}
	if jumlah() != 1 {
		t.Fatalf("setelah approval disetujui: %d, seharusnya 1", jumlah())
	}

	// Disetujui lagi: ditolak dan jumlah tidak bertambah.
	if err := s.SetujuiApproval(kodeSetuju, "", "tes"); err == nil {
		t.Error("approval yang sudah disetujui seharusnya ditolak")
	}
	if jumlah() != 1 {
		t.Errorf("disetujui ulang menambah jumlah: %d, seharusnya tetap 1", jumlah())
	}

	// Pengajuan kedua ditolak bank: jumlah tidak bertambah.
	kodeTolak := buatPengajuan()
	komiteSetujui(kodeTolak)
	if err := s.TolakApproval(kodeTolak, "tidak layak", "tes"); err != nil {
		t.Fatalf("tolak bank: %v", err)
	}
	if jumlah() != 1 {
		t.Errorf("setelah ditolak bank: %d, seharusnya tetap 1", jumlah())
	}

	// Mengubah AO biasa tidak menimpa jumlah nasabah.
	if _, err := s.Update("account-officer", kodeAO, map[string]string{"nama": "AO Nasabah Baru", "cabang": kCabang}); err != nil {
		t.Fatalf("ubah AO: %v", err)
	}
	if jumlah() != 1 {
		t.Errorf("ubah AO menimpa jumlah nasabah: %d, seharusnya tetap 1", jumlah())
	}
}
