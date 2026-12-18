package lembur

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

var (
	ErrTidakAda     = errors.New("Pengajuan lembur tidak ditemukan")
	ErrSudahDiputus = errors.New("Pengajuan ini sudah diputuskan")
)

// Pengajuan: satu entri lembur. Nama, divisi, dan jabatan diisi handler dari data karyawan.
type Pengajuan struct {
	Kode         string  `json:"kode"`
	Karyawan     string  `json:"karyawan"`
	Nama         string  `json:"nama"`
	Divisi       string  `json:"divisi"`
	Jabatan      string  `json:"jabatan"`
	Tanggal      string  `json:"tanggal"`
	Jam          float64 `json:"jam"`
	HariLibur    bool    `json:"hari_libur"`
	Status       string  `json:"status"`
	DiajukanOleh string  `json:"diajukan_oleh"`
	DiputusOleh  string  `json:"diputus_oleh"`
	Batch        string  `json:"batch"`   // kosong bila pengajuan mandiri
	Konteks      string  `json:"konteks"` // keperluan lembur, diisi Manajer SDM untuk batch
}

// Store menyimpan pengajuan lembur. Ada dua implementasi: memori dan PostgreSQL.
type Store interface {
	List(karyawan string) ([]Pengajuan, error) // karyawan kosong = semua karyawan
	Tambah(rows []Pengajuan) error             // satu transaksi
	Putus(kode, status, oleh string) error     // ErrTidakAda / ErrSudahDiputus
}

// MemStore menyimpan pengajuan di memori.
type MemStore struct {
	mu   sync.Mutex
	rows []Pengajuan
	seq  int
}

func NewMemStore() *MemStore { return &MemStore{} }

func (s *MemStore) List(karyawan string) ([]Pengajuan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Pengajuan
	for _, r := range s.rows {
		if karyawan == "" || r.Karyawan == karyawan {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tanggal != out[j].Tanggal {
			return out[i].Tanggal > out[j].Tanggal
		}
		return out[i].Kode > out[j].Kode
	})
	return out, nil
}

func (s *MemStore) Tambah(rows []Pengajuan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range rows {
		s.seq++
		r.Kode = fmt.Sprintf("LBR-%06d", s.seq)
		s.rows = append(s.rows, r)
	}
	return nil
}

func (s *MemStore) Putus(kode, status, oleh string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.rows {
		if s.rows[i].Kode != kode {
			continue
		}
		if s.rows[i].Status != StatusDiajukan {
			return ErrSudahDiputus
		}
		s.rows[i].Status = status
		s.rows[i].DiputusOleh = oleh
		return nil
	}
	return ErrTidakAda
}
