package sarana

import (
	"strings"
	"testing"
)

// Hasil QR sudah dicek terbaca oleh pemindai (OpenCV) untuk versi 1–10 dan
// kedelapan mask saat fitur ini dibuat. Tes ini menjaga struktur dasarnya.
func TestBuatQR(t *testing.T) {
	cases := []struct {
		teks   string
		ukuran int
	}{
		{"PRT-001", 21}, // versi 1
		{"http://localhost:5173/barang/PRT-001", 29}, // versi 3
		{strings.Repeat("a", MaksTeksQR), 57},        // versi 10
	}
	for _, c := range cases {
		q, err := BuatQR(c.teks)
		if err != nil {
			t.Fatalf("%q: %v", c.teks, err)
		}
		if q.Ukuran != c.ukuran {
			t.Errorf("%q: ukuran %d, mau %d", c.teks, q.Ukuran, c.ukuran)
		}
		// Pola finder kiri atas: sudut hitam, cincin putih di jarak 2... tepi luar hitam.
		if !q.Modul[0][0] || q.Modul[1][1] || !q.Modul[3][3] {
			t.Errorf("%q: pola finder salah", c.teks)
		}
		// Modul gelap tetap di (8, ukuran-8).
		if !q.Modul[q.Ukuran-8][8] {
			t.Errorf("%q: modul gelap tetap tidak ada", c.teks)
		}
	}
	if _, err := BuatQR(strings.Repeat("a", MaksTeksQR+1)); err != ErrTeksQRTerlaluPanjang {
		t.Errorf("teks terlalu panjang: err = %v", err)
	}
	a, _ := BuatQR("PRT-001")
	b, _ := BuatQR("PRT-002")
	if a.SVG() == b.SVG() {
		t.Error("QR untuk unit berbeda harus berbeda")
	}
	if !strings.HasPrefix(a.SVG(), "<svg") {
		t.Error("SVG tidak valid")
	}
}
