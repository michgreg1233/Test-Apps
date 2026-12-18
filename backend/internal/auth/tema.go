package auth

import "regexp"

// Warna sidebar pilihan user, dalam bentuk heks #rrggbb (huruf kecil).
// Bisa satu warna, atau gradasi dua warna dipisah koma: "#rrggbb,#rrggbb" (atas ke bawah).
// Kosong berarti memakai warna bawaan (--green-darker di index.css).

var warnaRe = regexp.MustCompile(`^#[0-9a-f]{6}(,#[0-9a-f]{6})?$`)

// ValidWarna: kosong (kembali ke bawaan), #rrggbb, atau gradasi #rrggbb,#rrggbb.
func ValidWarna(warna string) bool {
	return warna == "" || warnaRe.MatchString(warna)
}

// warnaOf mengembalikan warna user bila valid; selain itu warna bawaan.
func warnaOf(warna string) string {
	if ValidWarna(warna) {
		return warna
	}
	return ""
}
