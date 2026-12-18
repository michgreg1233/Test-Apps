package absensi

import (
	"errors"
	"sort"
	"time"
)

// Hari libur tambahan: tanggal merah nasional dan libur lain yang ditetapkan Admin SDM atau
// Manajer SDM lewat tombol Hari Libur di menu Absensi (Mich, 2026-12-18). Dipakai untuk
// menentukan batas jam pengajuan lembur (paket lembur).
// KerjaTambahan: tanggal yang dianggap hari kerja walau biasanya libur (mis. Sabtu). Tidak dihitung libur
// di PDF rekap absensi maupun di batas jam lembur.

var ErrLiburTidakAda = errors.New("Hari libur tidak ditemukan")

// HariLibur: satu tanggal libur. Tanggal berformat YYYY-MM-DD.
type HariLibur struct {
	Tanggal       string `json:"tanggal"`
	Keterangan    string `json:"keterangan"`
	KerjaTambahan bool   `json:"kerja_tambahan"`
}

// LiburStore: daftar hari libur tambahan. Dipakai bersama Store (memori dan PostgreSQL).
type LiburStore interface {
	LiburList() ([]HariLibur, error) // diurutkan menurut tanggal
	LiburSimpan(h HariLibur) error   // menimpa keterangan bila tanggal sudah ada
	LiburHapus(tanggal string) error // ErrLiburTidakAda bila tanggal tidak ada
}

func (s *MemStore) LiburList() ([]HariLibur, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]HariLibur, 0, len(s.libur))
	for _, h := range s.libur {
		out = append(out, h)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Tanggal < out[j].Tanggal })
	return out, nil
}

func (s *MemStore) LiburSimpan(h HariLibur) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.libur == nil {
		s.libur = map[string]HariLibur{}
	}
	s.libur[h.Tanggal] = h
	return nil
}

func (s *MemStore) LiburHapus(tanggal string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.libur[tanggal]; !ok {
		return ErrLiburTidakAda
	}
	delete(s.libur, tanggal)
	return nil
}

// tanggalValid memeriksa format YYYY-MM-DD.
func tanggalValid(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}
