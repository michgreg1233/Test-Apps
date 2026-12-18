package master

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

const csvAwal = `nama,nip,jabatan,divisi,penempatan,status_kerja,unit,tanggal_masuk,telepon,no_rekening,status
Ilyas Firdaus,59942037,Manager Bisnis,BISNIS,Pusat,Tetap,,01/12/2025,0821,3607,Aktif
Aprilia Nasya,86550486,Admin Bisnis,BISNIS,Pusat,PKWT,,01/12/2025,0822,4838,Aktif
Jabatan Baru,11111111,Jabatan Tanpa Role,BISNIS,Pusat,PKWT,,01/12/2025,0823,4839,Aktif
`

func tulisCSV(t *testing.T, isi string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "karyawan.csv")
	if err := os.WriteFile(p, []byte(isi), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestImporKaryawanAwal(t *testing.T) { forEachStore(t, testImporKaryawanAwal) }

func testImporKaryawanAwal(t *testing.T, users auth.Users, store Repo) {
	// CSV tidak valid: tidak ada yang disimpan.
	rusak := tulisCSV(t, "nama,penempatan\nRusak,Luar Negeri\n")
	if n, err := ImporKaryawanAwal(store, users, rusak, "12345678", nil); err == nil || n != 0 {
		t.Fatalf("CSV tidak valid: n=%d err=%v", n, err)
	}
	if rows, _ := store.List("karyawan"); len(rows) != 0 {
		t.Fatalf("baris tidak valid ikut tersimpan: %d", len(rows))
	}

	p := tulisCSV(t, csvAwal)
	n, err := ImporKaryawanAwal(store, users, p, "12345678", map[string]string{"KRY-002": "ASDIR"})
	if err != nil || n != 3 {
		t.Fatalf("impor: n=%d err=%v", n, err)
	}
	u, err := users.Get("kry-001")
	if err != nil {
		t.Fatalf("akun Ilyas tidak dibuat: %v", err)
	}
	if u.Role != "MANAGER_BISNIS" || u.SubRole != auth.SubRoleKaryawan {
		t.Errorf("akun Ilyas: role=%s subrole=%s", u.Role, u.SubRole)
	}
	if _, err := users.Get("kry-002"); err != nil {
		t.Errorf("akun Aprilia tidak dibuat: %v", err)
	}
	if u, err := users.Get("kry-002"); err != nil || u.Role != "ASDIR" {
		t.Errorf("role khusus KRY-002 tidak diterapkan: %+v %v", u, err)
	}
	if _, err := users.Get("kry-003"); err == nil {
		t.Error("karyawan dengan jabatan tanpa role tetap dibuatkan akun")
	}

	// Kedua kalinya: tabel sudah berisi, jadi tidak ada yang diulang.
	if n, err := ImporKaryawanAwal(store, users, p, "12345678", map[string]string{"KRY-002": "ASDIR"}); err != nil || n != 0 {
		t.Fatalf("impor kedua: n=%d err=%v", n, err)
	}
	if rows, _ := store.List("karyawan"); len(rows) != 3 {
		t.Errorf("karyawan ganda: %d", len(rows))
	}
}

func TestImporKaryawanAwalTanpaPassword(t *testing.T) {
	forEachStore(t, func(t *testing.T, users auth.Users, store Repo) {
		p := tulisCSV(t, csvAwal)
		if n, err := ImporKaryawanAwal(store, users, p, "", nil); err != nil || n != 3 {
			t.Fatalf("impor tanpa kata sandi: n=%d err=%v", n, err)
		}
		if _, err := users.Get("kry-001"); err == nil {
			t.Error("akun dibuat padahal kata sandi kosong")
		}
	})
}

func TestParseRoleKhusus(t *testing.T) {
	m, err := ParseRoleKhusus("KRY-028:asdir, KRY-029:ASDIR,")
	if err != nil || m["KRY-028"] != "ASDIR" || m["KRY-029"] != "ASDIR" || len(m) != 2 {
		t.Fatalf("parse: %v %v", m, err)
	}
	if m, err := ParseRoleKhusus(""); err != nil || len(m) != 0 {
		t.Fatalf("kosong: %v %v", m, err)
	}
	for _, buruk := range []string{"KRY-028", "KRY-028:ROLE_TIDAK_ADA"} {
		if _, err := ParseRoleKhusus(buruk); err == nil {
			t.Errorf("%q diterima", buruk)
		}
	}
}
