package master

import (
	"errors"
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

func TestBuatAkunKaryawan(t *testing.T) { forEachStore(t, testBuatAkunKaryawan) }

func testBuatAkunKaryawan(t *testing.T, users auth.Users, store Repo) {
	pusat, err := store.Create("karyawan", map[string]string{"nama": "Budi Pusat", "penempatan": "Pusat", "jabatan": "Staf"})
	if err != nil {
		t.Fatalf("buat karyawan pusat: %v", err)
	}
	kodePusat := pusat["kode"].(string)
	cabang, err := store.Create("karyawan", map[string]string{"nama": "Cici Cabang", "penempatan": "Cabang", "unit": "UP-0101"})
	if err != nil {
		t.Fatalf("buat karyawan cabang: %v", err)
	}

	// Aturan sama dengan jalur manual: kata sandi, role, penempatan, dan admin.
	if _, err := BuatAkunKaryawan(store, users, kodePusat, "budi.p", "pendek", "SDM", false); err == nil {
		t.Error("kata sandi pendek diterima")
	}
	if _, err := BuatAkunKaryawan(store, users, kodePusat, "budi.p", "kataSandi1", "ASDIR", false); err == nil {
		t.Error("role Administrator diterima tanpa hak Administrator")
	}
	if _, err := BuatAkunKaryawan(store, users, fmtKode(cabang), "cici.c", "kataSandi1", "SDM", false); err == nil {
		t.Error("karyawan cabang diberi akun")
	}
	if _, err := users.Get("budi.p"); err == nil {
		t.Fatal("akun terbuat walau ada syarat yang gagal")
	}

	row, err := BuatAkunKaryawan(store, users, kodePusat, "Budi.P", "kataSandi1", "SDM", false)
	if err != nil {
		t.Fatalf("buat akun: %v", err)
	}
	if row["akun_role"] != "SDM" {
		t.Errorf("akun_role = %v", row["akun_role"])
	}
	u, err := users.Get("budi.p")
	if err != nil {
		t.Fatalf("akun tidak ditemukan: %v", err)
	}
	if u.SubRole != auth.SubRoleKaryawan {
		t.Errorf("sub-role = %q, seharusnya %q", u.SubRole, auth.SubRoleKaryawan)
	}

	// Karyawan yang sudah punya akun tidak boleh dapat akun kedua.
	if _, err := BuatAkunKaryawan(store, users, kodePusat, "budi.2", "kataSandi1", "SDM", false); !errors.As(err, new(ConflictError)) {
		t.Errorf("akun kedua: err = %v", err)
	}
	// Username yang sudah dipakai ditolak dengan kesalahan yang dikenali HTTP 409.
	if _, err := BuatAkunKaryawan(store, users, fmtKode(cabang), "budi.p", "kataSandi1", "SDM", false); err == nil {
		t.Error("username ganda diterima")
	}
}

func fmtKode(row Row) string { return row["kode"].(string) }

func TestPasswordAcak(t *testing.T) {
	a, err := PasswordAcak(12)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := PasswordAcak(12)
	if len(a) != 12 || a == b {
		t.Errorf("kata sandi acak tidak memenuhi: %q %q", a, b)
	}
}
