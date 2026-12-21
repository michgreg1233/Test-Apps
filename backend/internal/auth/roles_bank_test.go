package auth

import "testing"

// Role bank (keputusan Mich, 2026-12-19): User Bank hanya boleh Daftar SLIK.
// Admin Bank memiliki seluruh hak User Bank, ditambah hak lain yang belum ditentukan.
func TestRoleBankHanyaDaftarSlik(t *testing.T) {
	user := User{Username: "bank1", Role: "USER_BANK"}
	if !CanView(user, "pembiayaan/daftar-slik") {
		t.Fatal("User Bank harus bisa membuka Daftar SLIK")
	}
	if !CanView(user, "profile/profil-saya") {
		t.Fatal("User Bank harus bisa membuka profil sendiri")
	}
	for _, path := range []string{"pembiayaan/daftar", "sdm/gaji", "pelayanan/simulasi-pinjaman", "keuangan/kas-bank"} {
		if CanView(user, path) {
			t.Fatalf("User Bank tidak boleh membuka %s", path)
		}
	}
}

func TestAdminBankMemuatHakUserBank(t *testing.T) {
	userBank, ok := RoleByKode("USER_BANK")
	if !ok {
		t.Fatal("role USER_BANK tidak ditemukan")
	}
	adminBank, ok := RoleByKode("ADMIN_BANK")
	if !ok {
		t.Fatal("role ADMIN_BANK tidak ditemukan")
	}
	dimiliki := map[string]bool{}
	for _, a := range adminBank.Akses {
		dimiliki[a] = true
	}
	for _, a := range userBank.Akses {
		if !dimiliki[a] {
			t.Fatalf("Admin Bank harus memiliki hak User Bank: %s", a)
		}
	}
	if !CanView(User{Username: "admbank", Role: "ADMIN_BANK"}, "pembiayaan/daftar-slik") {
		t.Fatal("Admin Bank harus bisa membuka Daftar SLIK")
	}
}
