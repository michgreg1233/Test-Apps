package auth

import "testing"

// Hak akses gaji hanya untuk Asisten Direktur, Manajer SDM, dan Manager Keuangan (Mich, 2026-12-19),
// walaupun diberikan lewat perubahan hak akses role. Admin SDM tidak termasuk.
func TestGajiHanyaAdminSDM(t *testing.T) {
	if err := UbahAkses("SDM", []string{"profile/profil-saya", "sdm/gaji", "sdm/periode-gaji", "sdm/*"}); err != nil {
		t.Fatal(err)
	}
	budi := User{Username: "budi", Role: "SDM", SubRole: SubRoleKaryawan}
	if CanView(budi, "sdm/gaji") || CanView(budi, "sdm/periode-gaji") {
		t.Fatal("staf SDM tidak boleh melihat gaji walau hak akses role diubah")
	}
	if !CanView(budi, "sdm/slip-saya") {
		t.Fatal("staf SDM harus tetap melihat Slip Gaji Saya")
	}
	admin := User{Username: "asd", Role: "ADMIN_SDM"}
	if CanView(admin, "sdm/gaji") || CanView(admin, "sdm/periode-gaji") {
		t.Fatal("Admin SDM tidak boleh melihat gaji")
	}
	if !CanView(admin, "sdm/sarana-prasarana") {
		t.Fatal("Admin SDM harus tetap bisa membuka Sarana Prasarana")
	}
	kepala := User{Username: "mke", Role: "MANAGER_KEUANGAN"}
	if !CanView(kepala, "sdm/gaji") || !CanView(kepala, "sdm/periode-gaji") {
		t.Fatal("Manager Keuangan harus bisa melihat gaji dan periode gaji")
	}
}
