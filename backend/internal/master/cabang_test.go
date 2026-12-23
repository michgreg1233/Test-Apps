package master

import (
	"fmt"
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Daftar cabang awal: 62 cabang, 58 aktif (ada area) dan 4 nonaktif (tanpa area).
// Area di daftar berupa nama, jadi harus dipetakan ke kode area saat disimpan.
func TestImportCabangAwal(t *testing.T) {
	forEachStore(t, func(t *testing.T, _ auth.Users, store Repo) {
		if err := ImportAreaSekali(store); err != nil {
			t.Fatal(err)
		}
		if err := ImportUnitSekali(store); err != nil {
			t.Fatal(err)
		}
		units, _ := store.List("unit-pelayanan")
		areas, _ := store.List("area-pelayanan")
		namaArea := map[string]string{}
		for _, a := range areas {
			namaArea[fmt.Sprint(a["kode"])] = fmt.Sprint(a["nama"])
		}

		var aktif, nonaktif int
		for _, u := range units {
			switch u["status"] {
			case "ACTIVE":
				aktif++
				if a, _ := u["area"].(string); a == "" {
					t.Errorf("cabang aktif %v tanpa area", u["nama"])
				}
			case "INACTIVE":
				nonaktif++
				if a, _ := u["area"].(string); a != "" {
					t.Errorf("cabang nonaktif %v seharusnya tanpa area", u["nama"])
				}
			}
			a, _ := u["area"].(string)
			switch u["nama"] {
			case "KEDIRI", "SURABAYA":
				if namaArea[a] != "JAWA TIMUR" {
					t.Errorf("%v harus di JAWA TIMUR, dapat %q", u["nama"], namaArea[a])
				}
			case "KUPANG":
				if namaArea[a] != "NTT" {
					t.Errorf("KUPANG harus di NTT, dapat %q", namaArea[a])
				}
			}
		}
		if len(units) != 62 || aktif != 58 || nonaktif != 4 {
			t.Errorf("cabang: total %d, aktif %d, nonaktif %d; seharusnya 62, 58, 4", len(units), aktif, nonaktif)
		}
	})
}

// Cabang aktif wajib punya area; cabang nonaktif boleh tanpa area.
func TestCabangAktifWajibArea(t *testing.T) {
	if _, _, err := validate("unit-pelayanan", map[string]string{"nama": "X", "status": "ACTIVE"}); err == nil {
		t.Error("cabang aktif tanpa area seharusnya ditolak")
	}
	if _, _, err := validate("unit-pelayanan", map[string]string{"nama": "X", "status": "INACTIVE"}); err != nil {
		t.Errorf("cabang nonaktif tanpa area seharusnya diterima: %v", err)
	}
}

// Form pengajuan hanya menampilkan cabang yang aktif.
func TestPilihCabangHanyaAktif(t *testing.T) {
	rows := []Row{
		{"kode": "UP-0001", "nama": "AKTIF", "area": "AR-01", "status": "ACTIVE"},
		{"kode": "UP-0002", "nama": "NONAKTIF", "area": "", "status": "INACTIVE"},
	}
	out := pilihCabang(rows)
	if len(out) != 1 || out[0]["kode"] != "UP-0001" || out[0]["area"] != "AR-01" {
		t.Errorf("pilihCabang = %v, seharusnya hanya cabang aktif dengan area", out)
	}
}

// Ubah cabang: nama, area, dan status bisa diganti; area harus ada di daftar area.
func TestUbahCabang(t *testing.T) {
	forEachStore(t, func(t *testing.T, _ auth.Users, store Repo) {
		if err := ImportAreaSekali(store); err != nil {
			t.Fatal(err)
		}
		areas, _ := store.List("area-pelayanan")
		kodeNTT, kodeBALI := "", ""
		for _, a := range areas {
			switch a["nama"] {
			case "NTT":
				kodeNTT = fmt.Sprint(a["kode"])
			case "BALI":
				kodeBALI = fmt.Sprint(a["kode"])
			}
		}
		u, err := store.Create("unit-pelayanan", map[string]string{"nama": "CABANG UJI", "area": kodeBALI, "status": "ACTIVE"})
		if err != nil {
			t.Fatal(err)
		}
		kode := fmt.Sprint(u["kode"])

		if _, err := store.Update("unit-pelayanan", kode, map[string]string{"nama": "CABANG UJI BARU", "area": kodeNTT, "status": "ACTIVE"}); err != nil {
			t.Fatalf("ubah nama dan area: %v", err)
		}
		if _, err := store.Update("unit-pelayanan", kode, map[string]string{"nama": "CABANG UJI BARU", "area": "AR-999", "status": "ACTIVE"}); err == nil {
			t.Error("area yang tidak ada seharusnya ditolak")
		}
		if _, err := store.Update("unit-pelayanan", kode, map[string]string{"nama": "CABANG UJI BARU", "area": "", "status": "INACTIVE"}); err != nil {
			t.Errorf("nonaktifkan tanpa area: %v", err)
		}
	})
}
