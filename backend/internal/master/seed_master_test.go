package master

import (
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Data awal kosong: seed tidak boleh menulis apa pun.
func TestSeedKosongTidakMenulis(t *testing.T) {
	forEachStore(t, func(t *testing.T, users auth.Users, store Repo) {
		if n, err := SeedAccountOfficerAwal(store); err != nil || n != 0 {
			t.Fatalf("AO kosong: n=%d err=%v", n, err)
		}
		if rows, _ := store.List("account-officer"); len(rows) != 0 {
			t.Fatalf("AO kosong: %d baris tertulis", len(rows))
		}
		if n, err := SeedUserAwal(users, nil); err != nil || n != 0 {
			t.Fatalf("user kosong: n=%d err=%v", n, err)
		}
		if daftar, _ := users.List(); len(daftar) != 0 {
			t.Fatalf("user kosong: %d akun tertulis", len(daftar))
		}
	})
}

// Tabel AO sudah berisi: seed tidak menambah apa pun, walau ada data di kode.
func TestSeedAccountOfficerTabelSudahBerisi(t *testing.T) {
	forEachStore(t, func(t *testing.T, users auth.Users, store Repo) {
		unit, err := store.Create("unit-pelayanan", map[string]string{"nama": "UNIT UJI", "area": kodeAreaUji(t, store), "status": "ACTIVE"})
		if err != nil {
			t.Fatal(err)
		}
		kodeUnit := unit["kode"].(string)
		if _, err := store.Create("account-officer", map[string]string{"nama": "AO Lama", "cabang": kodeUnit}); err != nil {
			t.Fatal(err)
		}

		defer func(awal []map[string]string) { DataAccountOfficerAwal = awal }(DataAccountOfficerAwal)
		DataAccountOfficerAwal = []map[string]string{{"nama": "AO Baru", "cabang": kodeUnit}}

		if n, err := SeedAccountOfficerAwal(store); err != nil || n != 0 {
			t.Fatalf("tabel berisi: n=%d err=%v", n, err)
		}
		if rows, _ := store.List("account-officer"); len(rows) != 1 {
			t.Fatalf("tabel berisi: %d baris, seharusnya tetap 1", len(rows))
		}
	})
}

// Tabel AO kosong dan data ada: seed membuat AO dengan kode otomatis.
func TestSeedAccountOfficerTabelKosongMembuat(t *testing.T) {
	forEachStore(t, func(t *testing.T, users auth.Users, store Repo) {
		unit, err := store.Create("unit-pelayanan", map[string]string{"nama": "UNIT UJI", "area": kodeAreaUji(t, store), "status": "ACTIVE"})
		if err != nil {
			t.Fatal(err)
		}
		defer func(awal []map[string]string) { DataAccountOfficerAwal = awal }(DataAccountOfficerAwal)
		DataAccountOfficerAwal = []map[string]string{{"nama": "AO Uji", "cabang": unit["kode"].(string)}}

		if n, err := SeedAccountOfficerAwal(store); err != nil || n != 1 {
			t.Fatalf("tabel kosong: n=%d err=%v", n, err)
		}
	})
}

// Username yang sudah ada tidak ditimpa, dan entri tanpa kata sandi atau role yang salah dilewati.
func TestSeedUserLewatiYangTidakValid(t *testing.T) {
	forEachStore(t, func(t *testing.T, users auth.Users, store Repo) {
		if err := users.Create("sudah", "rahasia1", "Asli", "KEUANGAN"); err != nil {
			t.Fatal(err)
		}
		data := []UserAwal{
			{Username: "tanpa-sandi", Nama: "X", Role: "KEUANGAN", Password: ""},
			{Username: "role-salah", Nama: "Y", Role: "ROLE_TIDAK_ADA", Password: "rahasia1"},
			{Username: "sudah", Nama: "Timpa", Role: "SDM", Password: "rahasia2"},
		}
		if n, err := SeedUserAwal(users, data); err != nil || n != 0 {
			t.Fatalf("data tidak valid: n=%d err=%v", n, err)
		}
		if u, _ := users.Get("sudah"); u.Name != "Asli" || u.Role != "KEUANGAN" {
			t.Errorf("akun yang sudah ada ikut berubah: %+v", u)
		}
		if daftar, _ := users.List(); len(daftar) != 1 {
			t.Errorf("akun tertulis: %d, seharusnya 1", len(daftar))
		}
	})
}
