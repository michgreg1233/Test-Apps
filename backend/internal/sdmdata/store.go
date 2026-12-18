package sdmdata

import (
	"fmt"
	"sort"
	"sync"
)

// Store menyimpan gaji, pengajuan izin, dan perjalanan dinas. Dua implementasi:
// memori (DATABASE_URL kosong) dan PostgreSQL.
type Store interface {
	ListGaji() (map[string]Gaji, error) // kunci: kode karyawan
	SetGaji(g Gaji) error
	ListTambahan(periode string) (map[string]Tambahan, error) // kunci: kode karyawan
	SetTambahan(periode string, t Tambahan) error

	ListPeriodeMaster() ([]PeriodeMaster, error)
	GetPeriodeMaster(periode string) (PeriodeMaster, error)           // ErrNotFound bila belum dibuat
	CreatePeriodeMaster(periode string) error                         // ErrSudahAda bila sudah ada
	SubmitPeriode(periode string, slips []Slip, tanggal string) error // ErrPeriodeTerkunci bila sudah submit
	ListSlip(periode string) ([]Slip, error)

	ListIzin() ([]Izin, error)
	CreateIzin(i Izin) (Izin, error) // kode dibuat otomatis IZN-001
	PutusIzin(kode, status, catatan, oleh string) error

	ListPerjadin() ([]Perjadin, error) // Bukti berisi metadata saja
	CreatePerjadin(p Perjadin) (Perjadin, error)
	PutusPerjadin(kode, status, catatan, oleh string) error
	AddBukti(perjadin string, b Bukti) (Bukti, error)
	GetBukti(perjadin string, id int64) (Bukti, error)
	PemilikPerjadin(kode string) (string, error) // kode karyawan pemilik
}

// MemStore menyimpan data di memori.
type MemStore struct {
	mu          sync.Mutex
	gaji        map[string]Gaji
	tambahan    map[string]map[string]Tambahan // periode → kode karyawan → tambahan
	izin        map[string]Izin
	izinSeq     int
	perjadin    map[string]Perjadin
	bukti       map[string][]Bukti // kunci: kode perjadin
	perjadinSeq int
	buktiSeq    int64
	// data bukti asli (tidak ikut daftar)
	buktiData map[int64]string
	periode   map[string]PeriodeMaster
	slip      map[string][]Slip // kunci: periode
}

func NewMemStore() *MemStore {
	return &MemStore{gaji: map[string]Gaji{}, tambahan: map[string]map[string]Tambahan{}, izin: map[string]Izin{}, perjadin: map[string]Perjadin{},
		bukti: map[string][]Bukti{}, buktiData: map[int64]string{},
		periode: map[string]PeriodeMaster{}, slip: map[string][]Slip{}}
}

func (s *MemStore) ListGaji() (map[string]Gaji, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]Gaji, len(s.gaji))
	for k, v := range s.gaji {
		out[k] = v
	}
	return out, nil
}

func (s *MemStore) SetGaji(g Gaji) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gaji[g.Karyawan] = g
	return nil
}

func (s *MemStore) ListTambahan(periode string) (map[string]Tambahan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]Tambahan, len(s.tambahan[periode]))
	for k, v := range s.tambahan[periode] {
		out[k] = v
	}
	return out, nil
}

func (s *MemStore) SetTambahan(periode string, t Tambahan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tambahan[periode] == nil {
		s.tambahan[periode] = map[string]Tambahan{}
	}
	s.tambahan[periode][t.Karyawan] = t
	return nil
}

func (s *MemStore) ListIzin() ([]Izin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Izin, 0, len(s.izin))
	for _, v := range s.izin {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kode > out[j].Kode })
	return out, nil
}

func (s *MemStore) CreateIzin(i Izin) (Izin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.izinSeq++
	i.Kode = fmt.Sprintf("IZN-%03d", s.izinSeq)
	i.Status = StatusDiajukan
	s.izin[i.Kode] = i
	return i, nil
}

func (s *MemStore) PutusIzin(kode, status, catatan, oleh string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i, ok := s.izin[kode]
	if !ok {
		return ErrNotFound
	}
	if i.Status != StatusDiajukan {
		return ErrSudahPutus
	}
	i.Status, i.Catatan, i.DiputusOleh = status, catatan, oleh
	s.izin[kode] = i
	return nil
}

func (s *MemStore) ListPerjadin() ([]Perjadin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Perjadin, 0, len(s.perjadin))
	for _, p := range s.perjadin {
		p.Bukti = append([]Bukti{}, s.bukti[p.Kode]...)
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kode > out[j].Kode })
	return out, nil
}

func (s *MemStore) CreatePerjadin(p Perjadin) (Perjadin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.perjadinSeq++
	p.Kode = fmt.Sprintf("PDJ-%03d", s.perjadinSeq)
	p.Status = StatusDiajukan
	s.perjadin[p.Kode] = p
	return p, nil
}

func (s *MemStore) PutusPerjadin(kode, status, catatan, oleh string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.perjadin[kode]
	if !ok {
		return ErrNotFound
	}
	if p.Status != StatusDiajukan {
		return ErrSudahPutus
	}
	p.Status, p.Catatan, p.DiputusOleh = status, catatan, oleh
	s.perjadin[kode] = p
	return nil
}

func (s *MemStore) AddBukti(perjadin string, b Bukti) (Bukti, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.perjadin[perjadin]; !ok {
		return Bukti{}, ErrNotFound
	}
	s.buktiSeq++
	b.ID = s.buktiSeq
	s.bukti[perjadin] = append(s.bukti[perjadin], Bukti{ID: b.ID, Nama: b.Nama, Jenis: b.Jenis})
	s.buktiData[b.ID] = b.Data
	return b, nil
}

func (s *MemStore) GetBukti(perjadin string, id int64) (Bukti, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range s.bukti[perjadin] {
		if b.ID == id {
			b.Data = s.buktiData[id]
			return b, nil
		}
	}
	return Bukti{}, ErrNotFound
}

func (s *MemStore) PemilikPerjadin(kode string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.perjadin[kode]
	if !ok {
		return "", ErrNotFound
	}
	return p.Karyawan, nil
}

func (s *MemStore) ListPeriodeMaster() ([]PeriodeMaster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]PeriodeMaster, 0, len(s.periode))
	for _, v := range s.periode {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Periode > out[j].Periode })
	return out, nil
}

func (s *MemStore) GetPeriodeMaster(periode string) (PeriodeMaster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.periode[periode]
	if !ok {
		return PeriodeMaster{}, ErrNotFound
	}
	return m, nil
}

func (s *MemStore) CreatePeriodeMaster(periode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.periode[periode]; ok {
		return ErrSudahAda
	}
	s.periode[periode] = PeriodeMaster{Periode: periode, Status: StatusPeriodeDraf}
	return nil
}

func (s *MemStore) SubmitPeriode(periode string, slips []Slip, tanggal string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.periode[periode]
	if !ok {
		return ErrNotFound
	}
	if m.Status == StatusPeriodeSubmit {
		return ErrPeriodeTerkunci
	}
	m.Status, m.TanggalSubmit = StatusPeriodeSubmit, tanggal
	s.periode[periode] = m
	s.slip[periode] = append([]Slip(nil), slips...)
	return nil
}

func (s *MemStore) ListSlip(periode string) ([]Slip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Slip(nil), s.slip[periode]...), nil
}
