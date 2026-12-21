package master

import "testing"

// Latitude dan longitude pengajuan harus angka dengan rentang yang benar; kosong diperbolehkan.
func TestKoordinatPengajuan(t *testing.T) {
	mux, c := setupBerkas(t)
	cases := []struct {
		nama, body string
		want       int
	}{
		{"koordinat valid", `{"nopen":"1","nama_pensiunan":"A","latitude":"-6.9175","longitude":"107.6191"}`, 201},
		{"kosong dua-duanya", `{"nopen":"2","nama_pensiunan":"B","latitude":"","longitude":""}`, 201},
		{"latitude lebih dari 90", `{"nopen":"3","nama_pensiunan":"C","latitude":"91","longitude":"107"}`, 400},
		{"longitude lebih dari 180", `{"nopen":"4","nama_pensiunan":"D","latitude":"-6","longitude":"181"}`, 400},
		{"latitude bukan angka", `{"nopen":"5","nama_pensiunan":"E","latitude":"abc","longitude":"107"}`, 400},
		{"latitude NaN", `{"nopen":"6","nama_pensiunan":"F","latitude":"NaN","longitude":"107"}`, 400},
	}
	for _, tc := range cases {
		if r := do(mux, c["admin"], "POST", "/api/master/pengajuan", tc.body); r.Code != tc.want {
			t.Errorf("%s: harus %d, dapat %d %s", tc.nama, tc.want, r.Code, r.Body)
		}
	}
}
