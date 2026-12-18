package auth

import "testing"

// Hak akses gaji hanya untuk Admin dan Admin SDM, walaupun diberikan lewat perubahan hak akses role.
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
	if !CanView(admin, "sdm/gaji") {
		t.Fatal("Admin SDM harus bisa melihat gaji")
	}
}
