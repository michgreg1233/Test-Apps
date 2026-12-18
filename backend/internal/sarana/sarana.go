// Package sarana mengelola Sarana Prasarana (menu SDM › Sarana Prasarana):
// jenis barang (mis. PRT Printer) dan unit fisiknya (PRT-001, PRT-002, …).
// Setiap unit punya QR unik yang mengarah ke halaman unit beserta lokasinya.
package sarana

import (
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Page: kunci akses menu (lihat auth/roles.go dan frontend/src/menu.js).
const Page = "sdm/sarana-prasarana"

// Entity: nama data di KelolaData role (lihat auth/roles.go).
const Entity = "sarana"

var (
	ErrNotFound     = errors.New("Data tidak ditemukan")
	ErrDuplikat     = errors.New("Kode barang sudah dipakai")
	ErrMasihDipakai = errors.New("Barang ini masih punya unit. Hapus unitnya dulu sebelum menghapus barang.")
)

// ErrInput: kesalahan isian (HTTP 400).
type ErrInput string

func (e ErrInput) Error() string { return string(e) }

// Barang adalah jenis barang. Jumlah dihitung dari jumlah unit fisiknya.
type Barang struct {
	Kode       string `json:"kode"`
	Nama       string `json:"nama"`
	Departemen string `json:"departemen"`
	Satuan     string `json:"satuan"`
	Jumlah     int    `json:"jumlah"`
}

// Unit adalah satu barang fisik dengan kode dan lokasinya sendiri.
type Unit struct {
	Kode   string `json:"kode"`
	Barang string `json:"barang"`
	Lokasi string `json:"lokasi"`
}

var kodeBarangRe = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{0,19}$`)

// ValidasiBarang merapikan dan memeriksa isian barang. Kode dibuat huruf besar.
func ValidasiBarang(b Barang) (Barang, error) {
	b.Kode = strings.ToUpper(strings.TrimSpace(b.Kode))
	b.Nama = strings.TrimSpace(b.Nama)
	b.Departemen = strings.TrimSpace(b.Departemen)
	b.Satuan = strings.TrimSpace(b.Satuan)
	switch {
	case !kodeBarangRe.MatchString(b.Kode):
		return b, ErrInput("Kode barang 1–20 karakter: huruf, angka, atau tanda hubung (mis. PRT)")
	case b.Nama == "":
		return b, ErrInput("Nama barang wajib diisi")
	case len(b.Nama) > 100:
		return b, ErrInput("Nama barang maksimal 100 karakter")
	case len(b.Departemen) > 100:
		return b, ErrInput("Departemen maksimal 100 karakter")
	case len(b.Satuan) > 30:
		return b, ErrInput("Satuan maksimal 30 karakter")
	}
	return b, nil
}

// ValidasiLokasi memeriksa deskripsi lokasi unit.
func ValidasiLokasi(s string) (string, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return s, ErrInput("Lokasi wajib diisi, mis. Lantai 2, ruang Sekretariatan, meja Sekretaris")
	case len(s) > 300:
		return s, ErrInput("Lokasi maksimal 300 karakter")
	}
	return s, nil
}

// kodeUnit: kode barang + nomor urut 3 digit + 8 karakter acak huruf besar/angka,
// mis. PRT-001-7K2MX9QA. Nomor urut tidak pernah dipakai ulang; kode acak dijamin unik
// lewat pengecekan di penyimpanan.
func kodeUnit(kodeBarang string, nomor int, acak string) string {
	return fmt.Sprintf("%s-%03d-%s", kodeBarang, nomor, acak)
}

const alfabetAcak = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// kodeAcak membuat n karakter acak (huruf besar dan angka) dengan crypto/rand.
func kodeAcak(n int) (string, error) {
	out := make([]byte, 0, n)
	buf := make([]byte, 1)
	for len(out) < n {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		// 252 = 36 × 7: nilai di atasnya dibuang agar peluang tiap karakter sama.
		if buf[0] >= 252 {
			continue
		}
		out = append(out, alfabetAcak[int(buf[0])%len(alfabetAcak)])
	}
	return string(out), nil
}

// maksFoto: batas ukuran data URL foto bukti (karakter). Foto dikecilkan di browser sebelum dikirim.
const maksFoto = 400_000

var prefixFoto = []string{"data:image/jpeg;base64,", "data:image/png;base64,", "data:image/webp;base64,"}

// ValidasiFoto memeriksa foto bukti: kosong (hapus) atau data URL gambar dengan ukuran wajar.
func ValidasiFoto(foto string) error {
	if foto == "" {
		return nil
	}
	if len(foto) > maksFoto {
		return ErrInput("Foto terlalu besar. Pilih foto lain.")
	}
	for _, p := range prefixFoto {
		if strings.HasPrefix(foto, p) && len(foto) > len(p) {
			return nil
		}
	}
	return ErrInput("Foto harus berformat JPG, PNG, atau WebP")
}
