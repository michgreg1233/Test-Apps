package main

import "testing"

func TestPeranUntuk(t *testing.T) {
	cases := map[string]string{
		"Manager Keuangan":          "MANAGER_KEUANGAN",
		"Staff Dafnom":              "STAFF_DAFNOM",
		"  staff   dafnom ":         "STAFF_DAFNOM",
		"Collection- Operasional":   "",
		"Asman SDM":                 "ASMAN_SDM",
		"Kadiv Collection & Banpot": "KADIV_COLLECTION_BANPOT",
		"Office Boy":                "OFFICE_BOY",
		"Manager SDM":               "MANAJER_SDM",
		"Staff keuangan":            "KEUANGAN",
	}
	for jab, want := range cases {
		got, ok := peranUntuk(jab)
		if want == "" {
			if ok {
				t.Errorf("%q diterima dengan role %q, seharusnya tidak punya role", jab, got)
			}
			continue
		}
		if !ok || got != want {
			t.Errorf("%q = %q (%v), seharusnya %q", jab, got, ok, want)
		}
	}
	if _, ok := peranUntuk("Jabatan Tidak Dikenal"); ok {
		t.Error("jabatan tanpa role diterima")
	}
}
