package auth

import "testing"

func TestAksesUserMenggantiRole(t *testing.T) {
	const nama = "tes.aksesuser"
	t.Cleanup(func() { HapusAksesUser(nama) })
	staf := User{Username: nama, Role: "KEUANGAN"}
	if CanView(staf, "keuangan/jurnal-umum") != true {
		t.Fatal("staf keuangan harus bisa membuka jurnal")
	}
	if err := UbahAksesUser(nama, []string{"profile/profil-saya", "sdm/absensi"}); err != nil {
		t.Fatal(err)
	}
	if CanView(staf, "keuangan/jurnal-umum") {
		t.Fatal("hak akses khusus harus menggantikan hak akses role")
	}
	if !CanView(staf, "sdm/absensi") {
		t.Fatal("menu yang ditambahkan khusus user tidak terbaca")
	}
	if err := HapusAksesUser(nama); err != nil {
		t.Fatal(err)
	}
	if !CanView(staf, "keuangan/jurnal-umum") {
		t.Fatal("setelah dihapus, hak akses harus kembali ke role")
	}
}

func TestAksesUserTidakMemberiGaji(t *testing.T) {
	const nama = "tes.aksesgaji"
	t.Cleanup(func() { HapusAksesUser(nama) })
	if err := UbahAksesUser(nama, []string{"sdm/gaji", "sdm/periode-gaji", "profile/profil-saya"}); err != nil {
		t.Fatal(err)
	}
	staf := User{Username: nama, Role: "SDM"}
	if CanView(staf, "sdm/gaji") {
		t.Fatal("hak gaji per user tidak boleh diberikan kepada selain Admin dan Manajer SDM")
	}
}

func TestAksesUserPolaSalah(t *testing.T) {
	if err := UbahAksesUser("tes.pola", []string{"bukan-pola"}); err == nil {
		t.Fatal("pola akses salah diterima")
	}
}
