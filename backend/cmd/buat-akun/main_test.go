package main

import "testing"

func TestPeranUntuk(t *testing.T) {
	cases := map[string]string{
		"Manager Bisnis":           "MANAGER_BISNIS",
		"Admin Bisnis":             "ADMIN_BISNIS",
		"Admin Coll & Bisnis":      "ADMIN_COLL_BISNIS",
		"Manager Keuangan":         "MANAGER_KEUANGAN",
		"Admin Koperasi":           "ADMIN_KOPERASI",
		"Manager Internal Control": "MANAGER_INTERNAL_CONTROL",
		"Admin Audit Internal":     "ADMIN_AUDIT_INTERNAL",
		"Kadept.Collection":        "KADEPT_COLLECTION",
		"Collection- Operasional":  "COLLECTION_OPERASIONAL",
		"Manager SDM & Sarana":     "MANAGER_SDM_SARANA",
		"  admin   sarana ":        "ADMIN_SARANA",
		"IT":                       "IT",
		"Sekretariatan":            "SEKRETARIATAN",
	}
	for jab, want := range cases {
		got, ok := peranUntuk(jab)
		if !ok || got != want {
			t.Errorf("%q = %q (%v), seharusnya %q", jab, got, ok, want)
		}
	}
	if _, ok := peranUntuk("Jabatan Tidak Dikenal"); ok {
		t.Error("jabatan tanpa role diterima")
	}
}
