package absensi

import (
	"encoding/json"
	"testing"
	"time"
)

func wib(y int, m time.Month, d, h, mi int) time.Time {
	return time.Date(y, m, d, h, mi, 0, 0, WIB)
}

func TestHariKerja(t *testing.T) {
	cases := []struct {
		name string
		t    time.Time
		want bool
	}{
		{"senin", wib(2026, 12, 14, 9, 0), true},              // Senin
		{"jumat", wib(2026, 12, 18, 9, 0), true},              // Jumat
		{"sabtu minggu pertama", wib(2027, 1, 2, 9, 0), true}, // Sabtu tgl 2
		{"sabtu tgl 7", wib(2026, 12, 5, 9, 0), true},         // Sabtu tgl 5, minggu pertama
		{"sabtu tgl 8", wib(2026, 12, 12, 9, 0), false},       // Sabtu tgl 12
		{"minggu", wib(2026, 12, 13, 9, 0), false},
	}
	for _, c := range cases {
		if got := HariKerja(c.t); got != c.want {
			t.Errorf("%s: HariKerja(%v) = %v, want %v", c.name, c.t, got, c.want)
		}
	}
}

func TestTerlambatDanPulangCepat(t *testing.T) {
	if Terlambat(wib(2026, 12, 14, 8, 30)) {
		t.Error("08.30 masih dalam toleransi")
	}
	if !Terlambat(wib(2026, 12, 14, 8, 31)) {
		t.Error("08.31 harus terlambat")
	}
	if !PulangCepat(wib(2026, 12, 14, 16, 59)) {
		t.Error("16.59 harus pulang cepat")
	}
	if PulangCepat(wib(2026, 12, 14, 17, 0)) {
		t.Error("17.00 tidak pulang cepat")
	}
}

func TestJarak(t *testing.T) {
	// Sekitar 111 km per derajat lintang.
	d := Jarak(-6, 106, -5, 106)
	if d < 110000 || d > 112000 {
		t.Errorf("jarak 1 derajat lintang = %v m", d)
	}
	if Jarak(-6.2, 106.8, -6.2, 106.8) != 0 {
		t.Error("titik sama harus 0 m")
	}
}

const kantorTes = "-6.2000,106.8000"

func daftarKantor(t *testing.T) []LokasiKantor {
	t.Helper()
	l, err := parseLokasi(kantorTes)
	if err != nil {
		t.Fatal(err)
	}
	cabang, _ := parseLokasi("-6.9347, 107.6615")
	return []LokasiKantor{
		{Kode: "LOK-001", Nama: "Kantor Pusat", Lat: l.Lat, Lng: l.Lng},
		{Kode: "LOK-002", Nama: "Cabang Bandung", Lat: cabang.Lat, Lng: cabang.Lng},
	}
}

const fotoTes = "data:image/jpeg;base64,AAAA"

func TestValidasiAbsenRadius(t *testing.T) {
	kantor := daftarKantor(t)
	// Sekitar 20 m dari kantor (dalam radius).
	dekat := Absen{Lokasi: Lokasi{Lat: -6.20018, Lng: 106.8}, Foto: fotoTes}
	lok, _, err := validasiAbsen(dekat, kantor)
	if err != nil {
		t.Errorf("dalam radius ditolak: %v", err)
	}
	if lok.Nama != "Kantor Pusat" {
		t.Errorf("lokasi = %q, mau Kantor Pusat", lok.Nama)
	}
	// Dekat cabang: lokasi yang dipilih harus cabang.
	dekatCabang := Absen{Lokasi: Lokasi{Lat: -6.93475, Lng: 107.6615}, Foto: fotoTes}
	if lok, _, err := validasiAbsen(dekatCabang, kantor); err != nil || lok.Nama != "Cabang Bandung" {
		t.Errorf("dekat cabang = %q, %v", lok.Nama, err)
	}
	// Sekitar 1 km dari kantor.
	jauh := Absen{Lokasi: Lokasi{Lat: -6.209, Lng: 106.8}, Foto: fotoTes}
	if _, _, err := validasiAbsen(jauh, kantor); err == nil {
		t.Error("di luar radius 50 m harus ditolak")
	}
}

func TestValidasiAbsenIsian(t *testing.T) {
	kantor := daftarKantor(t)
	dekat := Lokasi{Lat: -6.2, Lng: 106.8}
	cases := map[string]Absen{
		"tanpa foto":        {Lokasi: dekat},
		"foto bukan gambar": {Lokasi: dekat, Foto: "data:text/html;base64,AAAA"},
		"gps tidak ada":     {Foto: fotoTes},
	}
	for name, a := range cases {
		if _, _, err := validasiAbsen(a, kantor); err == nil {
			t.Errorf("%s harus ditolak", name)
		}
	}
	if _, _, err := validasiAbsen(Absen{Lokasi: dekat, Foto: fotoTes}, nil); err == nil {
		t.Error("belum ada lokasi kantor harus ditolak")
	}
}

func TestParseLokasi(t *testing.T) {
	if l, err := parseLokasi(" -6.2088, 106.8456 "); err != nil || l.Lat != -6.2088 || l.Lng != 106.8456 {
		t.Errorf("parseLokasi = %v, %v", l, err)
	}
	for _, s := range []string{"-6.2", "a,b", "100,10"} {
		if _, err := parseLokasi(s); err == nil {
			t.Errorf("%q harus ditolak", s)
		}
	}
}

func TestMemStoreAturanSatuKaliPerHari(t *testing.T) {
	s := NewMemStore()
	now := wib(2026, 12, 14, 8, 0)
	rec := Record{Karyawan: "KRY-001", Tanggal: Tanggal(now), JamMasuk: &now, FotoMasuk: fotoTes}
	if err := s.Masuk(rec); err != nil {
		t.Fatal(err)
	}
	if err := s.Masuk(rec); err != ErrSudahAbsen {
		t.Errorf("masuk kedua = %v", err)
	}
	if err := s.Pulang("KRY-001", rec.Tanggal, now, Lokasi{Lat: -6.2, Lng: 106.8}, "Kantor Pusat", 0, fotoTes); err != nil {
		t.Fatal(err)
	}
	if err := s.Pulang("KRY-001", rec.Tanggal, now, Lokasi{}, "", 0, fotoTes); err != ErrSudahPulang {
		t.Errorf("pulang kedua = %v", err)
	}
	if err := s.Pulang("KRY-002", rec.Tanggal, now, Lokasi{}, "", 0, fotoTes); err != ErrBelumMasuk {
		t.Errorf("pulang tanpa masuk = %v", err)
	}
}

func TestLokasiJSON(t *testing.T) {
	b, _ := json.Marshal(Lokasi{Lat: -6.9, Lng: 107.6})
	if string(b) != `{"lat":-6.9,"lng":107.6}` {
		t.Errorf("json Lokasi = %s", b)
	}
}
