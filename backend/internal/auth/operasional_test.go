package auth

import "testing"

// Menu Operasional hanya berisi Daftar Verifikasi (permintaan Mich, 2026-12-19).
// Admin tertinggi (ASDIR) tetap punya akses ke seluruh menu, termasuk Daftar Verifikasi.
func TestDaftarVerifikasiDibukaAdminTertinggi(t *testing.T) {
	admin := User{Username: "asdir", Role: RoleAdmin}
	if !CanView(admin, "operasional/daftar-verifikasi") {
		t.Fatal("ASDIR harus bisa membuka Operasional › Daftar Verifikasi")
	}
}
