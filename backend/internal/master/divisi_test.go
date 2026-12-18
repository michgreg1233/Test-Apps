package master

import "testing"

// Divisi karyawan: pilihan dari DivisiList, boleh kosong, nilai lain ditolak.
func TestValidateDivisi(t *testing.T) {
	ok := map[string]string{"nama": "Budi", "divisi": "SDM & SARANA"}
	if _, _, err := validate("karyawan", ok); err != nil {
		t.Fatalf("divisi dari daftar seharusnya diterima: %v", err)
	}
	kosong := map[string]string{"nama": "Budi", "divisi": ""}
	if _, _, err := validate("karyawan", kosong); err != nil {
		t.Fatalf("divisi kosong seharusnya diterima: %v", err)
	}
	salah := map[string]string{"nama": "Budi", "divisi": "IT"}
	if _, _, err := validate("karyawan", salah); err == nil {
		t.Fatal("divisi di luar daftar seharusnya ditolak")
	}
}
