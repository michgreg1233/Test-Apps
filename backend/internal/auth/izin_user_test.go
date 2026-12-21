package auth

import "testing"

func TestIzinUserKelolaKaryawan(t *testing.T) {
	const nama = "tes.izinuser"
	t.Cleanup(func() { HapusIzinUser(nama) })
	staf := User{Username: nama, Role: "SDM"}
	if CanManageEntity(staf, "karyawan") {
		t.Fatal("staf SDM tidak seharusnya bisa kelola karyawan tanpa izin")
	}
	if err := UbahIzinUser(nama, []string{"karyawan"}); err != nil {
		t.Fatal(err)
	}
	if !CanManageEntity(staf, "karyawan") {
		t.Fatal("izin kelola karyawan per user tidak berlaku")
	}
	if CanManageEntity(staf, "bank") {
		t.Fatal("izin karyawan tidak boleh membuka kelola bank")
	}
	if err := HapusIzinUser(nama); err != nil {
		t.Fatal(err)
	}
	if CanManageEntity(staf, "karyawan") {
		t.Fatal("setelah dihapus, izin harus kembali ke role")
	}
}

func TestIzinGajiHanyaAdminSDM(t *testing.T) {
	const nama = "tes.izingaji"
	t.Cleanup(func() { HapusIzinUser(nama) })
	if err := UbahIzinUser(nama, []string{"gaji"}); err != nil {
		t.Fatal(err)
	}
	if CanManageEntity(User{Username: nama, Role: "SDM"}, "gaji") {
		t.Fatal("izin gaji tidak boleh diberikan kepada staf SDM")
	}
	if CanManageEntity(User{Username: nama, Role: "ADMIN_SDM"}, "gaji") {
		t.Fatal("Admin SDM tidak boleh kelola gaji (Mich, 2026-12-19)")
	}
	if !CanManageEntity(User{Username: nama, Role: "MANAJER_SDM"}, "gaji") {
		t.Fatal("Manajer SDM harus bisa kelola gaji")
	}
}

func TestIzinTidakDikenal(t *testing.T) {
	if err := UbahIzinUser("tes.izinburuk", []string{"kelola-semua"}); err == nil {
		t.Fatal("izin tidak dikenal diterima")
	}
}
