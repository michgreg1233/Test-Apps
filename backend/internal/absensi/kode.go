package absensi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// KodeAbsen adalah kode IMS atau IPC dari Admin SDM untuk satu sel absen.
// Cek In (slot "masuk") menjadi IMS, Cek Out (slot "pulang") menjadi IPC.
type KodeAbsen struct {
	Karyawan string `json:"karyawan"`
	Tanggal  string `json:"tanggal"`
	Slot     string `json:"slot"`
	Kode     string `json:"kode"`
}

// ErrKodeTidakAda: kode untuk karyawan, tanggal, dan slot itu tidak ada (HTTP 404).
var ErrKodeTidakAda = errors.New("Kode IMS/IPC tidak ditemukan")

// KodeStore dipisah dari Store agar implementasi Store yang sudah ada tidak perlu berubah.
type KodeStore interface {
	KodeList(dari, sampai string) ([]KodeAbsen, error)
	KodeSimpan(k KodeAbsen) error // mengganti kode lama pada karyawan, tanggal, dan slot yang sama
	KodeHapus(karyawan, tanggal, slot string) error
}

// KodeUntukSlot: Cek In → IMS, Cek Out → IPC.
func KodeUntukSlot(slot string) (string, error) {
	switch slot {
	case "masuk":
		return "IMS", nil
	case "pulang":
		return "IPC", nil
	}
	return "", ErrInput("Pilih Cek In atau Cek Out")
}

// ValidasiKodeAbsen memeriksa isian dan mengisi kode sesuai slot.
func ValidasiKodeAbsen(karyawan, tanggal, slot string) (KodeAbsen, error) {
	if strings.TrimSpace(karyawan) == "" {
		return KodeAbsen{}, ErrInput("Karyawan wajib dipilih")
	}
	if _, err := time.Parse("2006-01-02", tanggal); err != nil {
		return KodeAbsen{}, ErrInput("Tanggal tidak valid")
	}
	kode, err := KodeUntukSlot(slot)
	if err != nil {
		return KodeAbsen{}, err
	}
	return KodeAbsen{Karyawan: karyawan, Tanggal: tanggal, Slot: slot, Kode: kode}, nil
}

func kodeKey(karyawan, tanggal, slot string) string { return karyawan + "|" + tanggal + "|" + slot }

func (s *MemStore) KodeList(dari, sampai string) ([]KodeAbsen, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []KodeAbsen
	for _, k := range s.kodeAbsen {
		if k.Tanggal >= dari && k.Tanggal <= sampai {
			out = append(out, k)
		}
	}
	return out, nil
}

func (s *MemStore) KodeSimpan(k KodeAbsen) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.kodeAbsen == nil {
		s.kodeAbsen = map[string]KodeAbsen{}
	}
	s.kodeAbsen[kodeKey(k.Karyawan, k.Tanggal, k.Slot)] = k
	return nil
}

func (s *MemStore) KodeHapus(karyawan, tanggal, slot string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := kodeKey(karyawan, tanggal, slot)
	if _, ok := s.kodeAbsen[k]; !ok {
		return ErrKodeTidakAda
	}
	delete(s.kodeAbsen, k)
	return nil
}

// KodeList: GET /api/absensi/kode?dari=&sampai= (Admin SDM / Manajer SDM).
func (h *Handler) KodeList(w http.ResponseWriter, r *http.Request) {
	if !h.kelola(w, r) {
		return
	}
	ks, ok := h.store.(KodeStore)
	if !ok {
		writeErr(w, errors.New("penyimpanan kode absensi belum tersedia"))
		return
	}
	dari, sampai := r.URL.Query().Get("dari"), r.URL.Query().Get("sampai")
	if _, err := time.Parse("2006-01-02", dari); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tanggal awal tidak valid"})
		return
	}
	if _, err := time.Parse("2006-01-02", sampai); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tanggal akhir tidak valid"})
		return
	}
	list, err := ks.KodeList(dari, sampai)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": list})
}

// KodeSimpan: POST /api/absensi/kode {karyawan, tanggal, slot} → kode IMS atau IPC sesuai slot.
func (h *Handler) KodeSimpan(w http.ResponseWriter, r *http.Request) {
	if !h.kelola(w, r) {
		return
	}
	ks, ok := h.store.(KodeStore)
	if !ok {
		writeErr(w, errors.New("penyimpanan kode absensi belum tersedia"))
		return
	}
	var in struct {
		Karyawan string `json:"karyawan"`
		Tanggal  string `json:"tanggal"`
		Slot     string `json:"slot"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	k, err := ValidasiKodeAbsen(strings.TrimSpace(in.Karyawan), in.Tanggal, in.Slot)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := ks.KodeSimpan(k); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, k)
}

// KodeHapus: DELETE /api/absensi/kode?karyawan=&tanggal=&slot= (Admin SDM / Manajer SDM).
func (h *Handler) KodeHapus(w http.ResponseWriter, r *http.Request) {
	if !h.kelola(w, r) {
		return
	}
	ks, ok := h.store.(KodeStore)
	if !ok {
		writeErr(w, errors.New("penyimpanan kode absensi belum tersedia"))
		return
	}
	q := r.URL.Query()
	if err := ks.KodeHapus(q.Get("karyawan"), q.Get("tanggal"), q.Get("slot")); err != nil {
		if errors.Is(err, ErrKodeTidakAda) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
