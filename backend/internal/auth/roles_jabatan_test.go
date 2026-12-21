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
	for _, k := range []string{"MANAGER_BISNIS", "ADMIN_COLL_BISNIS", "IT", "SEKRETARIATAN"} {
		r, ok := RoleByKode(k)
		if !ok || len(r.Akses) == 0 {
			t.Errorf("role %s tidak ada atau tanpa hak akses", k)
		}
	}
}

func TestGajiSdmSaranaTanpaAdmin(t *testing.T) {
	admin := User{Username: "ass", Role: "ADMIN_SDM_SARANA"}
	if CanView(admin, "sdm/gaji") {
		t.Fatal("Admin SDM & Sarana tidak boleh melihat gaji (Mich, 2026-12-19)")
	}
	manajer := User{Username: "mss", Role: "MANAGER_SDM_SARANA"}
	if !CanView(manajer, "sdm/gaji") {
		t.Fatal("Manager SDM & Sarana harus bisa melihat gaji")
	}
	staf := User{Username: "sa", Role: "STAFF_SARANA"}
	if CanView(staf, "sdm/gaji") {
		t.Fatal("Staff Sarana tidak boleh melihat gaji")
	}
}

func TestPengajuanManagerBisnis(t *testing.T) {
	manajer := User{Username: "mbs", Role: "MANAGER_BISNIS"}
	if !CanView(manajer, "pelayanan/form-pengajuan") || !CanView(manajer, "pelayanan/daftar-pengajuan") {
		t.Fatal("Manager Bisnis harus bisa membuka Form dan Daftar Pengajuan")
	}
	for _, role := range []string{"MANAGER_KEUANGAN", "MANAGER_INTERNAL_CONTROL", "KADEPT_COLLECTION"} {
		if CanView(User{Username: "x", Role: role}, "pelayanan/form-pengajuan") {
			t.Errorf("%s tidak seharusnya membuka Form Pengajuan", role)
		}
	}
}
