package auth

import "testing"

// Daftar SLIK Ditolak dan Approval Ditolak ada di menu Pelayanan (Mich, 2026-12-22).
// Role yang sebelumnya bisa membukanya lewat Bank (pembiayaan/*) tetap bisa lewat kunci Pelayanan.
// Role Bank dan role lain tanpa Pelayanan tidak punya akses.
func TestAksesSubmenuDitolakPelayanan(t *testing.T) {
	kunci := []string{"pelayanan/slik-ditolak", "pelayanan/approval-ditolak"}
	boleh := []string{"ASDIR", "MANAJER", "AO", "MANAGER_KEUANGAN", "KADIV_BISNIS", "KADIV_OPERASIONAL", "ADMIN_BISNIS"}
	tolak := []string{"USER_BANK", "ADMIN_BANK", "KEUANGAN", "SDM", "ADMIN_SDM"}
	for _, role := range boleh {
		for _, k := range kunci {
			if !CanView(User{Role: role}, k) {
				t.Errorf("role %s harus bisa membuka %s", role, k)
			}
		}
	}
	for _, role := range tolak {
		for _, k := range kunci {
			if CanView(User{Role: role}, k) {
				t.Errorf("role %s tidak boleh membuka %s", role, k)
			}
		}
	}
}

// Kunci lama Bank tidak lagi memberi akses ke submenu yang sudah dipindah (kecuali role yang juga punya Pelayanan).
func TestRoleBankTidakPunyaSubmenuDitolak(t *testing.T) {
	for _, role := range []string{"USER_BANK", "ADMIN_BANK"} {
		u := User{Role: role}
		if CanView(u, "pelayanan/slik-ditolak") || CanView(u, "pelayanan/approval-ditolak") {
			t.Errorf("role Bank %s tidak boleh punya akses submenu Pelayanan ditolak", role)
		}
		if !CanView(u, "pembiayaan/daftar-slik") {
			t.Errorf("role Bank %s harus tetap bisa membuka Daftar SLIK", role)
		}
	}
}
