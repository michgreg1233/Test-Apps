package absensi

import (
	"math"
	"strings"
)

// lokasiImpor: lokasi kantor yang selalu ditambahkan saat server dijalankan, bila belum ada.
// Dicek berdasarkan nama (tanpa memperhatikan huruf besar-kecil) atau koordinat yang sama,
// sehingga tidak dobel. Lokasi lain tidak diubah atau dihapus.
var lokasiImpor = []struct {
	Nama string
	Lat  float64
	Lng  float64
}{
	{Nama: "Kantor Pusat Baru", Lat: -6.9347120359417325, Lng: 107.66148336943849},
	{Nama: "KANTOR CABANG GORONTALO", Lat: 0.57735919, Lng: 123.04511234},
	{Nama: "KANTOR CABANG NTT", Lat: -10.20275698, Lng: 123.60656715},
	{Nama: "KANTOR CABANG PALOPO", Lat: -2.99665376, Lng: 120.19549057},
	{Nama: "KANTOR CABANG PALU", Lat: -0.90838732, Lng: 119.88576293},
}

// toleransiKoordinat: selisih derajat yang dianggap titik yang sama (sekitar 0,1 m).
const toleransiKoordinat = 1e-6

// ImportLokasiKantor menambahkan lokasi dari lokasiImpor yang belum ada di penyimpanan.
func ImportLokasiKantor(s Store) error {
	ada, err := s.LokasiList()
	if err != nil {
		return err
	}
	for _, l := range lokasiImpor {
		if sudahAda(ada, l.Nama, l.Lat, l.Lng) {
			continue
		}
		k, err := s.LokasiTambah(l.Nama, Lokasi{Lat: l.Lat, Lng: l.Lng})
		if err != nil {
			return err
		}
		ada = append(ada, k)
	}
	return nil
}

func sudahAda(daftar []LokasiKantor, nama string, lat, lng float64) bool {
	for _, k := range daftar {
		if strings.EqualFold(strings.TrimSpace(k.Nama), nama) {
			return true
		}
		if math.Abs(k.Lat-lat) < toleransiKoordinat && math.Abs(k.Lng-lng) < toleransiKoordinat {
			return true
		}
	}
	return false
}
