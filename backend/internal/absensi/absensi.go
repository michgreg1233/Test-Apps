// Package absensi mengatur absen masuk dan pulang karyawan Koperasi CBD Pusat.
//
// Aturan (Mich, 2026-12-15):
//   - Jam masuk 08.15, pulang 17.00, toleransi terlambat 15 menit (terlambat bila lewat 08.30 WIB).
//   - Hari kerja Senin–Jumat, ditambah Sabtu pada minggu pertama bulan (tanggal 1–7).
//   - Absen memakai GPS dan foto; posisi harus dalam radius 50 m dari kantor pusat.
package absensi

import (
	"math"
	"strconv"
	"time"
)

// WIB: zona waktu kantor. Memakai offset tetap agar tidak bergantung pada tzdata Windows.
var WIB = time.FixedZone("WIB", 7*60*60)

const (
	RadiusMeter  = 50.0
	batasMasuk   = 8*60 + 30 // menit sejak 00.00: terlambat bila setelah 08.30
	jamPulang    = 17 * 60   // pulang cepat bila sebelum 17.00
	maksFotoByte = 300 * 1024
)

// HariKerja: Senin–Jumat, dan Sabtu di minggu pertama bulan.
func HariKerja(t time.Time) bool {
	t = t.In(WIB)
	switch t.Weekday() {
	case time.Saturday:
		return t.Day() <= 7
	case time.Sunday:
		return false
	default:
		return true
	}
}

func menit(t time.Time) int {
	t = t.In(WIB)
	return t.Hour()*60 + t.Minute()
}

// Terlambat: masuk setelah 08.30 WIB.
func Terlambat(masuk time.Time) bool { return menit(masuk) > batasMasuk }

// PulangCepat: pulang sebelum 17.00 WIB.
func PulangCepat(pulang time.Time) bool { return menit(pulang) < jamPulang }

// Tanggal: tanggal kalender WIB dalam format YYYY-MM-DD.
func Tanggal(t time.Time) string { return t.In(WIB).Format("2006-01-02") }

// Jarak menghitung jarak dua koordinat dalam meter (rumus haversine).
func Jarak(lat1, lng1, lat2, lng2 float64) float64 {
	const r = 6371000.0
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * r * math.Asin(math.Sqrt(a))
}

// Lokasi adalah koordinat GPS.
type Lokasi struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// LokasiKantor adalah satu lokasi kantor yang valid untuk absen (mis. kantor pusat atau cabang
// tempat AO bekerja). Absen hanya diterima bila berada dalam radius dari salah satunya.
type LokasiKantor struct {
	Kode string  `json:"kode"`
	Nama string  `json:"nama"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}

func (l LokasiKantor) pos() Lokasi { return Lokasi{Lat: l.Lat, Lng: l.Lng} }

func (l Lokasi) valid() bool {
	return l.Lat >= -90 && l.Lat <= 90 && l.Lng >= -180 && l.Lng <= 180 && !(l.Lat == 0 && l.Lng == 0)
}

// Record adalah satu hari absensi seorang karyawan. Foto tidak ikut JSON daftar;
// diambil lewat endpoint foto.
type Record struct {
	Karyawan     string     `json:"karyawan"`
	Nama         string     `json:"nama,omitempty"`
	Tanggal      string     `json:"tanggal"`
	JamMasuk     *time.Time `json:"jam_masuk,omitempty"`
	LatMasuk     float64    `json:"lat_masuk"`
	LngMasuk     float64    `json:"lng_masuk"`
	JarakMasuk   float64    `json:"jarak_masuk"`
	Terlambat    bool       `json:"terlambat"`
	JamPulang    *time.Time `json:"jam_pulang,omitempty"`
	LatPulang    float64    `json:"lat_pulang,omitempty"`
	LngPulang    float64    `json:"lng_pulang,omitempty"`
	JarakPulang  float64    `json:"jarak_pulang"`
	PulangCepat  bool       `json:"pulang_cepat"`
	LokasiMasuk  string     `json:"lokasi_masuk"`
	LokasiPulang string     `json:"lokasi_pulang,omitempty"`
	FotoMasuk    string     `json:"-"`
	FotoPulang   string     `json:"-"`
}

// Absen adalah isian dari perangkat saat absen masuk atau pulang.
type Absen struct {
	Lokasi Lokasi
	Foto   string // data URL JPEG/PNG
}

// validasiAbsen memeriksa posisi dan foto, lalu memilih lokasi kantor terdekat yang masih
// dalam radius. Mengembalikan lokasi yang dipakai dan jaraknya.
func validasiAbsen(a Absen, daftar []LokasiKantor) (LokasiKantor, float64, error) {
	if !a.Lokasi.valid() {
		return LokasiKantor{}, 0, ErrInput("Lokasi GPS tidak terbaca. Aktifkan GPS lalu coba lagi.")
	}
	if len(a.Foto) == 0 {
		return LokasiKantor{}, 0, ErrInput("Foto wajib diambil saat absen")
	}
	if len(a.Foto) > maksFotoByte*4/3+64 { // base64 ~ 4/3 ukuran biner
		return LokasiKantor{}, 0, ErrInput("Foto terlalu besar")
	}
	ok := false
	for _, p := range []string{"data:image/jpeg;base64,", "data:image/png;base64,", "data:image/webp;base64,"} {
		if len(a.Foto) > len(p) && a.Foto[:len(p)] == p {
			ok = true
		}
	}
	if !ok {
		return LokasiKantor{}, 0, ErrInput("Format foto tidak didukung (JPEG, PNG, atau WebP)")
	}
	if len(daftar) == 0 {
		return LokasiKantor{}, 0, ErrInput("Belum ada lokasi kantor yang diatur. Minta Admin SDM atau Manajer SDM menambahkannya.")
	}
	var pilih LokasiKantor
	var jarakPilih float64
	ada := false
	terdekat := math.Inf(1)
	for _, k := range daftar {
		d := Jarak(a.Lokasi.Lat, a.Lokasi.Lng, k.Lat, k.Lng)
		if d < terdekat {
			terdekat = d
		}
		if d <= RadiusMeter && (!ada || d < jarakPilih) {
			pilih, jarakPilih, ada = k, d, true
		}
	}
	if !ada {
		return LokasiKantor{}, terdekat, ErrOutOfRange(terdekat)
	}
	return pilih, jarakPilih, nil
}

// ErrInput: isian tidak valid (HTTP 400).
type ErrInput string

func (e ErrInput) Error() string { return string(e) }

// ErrOutOfRange: posisi di luar radius kantor (HTTP 400, dengan jarak).
type ErrOutOfRange float64

func (e ErrOutOfRange) Error() string {
	return "Anda berada sekitar " + strconv.Itoa(int(math.Round(float64(e)))) + " m dari lokasi kantor terdekat. Absen hanya bisa dilakukan dalam radius 50 m dari lokasi kantor yang terdaftar."
}
