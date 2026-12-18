package lembur

import "testing"

func TestGroupBatch(t *testing.T) {
	rows := []Pengajuan{
		{Kode: "LBR-000003", Karyawan: "K-2", Nama: "Budi", Jabatan: "Staf", Tanggal: "2026-12-14", Jam: 2, Batch: "BTH-1", Konteks: "Audit akhir tahun"},
		{Kode: "LBR-000002", Karyawan: "K-1", Nama: "Aqila", Jabatan: "Admin", Tanggal: "2026-12-14", Jam: 2, Batch: "BTH-1", Konteks: "Audit akhir tahun"},
		{Kode: "LBR-000001", Karyawan: "K-3", Nama: "Nina", Tanggal: "2026-12-13", Jam: 8, HariLibur: true, Batch: ""},
	}
	got := groupBatch(rows)
	if len(got) != 1 {
		t.Fatalf("jumlah batch = %d, want 1 (pengajuan mandiri dilewati)", len(got))
	}
	b := got[0]
	if b.Jumlah != 2 || len(b.Karyawan) != 2 {
		t.Fatalf("jumlah karyawan = %d, want 2", b.Jumlah)
	}
	if b.Konteks != "Audit akhir tahun" || b.Tanggal != "2026-12-14" || b.Jam != 2 {
		t.Fatalf("data batch salah: %+v", b)
	}
	if b.Karyawan[0].Nama != "Aqila" || b.Karyawan[1].Nama != "Budi" {
		t.Fatalf("karyawan tidak terurut nama: %+v", b.Karyawan)
	}
}
