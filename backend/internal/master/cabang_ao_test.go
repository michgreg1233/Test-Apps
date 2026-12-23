package master

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// kodeAreaUji: kode area dari daftar area awal (diimpor dulu bila belum ada).
func kodeAreaUji(t *testing.T, store Repo) string {
	t.Helper()
	if err := ImportAreaSekali(store); err != nil {
		t.Fatal(err)
	}
	areas, _ := store.List("area-pelayanan")
	if len(areas) == 0 {
		t.Fatal("daftar area kosong")
	}
	return fmt.Sprint(areas[0]["kode"])
}

// buatCabangUji: cabang aktif dengan area, untuk dipilih di AO.
func buatCabangUji(t *testing.T, store Repo, nama, area string) string {
	t.Helper()
	u, err := store.Create("unit-pelayanan", map[string]string{"nama": nama, "area": area, "status": "ACTIVE"})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprint(u["kode"])
}

// AO bisa terhubung ke beberapa cabang: disimpan, dibaca, dan bisa diubah.
func TestAODuaCabang(t *testing.T) {
	forEachStore(t, func(t *testing.T, _ auth.Users, store Repo) {
		area := kodeAreaUji(t, store)
		k1 := buatCabangUji(t, store, "CABANG SATU", area)
		k2 := buatCabangUji(t, store, "CABANG DUA", area)

		ao, err := store.Create("account-officer", map[string]string{"nama": "AO Dua Cabang", "cabang": k1 + "," + k2})
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(ao["unit"]); got != k1 {
			t.Errorf("kolom unit harus cabang pertama %s, dapat %s", k1, got)
		}
		rows, _ := store.List("account-officer")
		if len(rows) != 1 || !reflect.DeepEqual(rows[0]["cabang"], []string{k1, k2}) {
			t.Fatalf("cabang AO setelah simpan: %v, seharusnya [%s %s]", rows, k1, k2)
		}

		if _, err := store.Update("account-officer", fmt.Sprint(ao["kode"]), map[string]string{"nama": "AO Dua Cabang", "cabang": k2}); err != nil {
			t.Fatalf("ubah cabang AO: %v", err)
		}
		rows, _ = store.List("account-officer")
		if len(rows) != 1 || !reflect.DeepEqual(rows[0]["cabang"], []string{k2}) {
			t.Errorf("cabang AO setelah ubah: %v, seharusnya [%s]", rows[0]["cabang"], k2)
		}
	})
}

// Cabang yang tidak ada ditolak saat AO disimpan.
func TestAOCabangTidakAdaDitolak(t *testing.T) {
	forEachStore(t, func(t *testing.T, _ auth.Users, store Repo) {
		if _, err := store.Create("account-officer", map[string]string{"nama": "AO Salah", "cabang": "UP-9999"}); err == nil {
			t.Error("cabang yang tidak ada seharusnya ditolak")
		}
	})
}

// Cabang nonaktif yang sudah terhubung ke AO dipertahankan saat AO disimpan ulang.
// Cabang nonaktif tidak bisa dipilih baru, dan AO yang hanya punya cabang nonaktif tetap sah.
func TestAOCabangNonaktifDipertahankan(t *testing.T) {
	forEachStore(t, func(t *testing.T, _ auth.Users, store Repo) {
		area := kodeAreaUji(t, store)
		kA := buatCabangUji(t, store, "CABANG A", area)
		kB := buatCabangUji(t, store, "CABANG B", area)
		kC := buatCabangUji(t, store, "CABANG C", area)

		ao, err := store.Create("account-officer", map[string]string{"nama": "AO Nonaktif", "cabang": kA + "," + kB})
		if err != nil {
			t.Fatal(err)
		}
		kodeAO := fmt.Sprint(ao["kode"])

		// Cabang B dinonaktifkan. Cabang C dinonaktifkan sebelum pernah dipilih.
		nonaktifkan := func(kode, nama string) {
			if _, err := store.Update("unit-pelayanan", kode, map[string]string{"nama": nama, "area": area, "status": "INACTIVE"}); err != nil {
				t.Fatalf("nonaktifkan %s: %v", nama, err)
			}
		}
		nonaktifkan(kB, "CABANG B")
		nonaktifkan(kC, "CABANG C")

		cabangAO := func() []string {
			rows, _ := store.List("account-officer")
			for _, r := range rows {
				if fmt.Sprint(r["kode"]) == kodeAO {
					c, _ := r["cabang"].([]string)
					return c
				}
			}
			return nil
		}

		// Form hanya memilih A: B (nonaktif, sudah terhubung) tetap ada.
		if _, err := store.Update("account-officer", kodeAO, map[string]string{"nama": "AO Nonaktif", "cabang": kA}); err != nil {
			t.Fatalf("simpan dengan cabang aktif saja: %v", err)
		}
		if got := cabangAO(); !reflect.DeepEqual(got, []string{kA, kB}) {
			t.Errorf("setelah simpan dengan A: %v, seharusnya [A B] (B nonaktif dipertahankan)", got)
		}

		// Form kosong: AO hanya punya cabang nonaktif, dan tetap sah.
		if _, err := store.Update("account-officer", kodeAO, map[string]string{"nama": "AO Nonaktif", "cabang": ""}); err != nil {
			t.Fatalf("AO yang hanya punya cabang nonaktif harus tetap sah: %v", err)
		}
		if got := cabangAO(); !reflect.DeepEqual(got, []string{kB}) {
			t.Errorf("setelah form kosong: %v, seharusnya [B]", got)
		}

		// Cabang nonaktif yang belum terhubung tidak boleh dipilih.
		if _, err := store.Update("account-officer", kodeAO, map[string]string{"nama": "AO Nonaktif", "cabang": kC}); err == nil {
			t.Error("cabang nonaktif yang belum terhubung seharusnya ditolak")
		}
		// AO baru yang hanya memilih cabang nonaktif juga ditolak.
		if _, err := store.Create("account-officer", map[string]string{"nama": "AO Baru Nonaktif", "cabang": kB}); err == nil {
			t.Error("AO baru dengan cabang nonaktif seharusnya ditolak")
		}
		// AO baru tanpa cabang ditolak.
		if _, err := store.Create("account-officer", map[string]string{"nama": "AO Kosong", "cabang": ""}); err == nil {
			t.Error("AO tanpa cabang seharusnya ditolak")
		}

		// Pilihan form hanya memuat cabang aktif: B tidak ikut.
		units, _ := store.List("unit-pelayanan")
		for _, u := range pilihCabang(units) {
			if u["kode"] == kB {
				t.Error("cabang nonaktif muncul di pilihan form")
			}
		}
	})
}

