package lembur

import (
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Melihat persetujuan lembur dan batch: role dengan hak kelola karyawan. Staf lain tidak.
func TestBolehLihatPersetujuan(t *testing.T) {
	cases := []struct {
		role string
		want bool
	}{
		{"ASDIR", true},
		{"ADMIN_SDM", true},
		{"MANAJER_SDM", true},
		{"ADMIN_SDM_SARANA", true},
		{"MANAGER_SDM_SARANA", true},
		{"ADMIN_SARANA_PRASARANA", false},
		{"SDM", false},
		{"MANAJER", false},
		{"KEUANGAN", false},
	}
	for _, c := range cases {
		u := auth.User{Username: "x", Role: c.role}
		if got := bolehLihatPersetujuan(u); got != c.want {
			t.Errorf("role %s: bolehLihatPersetujuan = %v, want %v", c.role, got, c.want)
		}
	}
}

// Menyetujui lembur: hanya Manajer SDM dan Manager SDM & Sarana.
func TestManajerSDM(t *testing.T) {
	for role, want := range map[string]bool{"MANAJER_SDM": true, "MANAGER_SDM_SARANA": true, "ASDIR": false, "ADMIN_SDM": false} {
		if got := manajerSDM(auth.User{Username: "x", Role: role}); got != want {
			t.Errorf("role %s: manajerSDM = %v, want %v", role, got, want)
		}
	}
}
