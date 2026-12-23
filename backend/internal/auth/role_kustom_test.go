package auth

import (
	"reflect"
	"strings"
	"testing"
)

func TestKodeRoleDariNama(t *testing.T) {
	cases := map[string]string{
		"Staf Audit":      "STAF_AUDIT",
		"Admin  Bisnis-2": "ADMIN_BISNIS_2",
		" Kasir ":         "KASIR",
	}
	for in, want := range cases {
		if got := kodeRoleDariNama(in); got != want {
			t.Errorf("kodeRoleDariNama(%q) = %q, mau %q", in, got, want)
		}
	}
}

func TestAwalanRoleDariNama(t *testing.T) {
	tanpaPakai := func(string) bool { return false }
	if p, ok := awalanRoleDariNama("Staf Audit", tanpaPakai); !ok || p != "STA" {
		t.Fatalf("awalan pertama = %q, %v; mau STA", p, ok)
	}
	sudahSTA := func(p string) bool { return p == "STA" }
	if p, ok := awalanRoleDariNama("Staf Audit", sudahSTA); !ok || p != "STF" {
		t.Fatalf("awalan kedua = %q, %v; mau STF", p, ok)
	}
	if _, ok := awalanRoleDariNama("Ab", tanpaPakai); ok {
		t.Error("nama kurang dari 3 huruf seharusnya gagal")
	}
}

func TestTambahDanHapusRoleKustom(t *testing.T) {
	r, err := TambahRoleKustom("Staf Audit", "KEUANGAN")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = HapusRoleKustom(r.Kode) })
	if r.Kode != "STAF_AUDIT" || r.Prefix != "STA" || !r.Kustom || r.Kelola {
		t.Fatalf("role baru = %+v", r)
	}
	if _, ok := RoleByKode("STAF_AUDIT"); !ok {
		t.Fatal("role baru harus bisa dicari lewat RoleByKode")
	}
	src, _ := RoleByKode("KEUANGAN")
	if !reflect.DeepEqual(r.Akses, src.Akses) {
		t.Errorf("hak akses tidak disalin: %v, mau %v", r.Akses, src.Akses)
	}

	// Nama yang sama: kode sudah dipakai, jadi ditolak dan tidak ada role yang dibuat.
	sebelum := len(Roles())
	if _, err := TambahRoleKustom("Staf Audit", "KEUANGAN"); err == nil || !strings.Contains(err.Error(), "sudah dipakai") {
		t.Fatalf("kode yang sama seharusnya ditolak dengan pesan 'sudah dipakai', dapat err=%v", err)
	}
	if sesudah := len(Roles()); sesudah != sebelum {
		t.Errorf("jumlah role berubah dari %d ke %d, seharusnya tetap", sebelum, sesudah)
	}

	// Role bawaan tidak bisa dihapus lewat jalur ini.
	if err := HapusRoleKustom("KEUANGAN"); err == nil {
		t.Error("role bawaan seharusnya tidak bisa dihapus")
	}
	if err := HapusRoleKustom("STAF_AUDIT"); err != nil {
		t.Fatal(err)
	}
	if _, ok := RoleByKode("STAF_AUDIT"); ok {
		t.Error("role yang sudah dihapus masih ditemukan")
	}
}