// Daftar AO (dan FormOpsi, yang memakai pilihAO) memuat semua cabang AO, termasuk cabang kedua.
func TestPilihAOMemuatSemuaCabang(t *testing.T) {
	rows := []Row{
		{"kode": "AO-001", "nama": "Dua Cabang", "status": "Aktif", "cabang": []string{"UP-0001", "UP-0002"}},
		{"kode": "AO-002", "nama": "Nonaktif", "status": "Nonaktif", "cabang": []string{"UP-0001"}},
	}
	out := pilihAO(rows)
	if len(out) != 1 {
		t.Fatalf("pilihAO: %d AO, seharusnya 1 (AO nonaktif disaring)", len(out))
	}
	if !reflect.DeepEqual(out[0]["cabang"], []string{"UP-0001", "UP-0002"}) {
		t.Errorf("cabang AO = %v, seharusnya kedua cabang", out[0]["cabang"])
	}
}

// Lewat HTTP: daftar AO memuat kedua cabang beserta namanya.
func TestDaftarAODuaCabangHTTP(t *testing.T) {
	mux, c := setupBerkas(t)
	kodeRe := regexp.MustCompile(`"kode":"([A-Z0-9-]+)"`)
	rec := do(mux, c["admin"], "POST", "/api/master/area-pelayanan", `{"nama":"AREA HTTP"}`)
	m := kodeRe.FindStringSubmatch(rec.Body.String())
	if rec.Code != 201 || m == nil {
		t.Fatalf("buat area: %d %s", rec.Code, rec.Body)
	}
	area := m[1]
	buatUnit := func(nama string) string {
		rec := do(mux, c["admin"], "POST", "/api/master/unit-pelayanan", `{"nama":"`+nama+`","area":"`+area+`","status":"ACTIVE"}`)
		m := kodeRe.FindStringSubmatch(rec.Body.String())
		if rec.Code != 201 || m == nil {
			t.Fatalf("buat unit %s: %d %s", nama, rec.Code, rec.Body)
		}
		return m[1]
	}
	k1, k2 := buatUnit("CABANG HTTP SATU"), buatUnit("CABANG HTTP DUA")

	ao := do(mux, c["admin"], "POST", "/api/master/account-officer", `{"nama":"AO HTTP","cabang":"`+k1+`,`+k2+`"}`)
	if ao.Code != 201 {
		t.Fatalf("buat AO dua cabang: %d %s", ao.Code, ao.Body)
	}
	daftar := do(mux, c["admin"], "GET", "/api/master/account-officer", "").Body.String()
	if !strings.Contains(daftar, `"cabang":["`+k1+`","`+k2+`"]`) {
		t.Errorf("daftar AO harus memuat kedua cabang: %s", daftar)
	}
	if !strings.Contains(daftar, `"cabang_nama":["CABANG HTTP SATU","CABANG HTTP DUA"]`) {
		t.Errorf("daftar AO harus memuat nama kedua cabang: %s", daftar)
	}
	// Area AO diambil dari cabang pertama, supaya form AO bisa menampilkan area saat diubah.
	if !strings.Contains(daftar, `"area":"`+area+`"`) {
		t.Errorf("daftar AO harus memuat area dari cabang pertama (%s): %s", area, daftar)
	}
	// Daftar Cabang menampilkan nama area di kolom Area Pelayanan.
	daftarCabang := do(mux, c["admin"], "GET", "/api/master/unit-pelayanan", "").Body.String()
	if !strings.Contains(daftarCabang, `"area_nama":"AREA HTTP"`) {
		t.Errorf("daftar cabang harus memuat area_nama: %s", daftarCabang)
	}
}
