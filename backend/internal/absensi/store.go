package absensi

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrSudahAbsen     = errors.New("Anda sudah absen masuk hari ini")
	ErrBelumMasuk     = errors.New("Belum ada absen masuk hari ini")
	ErrSudahPulang    = errors.New("Anda sudah absen pulang hari ini")
	ErrLokasiTidakAda = errors.New("Lokasi kantor tidak ditemukan")
)

// Store menyimpan absensi dan daftar lokasi kantor. Ada dua implementasi:
// memori (DATABASE_URL kosong) dan PostgreSQL.
type Store interface {
	LiburStore
	Get(karyawan, tanggal string) (*Record, error) // nil bila belum ada
	Masuk(rec Record) error                        // ErrSudahAbsen bila sudah ada
	Pulang(karyawan, tanggal string, jam time.Time, lokasi Lokasi, lokasiNama string, jarak float64, foto string) error
	Rekap(dari, sampai string) ([]Record, error)          // tanpa foto
	Foto(karyawan, tanggal, jenis string) (string, error) // jenis: "masuk" | "pulang"
	LokasiList() ([]LokasiKantor, error)
	LokasiTambah(nama string, lokasi Lokasi) (LokasiKantor, error)
	LokasiHapus(kode string) error // ErrLokasiTidakAda bila tidak ada
}

// MemStore menyimpan absensi dan lokasi di memori.
type MemStore struct {
	mu     sync.Mutex
	data   map[string]Record // kunci: karyawan|tanggal
	lokasi []LokasiKantor
	seq    int

	kodeAbsen map[string]KodeAbsen // kode IMS/IPC; kunci karyawan|tanggal|slot (kode.go)

	libur map[string]HariLibur // hari libur tambahan; kunci tanggal (libur.go)
}

func NewMemStore() *MemStore {
	return &MemStore{data: map[string]Record{}, libur: map[string]HariLibur{}}
}

func key(karyawan, tanggal string) string { return karyawan + "|" + tanggal }

func (s *MemStore) Get(karyawan, tanggal string) (*Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.data[key(karyawan, tanggal)]
	if !ok {
		return nil, nil
	}
	return &r, nil
}

func (s *MemStore) Masuk(rec Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(rec.Karyawan, rec.Tanggal)
	if _, ok := s.data[k]; ok {
		return ErrSudahAbsen
	}
	s.data[k] = rec
	return nil
}

func (s *MemStore) Pulang(karyawan, tanggal string, jam time.Time, lokasi Lokasi, lokasiNama string, jarak float64, foto string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(karyawan, tanggal)
	r, ok := s.data[k]
	if !ok {
		return ErrBelumMasuk
	}
	if r.JamPulang != nil {
		return ErrSudahPulang
	}
	r.JamPulang = &jam
	r.LatPulang, r.LngPulang = lokasi.Lat, lokasi.Lng
	r.LokasiPulang = lokasiNama
	r.JarakPulang = jarak
	r.PulangCepat = PulangCepat(jam)
	r.FotoPulang = foto
	s.data[k] = r
	return nil
}

func (s *MemStore) Rekap(dari, sampai string) ([]Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Record
	for _, r := range s.data {
		if r.Tanggal >= dari && r.Tanggal <= sampai {
			r.FotoMasuk, r.FotoPulang = "", ""
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *MemStore) Foto(karyawan, tanggal, jenis string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.data[key(karyawan, tanggal)]
	if !ok {
		return "", nil
	}
	if jenis == "pulang" {
		return r.FotoPulang, nil
	}
	return r.FotoMasuk, nil
}

func (s *MemStore) LokasiList() ([]LokasiKantor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]LokasiKantor(nil), s.lokasi...), nil
}

func (s *MemStore) LokasiTambah(nama string, lokasi Lokasi) (LokasiKantor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	k := LokasiKantor{Kode: fmt.Sprintf("LOK-%03d", s.seq), Nama: nama, Lat: lokasi.Lat, Lng: lokasi.Lng}
	s.lokasi = append(s.lokasi, k)
	return k, nil
}

func (s *MemStore) LokasiHapus(kode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, k := range s.lokasi {
		if k.Kode == kode {
			s.lokasi = append(s.lokasi[:i], s.lokasi[i+1:]...)
			return nil
		}
	}
	return ErrLokasiTidakAda
}
