package master

import (
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// barisUji membuat baris impor dari daftar isi. Nomor mulai dari 2 (data pertama setelah header CSV).
func barisUji(isi ...map[string]string) []BarisKaryawanCSV {
	out := make([]BarisKaryawanCSV, 0, len(isi))
	for i, m := range isi {
		out = append(out, BarisKaryawanCSV{Nomor: i + 2, Isi: m})
	}
	return out
}

func karyawanUji(nama, nip, jabatan, divisi, penempatan string) map[string]string {
	return map[string]string{
		"nama": nama, "nip": nip, "jabatan": jabatan, "divisi": divisi, "penempatan": penempatan,
		"status_kerja": "Tetap", "unit": "", "tanggal_masuk": "2025-12-01",
		"telepon": "0821", "no_rekening": "3607", "status": "Aktif",
	}
}

func dataUjiAwal() []BarisKaryawanCSV {
	return barisUji(
		karyawanUji("Ilyas Firdaus", "59942037", "Manager Keuangan", "Keuangan", "Pusat"),
		karyawanUji("Aprilia Nasya", "86550486", "Staff Dafnom", "Operasional", "Pusat"),
		karyawanUji("Jabatan Baru", "11111111", "Jabatan Tanpa Role", "Bisnis", "Pusat"),
	)
}

func TestImporKaryawanAwal(t *testing.T) { forEachStore(t, testImporKaryawanAwal) }

func testImporKaryawanAwal(t *testing.T, users auth.Users, store Repo) {
	// Baris tidak valid: tidak ada yang disimpan.
	rusak := barisUji(karyawanUji("Rusak", "1", "Staff Dafnom", "Operasional", "Luar Negeri"))
	if n, err := importKaryawanAwalDari(store, users, rusak, "12345678", nil); err == nil || n != 0 {
		t.Fatalf("baris tidak valid: n=%d err=%v", n, err)
	}
	if rows, _ := store.List("karyawan"); len(rows) != 0 {
		t.Fatalf("baris tidak valid ikut tersimpan: %d", len(rows))
	}

	khusus := map[string]string{"KRY-002": "ASDIR"}
	n, err := importKaryawanAwalDari(store, users, dataUjiAwal(), "12345678", khusus)
	if err != nil || n != 3 {
		t.Fatalf("impor: n=%d err=%v", n, err)
	}
	u, err := users.Get("kry-001")
	if err != nil {
		t.Fatalf("akun Ilyas tidak dibuat: %v", err)
	}
	if u.Role != "MANAGER_KEUANGAN" || u.SubRole != auth.SubRoleKaryawan {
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
	if n, err := importKaryawanAwalDari(store, users, dataUjiAwal(), "12345678", khusus); err != nil || n != 0 {
		t.Fatalf("impor kedua: n=%d err=%v", n, err)
	}
	if rows, _ := store.List("karyawan"); len(rows) != 3 {
		t.Errorf("karyawan ganda: %d", len(rows))
	}
}

func TestImporKaryawanAwalTanpaPassword(t *testing.T) {
	forEachStore(t, func(t *testing.T, users auth.Users, store Repo) {
		if n, err := importKaryawanAwalDari(store, users, dataUjiAwal(), "", nil); err != nil || n != 3 {
			t.Fatalf("impor tanpa kata sandi: n=%d err=%v", n, err)
		}
		if _, err := users.Get("kry-001"); err == nil {
			t.Error("akun dibuat padahal kata sandi kosong")
		}
	})
}

// Data karyawan yang ada di kode (karyawan_data.go) harus lolos validasi impor semuanya.
func TestDataKaryawanAwalValid(t *testing.T) {
	baris := BarisDataKaryawanAwal()
	if len(baris) == 0 {
		t.Fatal("DataKaryawanAwal kosong")
	}
	for _, b := range baris {
		if err := CekBarisKaryawan(b.Isi); err != nil {
			t.Errorf("baris %d (%s) tidak valid: %v", b.Nomor, b.Isi["nama"], err)
		}
	}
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
