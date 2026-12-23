package auth

import "testing"

func TestRoleJabatanUnik(t *testing.T) {
	kode, prefix := map[string]bool{}, map[string]bool{}
	for _, r := range Roles() {
		if kode[r.Kode] || prefix[r.Prefix] {
			t.Errorf("kode atau awalan role ganda: %s %s", r.Kode, r.Prefix)
		}
		kode[r.Kode], prefix[r.Prefix] = true, true
	}
	// Role jabatan baru dari karyawan.csv (2026-12-22) harus ada dan punya hak akses.
	for _, k := range []string{"MANAGER_KEUANGAN", "STAFF_DAFNOM", "ASMAN_SDM", "STAFF_SARANA_KANTOR", "DRIVER"} {
		r, ok := RoleByKode(k)
		if !ok || len(r.Akses) == 0 {
			t.Errorf("role %s tidak ada atau tanpa hak akses", k)
		}
	}
}

func TestGajiSdmTanpaAdminSDM(t *testing.T) {
	asman := User{Username: "asm", Role: "ASMAN_SDM"}
	if CanView(asman, "sdm/gaji") {
		t.Fatal("Asman SDM (base Admin SDM) tidak boleh melihat gaji (Mich, 2026-12-19)")
	}
	manajer := User{Username: "msd", Role: "MANAJER_SDM"}
	if !CanView(manajer, "sdm/gaji") {
		t.Fatal("Manajer SDM harus bisa melihat gaji")
	}
	staf := User{Username: "sa", Role: "STAFF_SARANA_KANTOR"}
	if CanView(staf, "sdm/gaji") {
		t.Fatal("Staff Sarana Kantor tidak boleh melihat gaji")
	}
}

func TestGajiManagerKeuangan(t *testing.T) {
	if !CanView(User{Username: "mke", Role: "MANAGER_KEUANGAN"}, "sdm/gaji") {
		t.Fatal("Manager Keuangan harus bisa melihat gaji (Mich, 2026-12-19)")
	}
	if CanView(User{Username: "dfn", Role: "STAFF_DAFNOM"}, "pelayanan/form-pengajuan") {
		t.Error("Staff Dafnom tidak seharusnya membuka Form Pengajuan")
	}
}
