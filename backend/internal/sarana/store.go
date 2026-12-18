package sarana

import (
	"sort"
	"sync"
)

// Store menyimpan barang dan unit. Dua implementasi: memori (DATABASE_URL kosong) dan PostgreSQL.
type Store interface {
	ListBarang() ([]Barang, error)
	GetBarang(kode string) (Barang, error) // ErrNotFound bila tidak ada
	CreateBarang(b Barang) error           // ErrDuplikat bila kode sudah ada
	UpdateBarang(kode string, b Barang) error
	DeleteBarang(kode string) error // ErrMasihDipakai bila masih punya unit
	ListUnit(barang string) ([]Unit, error)
	GetUnit(kode string) (Unit, error)
	AddUnit(barang, lokasi string) (Unit, error) // kode unit dibuat otomatis
	UpdateUnit(kode, lokasi string) error
	DeleteUnit(kode string) error
	GetFoto(kode string) (string, error) // "" bila belum ada foto
	SetFoto(kode, foto string) error     // foto: data URL JPEG/PNG/WebP
}

// MemStore menyimpan data di memori (hilang saat server dimulai ulang).
type MemStore struct {
	mu     sync.Mutex
	barang map[string]Barang
	seq    map[string]int // nomor unit terakhir per barang
	unit   map[string]Unit
	foto   map[string]string // foto bukti per unit
}

func NewMemStore() *MemStore {
	return &MemStore{barang: map[string]Barang{}, seq: map[string]int{}, unit: map[string]Unit{}, foto: map[string]string{}}
}

func (s *MemStore) jumlah(kode string) int {
	n := 0
	for _, u := range s.unit {
		if u.Barang == kode {
			n++
		}
	}
	return n
}

func (s *MemStore) ListBarang() ([]Barang, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Barang{}
	for _, b := range s.barang {
		b.Jumlah = s.jumlah(b.Kode)
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kode < out[j].Kode })
	return out, nil
}

func (s *MemStore) GetBarang(kode string) (Barang, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.barang[kode]
	if !ok {
		return Barang{}, ErrNotFound
	}
	b.Jumlah = s.jumlah(kode)
	return b, nil
}

func (s *MemStore) CreateBarang(b Barang) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.barang[b.Kode]; ok {
		return ErrDuplikat
	}
	s.barang[b.Kode] = b
	return nil
}

func (s *MemStore) UpdateBarang(kode string, b Barang) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.barang[kode]
	if !ok {
		return ErrNotFound
	}
	old.Nama, old.Departemen, old.Satuan = b.Nama, b.Departemen, b.Satuan
	s.barang[kode] = old
	return nil
}

func (s *MemStore) DeleteBarang(kode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.barang[kode]; !ok {
		return ErrNotFound
	}
	if s.jumlah(kode) > 0 {
		return ErrMasihDipakai
	}
	delete(s.barang, kode)
	return nil
}

func (s *MemStore) ListUnit(barang string) ([]Unit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Unit{}
	for _, u := range s.unit {
		if u.Barang == barang {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kode < out[j].Kode })
	return out, nil
}

func (s *MemStore) GetUnit(kode string) (Unit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.unit[kode]
	if !ok {
		return Unit{}, ErrNotFound
	}
	return u, nil
}

func (s *MemStore) AddUnit(barang, lokasi string) (Unit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.barang[barang]; !ok {
		return Unit{}, ErrNotFound
	}
	s.seq[barang]++
	for {
		acak, err := kodeAcak(8)
		if err != nil {
			return Unit{}, err
		}
		kode := kodeUnit(barang, s.seq[barang], acak)
		if _, ada := s.unit[kode]; !ada {
			u := Unit{Kode: kode, Barang: barang, Lokasi: lokasi}
			s.unit[kode] = u
			return u, nil
		}
	}
}

func (s *MemStore) UpdateUnit(kode, lokasi string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.unit[kode]
	if !ok {
		return ErrNotFound
	}
	u.Lokasi = lokasi
	s.unit[kode] = u
	return nil
}

func (s *MemStore) DeleteUnit(kode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.unit[kode]; !ok {
		return ErrNotFound
	}
	delete(s.unit, kode)
	delete(s.foto, kode)
	return nil
}

func (s *MemStore) GetFoto(kode string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.unit[kode]; !ok {
		return "", ErrNotFound
	}
	return s.foto[kode], nil
}

func (s *MemStore) SetFoto(kode, foto string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.unit[kode]; !ok {
		return ErrNotFound
	}
	if foto == "" {
		delete(s.foto, kode)
	} else {
		s.foto[kode] = foto
	}
	return nil
}
