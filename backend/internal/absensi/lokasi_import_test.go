package absensi

import (
	"context"
	"os"
	"testing"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// Lokasi impor ditambahkan sekali, tidak dobel saat dijalankan lagi, dan lokasi lain tetap ada.
func testImportLokasi(t *testing.T, s Store) {
	if _, err := s.LokasiTambah("Kantor Cabang Lain", Lokasi{Lat: -6.9, Lng: 107.6}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := ImportLokasiKantor(s); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := s.LokasiList()
	n := 0
	for _, k := range list {
		if k.Nama == "Kantor Pusat Baru" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("Kantor Pusat Baru harus 1 kali, dapat %d", n)
	}
	if len(list) != len(lokasiImpor)+1 {
		t.Fatalf("setiap lokasi impor harus tepat sekali, plus satu lokasi lain: total %d", len(list))
	}
}

func TestImportLokasi(t *testing.T) {
	t.Run("memori", func(t *testing.T) { testImportLokasi(t, NewMemStore()) })
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		t.Run("postgres", func(t *testing.T) {
			pool, err := db.Open(url)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			if err := db.Migrate(pool); err != nil {
				t.Fatal(err)
			}
			if _, err := pool.Exec(context.Background(), `TRUNCATE lokasi_absensi`); err != nil {
				t.Fatal(err)
			}
			testImportLokasi(t, NewPGStore(pool))
		})
	}
}
