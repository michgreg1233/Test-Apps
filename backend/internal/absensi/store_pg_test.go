package absensi

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// Tes PostgreSQL hanya jalan bila TEST_DATABASE_URL diisi (isi tabel akan DIHAPUS).
func TestPGStore(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL kosong")
	}
	pool, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.Migrate(pool); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE absensi, lokasi_absensi, gaji_karyawan, pengajuan_izin, perjalanan_dinas, perjalanan_dinas_bukti, karyawan, users`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO karyawan (kode, nama) VALUES ('KRY-001', 'Rina')`); err != nil {
		t.Fatal(err)
	}
	s := NewPGStore(pool)

	now := time.Date(2026, 12, 14, 8, 45, 0, 0, WIB) // Senin, terlambat
	rec := Record{Karyawan: "KRY-001", Tanggal: Tanggal(now), JamMasuk: &now, LatMasuk: -6.2, LngMasuk: 106.8, JarakMasuk: 12, Terlambat: Terlambat(now), LokasiMasuk: "Kantor Pusat", FotoMasuk: fotoTes}
	if err := s.Masuk(rec); err != nil {
		t.Fatal(err)
	}
	if err := s.Masuk(rec); err != ErrSudahAbsen {
		t.Errorf("masuk kedua = %v", err)
	}
	got, err := s.Get("KRY-001", rec.Tanggal)
	if err != nil || got == nil || !got.Terlambat || got.JarakMasuk != 12 {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	if err := s.Pulang("KRY-001", rec.Tanggal, time.Date(2026, 12, 14, 16, 30, 0, 0, WIB), Lokasi{Lat: -6.2, Lng: 106.8}, "Kantor Pusat", 5, fotoTes); err != nil {
		t.Fatal(err)
	}
	if err := s.Pulang("KRY-001", rec.Tanggal, now, Lokasi{}, "", 0, fotoTes); err != ErrSudahPulang {
		t.Errorf("pulang kedua = %v", err)
	}
	got, _ = s.Get("KRY-001", rec.Tanggal)
	if got.JamPulang == nil || !got.PulangCepat {
		t.Errorf("setelah pulang = %+v", got)
	}
	list, err := s.Rekap("2026-12-01", "2026-12-31")
	if err != nil || len(list) != 1 {
		t.Fatalf("Rekap = %v, %v", list, err)
	}
	if got.LokasiMasuk != "Kantor Pusat" || got.LokasiPulang != "Kantor Pusat" {
		t.Errorf("lokasi = %q / %q", got.LokasiMasuk, got.LokasiPulang)
	}
	if f, _ := s.Foto("KRY-001", rec.Tanggal, "masuk"); f != fotoTes {
		t.Errorf("foto masuk = %q", f)
	}
	l, err := s.LokasiTambah("Kantor Pusat", Lokasi{Lat: -6.9347, Lng: 107.6615})
	if err != nil || l.Kode == "" {
		t.Fatalf("LokasiTambah = %+v, %v", l, err)
	}
	daftar, err := s.LokasiList()
	if err != nil || len(daftar) != 1 || daftar[0].Nama != "Kantor Pusat" {
		t.Fatalf("LokasiList = %+v, %v", daftar, err)
	}
	if err := s.LokasiHapus(l.Kode); err != nil {
		t.Fatal(err)
	}
	if err := s.LokasiHapus(l.Kode); err != ErrLokasiTidakAda {
		t.Errorf("hapus kedua = %v", err)
	}
}
