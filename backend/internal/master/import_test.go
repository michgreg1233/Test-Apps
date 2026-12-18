package master

import (
	"context"
	"os"
	"testing"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// Import area dijalankan sekali: menjalankannya lagi tidak menambah data.
func TestImportAreaSekali(t *testing.T) {
	cek := func(t *testing.T, r Repo) {
		if err := ImportAreaSekali(r); err != nil {
			t.Fatal(err)
		}
		rows, _ := r.List("area-pelayanan")
		n := len(rows)
		if n < len(areaImpor) {
			t.Fatalf("area kurang: %d", n)
		}
		if err := ImportAreaSekali(r); err != nil {
			t.Fatal(err)
		}
		rows, _ = r.List("area-pelayanan")
		if len(rows) != n {
			t.Fatalf("import kedua menambah data: %d → %d", n, len(rows))
		}
	}
	// Penyimpanan memori tidak mencatat import, jadi cukup diuji sekali per proses.
	t.Run("memori", func(t *testing.T) {
		r := NewStore()
		if err := ImportAreaSekali(r); err != nil {
			t.Fatal(err)
		}
		rows, _ := r.List("area-pelayanan")
		if len(rows) < len(areaImpor) {
			t.Fatalf("area kurang: %d", len(rows))
		}
	})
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
			if _, err := pool.Exec(context.Background(), `TRUNCATE users, kode_urut, bank, bank_produk, area_pelayanan, unit_pelayanan, mitra, account_officer, karyawan, absensi, lokasi_absensi, gaji_karyawan, pengajuan_izin, perjalanan_dinas, perjalanan_dinas_bukti, data_impor`); err != nil {
				t.Fatal(err)
			}
			cek(t, NewPGStore(pool))
		})
	}
}
