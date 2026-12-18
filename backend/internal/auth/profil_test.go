package auth

import "testing"

func TestValidFoto(t *testing.T) {
	const ok = "data:image/jpeg;base64,/9j/4AAQ"
	cases := map[string]bool{
		"":                                    true, // kosong = hapus foto
		ok:                                    true,
		"data:image/png;base64,iVBORw0KGgo=":  true,
		"data:image/webp;base64,UklGRg==":     true,
		"data:image/gif;base64,R0lGODlh":      false,
		"data:image/jpeg;base64,":             false,
		"https://contoh.test/foto.jpg":        false,
		"data:text/html;base64,PGgxPg==":      false,
		"data:image/jpeg;base64," + longStr(): false, // terlalu besar
	}
	for foto, want := range cases {
		if got := validFoto(foto); got != want {
			t.Errorf("validFoto(%.40q) = %v, harus %v", foto, got, want)
		}
	}
}

func TestValidWarna(t *testing.T) {
	cases := map[string]bool{
		"":                     true, // kosong = bawaan
		"#1f5fa8":              true,
		"#000000":              true,
		"#1F5FA8":              false, // harus huruf kecil
		"1f5fa8":               false,
		"#fff":                 false,
		"merah":                false,
		"#12345g":              false,
		"#1f5fa8,#000000":      true, // gradasi dua warna
		"#1f5fa8,":             false,
		"#1f5fa8,#000000,#fff": false,
		"#1F5FA8,#000000":      false,
	}
	for warna, want := range cases {
		if got := ValidWarna(warna); got != want {
			t.Errorf("ValidWarna(%q) = %v, harus %v", warna, got, want)
		}
	}
	if warnaOf("merah") != "" || warnaOf("#1f5fa8") != "#1f5fa8" {
		t.Errorf("warnaOf harus membuang warna yang tidak valid")
	}
}

func longStr() string {
	b := make([]byte, maksFoto)
	for i := range b {
		b[i] = 'A'
	}
	return string(b)
}
