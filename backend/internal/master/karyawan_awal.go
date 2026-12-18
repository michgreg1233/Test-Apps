package master

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Impor karyawan otomatis saat backend dijalankan. Hanya jalan bila tabel karyawan masih kosong,
// jadi dijalankan sekali. Aturan isian sama dengan cmd/impor-karyawan.

var tanggalDMYAwal = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{4})$`)

var kolomKaryawanAwal = map[string]bool{
	"nama": true, "nip": true, "jabatan": true, "divisi": true, "penempatan": true, "status_kerja": true,
	"unit": true, "tanggal_masuk": true, "telepon": true, "no_rekening": true, "status": true,
}

// BarisKaryawanCSV: satu baris CSV beserta nomor barisnya (untuk pesan kesalahan).
type BarisKaryawanCSV struct {
	Nomor int
	Isi   map[string]string
}

// BacaCSVKaryawan membaca berkas CSV karyawan (koma atau titik koma, BOM dari Excel diabaikan, tanggal dd/mm/yyyy).
func BacaCSVKaryawan(path string) ([]BarisKaryawanCSV, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
	pemisah := ','
	if baris1, _, _ := strings.Cut(string(data), "\n"); strings.Count(baris1, ";") > strings.Count(baris1, ",") {
		pemisah = ';'
	}
	r := csv.NewReader(strings.NewReader(string(data)))
	r.Comma = pemisah
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("header tidak terbaca: %w", err)
	}
	kolom := make([]string, len(header))
	ada := map[string]bool{}
	for i, h := range header {
		kolom[i] = strings.ToLower(strings.TrimSpace(h))
		if !kolomKaryawanAwal[kolom[i]] {
			return nil, fmt.Errorf("kolom %q tidak dikenal", h)
		}
		ada[kolom[i]] = true
	}
	if !ada["nama"] {
		return nil, fmt.Errorf("kolom %q wajib ada", "nama")
	}
	var out []BarisKaryawanCSV
	nomor := 1
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		nomor++
		if err != nil {
			return nil, fmt.Errorf("baris %d: %w", nomor, err)
		}
		if strings.TrimSpace(strings.Join(rec, "")) == "" {
			continue // baris kosong
		}
		if len(rec) != len(kolom) {
			return nil, fmt.Errorf("baris %d: jumlah kolom %d, seharusnya %d", nomor, len(rec), len(kolom))
		}
		isi := map[string]string{}
		for i, v := range rec {
			isi[kolom[i]] = strings.TrimSpace(v)
		}
		if t, ok := isi["tanggal_masuk"]; ok {
			if m := tanggalDMYAwal.FindStringSubmatch(t); m != nil {
				isi["tanggal_masuk"] = fmt.Sprintf("%s-%02s-%02s", m[3], m[2], m[1])
			}
		}
		out = append(out, BarisKaryawanCSV{Nomor: nomor, Isi: isi})
	}
	return out, nil
}

// PeranJabatan: jabatan karyawan (huruf kecil, spasi dirapikan) → kode role. Nama role sama dengan jabatannya.
var PeranJabatan = map[string]string{
	"manager bisnis":           "MANAGER_BISNIS",
	"admin bisnis":             "ADMIN_BISNIS",
	"admin coll & bisnis":      "ADMIN_COLL_BISNIS",
	"manager keuangan":         "MANAGER_KEUANGAN",
	"admin keuangan":           "ADMIN_KEUANGAN",
	"admin koperasi":           "ADMIN_KOPERASI",
	"manager internal control": "MANAGER_INTERNAL_CONTROL",
	"admin internal control":   "ADMIN_INTERNAL_CONTROL",
	"manager audit internal":   "MANAGER_AUDIT_INTERNAL",
	"admin audit internal":     "ADMIN_AUDIT_INTERNAL",
	"spv operasional":          "SPV_OPERASIONAL",
	"kadept.collection":        "KADEPT_COLLECTION",
	"collection- operasional":  "COLLECTION_OPERASIONAL",
	"admin operasional":        "ADMIN_OPERASIONAL",
	"manager sdm & sarana":     "MANAGER_SDM_SARANA",
	"admin sdm & sarana":       "ADMIN_SDM_SARANA",
	"admin sarana":             "ADMIN_SARANA",
	"staff sarana":             "STAFF_SARANA",
	"it":                       "IT",
	"sekretariatan":            "SEKRETARIATAN",
}

// PeranUntukJabatan mengembalikan kode role untuk jabatan. ok = false bila jabatan belum punya role.
func PeranUntukJabatan(jabatan string) (string, bool) {
	kode, ok := PeranJabatan[strings.Join(strings.Fields(strings.ToLower(jabatan)), " ")]
	return kode, ok
}

// ImporKaryawanAwal mengimpor karyawan dari CSV bila tabel karyawan masih kosong, lalu membuat akun
// untuk karyawan Pusat yang aktif (role dari jabatan, kata sandi dari password). Mengembalikan jumlah karyawan yang dimasukkan.
// Semua baris dicek dulu; kalau ada yang tidak valid, tidak ada yang disimpan.
// khusus: kode karyawan → kode role yang dipaksa (mis. KRY-028 → ASDIR). Hanya untuk karyawan yang dibuatkan akun di sini.
func ImporKaryawanAwal(store Repo, users auth.Users, csvPath, password string, khusus map[string]string) (int, error) {
	existing, err := store.List("karyawan")
	if err != nil {
		return 0, err
	}
	if len(existing) > 0 {
		return 0, nil // sudah ada karyawan: impor awal tidak dijalankan lagi
	}
	baris, err := BacaCSVKaryawan(csvPath)
	if err != nil {
		return 0, fmt.Errorf("membaca %s: %w", csvPath, err)
	}
	gagal := 0
	for _, b := range baris {
		if err := CekBarisKaryawan(b.Isi); err != nil {
			gagal++
			log.Printf("impor karyawan awal, baris %d (%s): %v", b.Nomor, b.Isi["nama"], err)
		}
	}
	if gagal > 0 {
		return 0, fmt.Errorf("%d dari %d baris tidak valid; tidak ada yang disimpan", gagal, len(baris))
	}
	var dibuat []Row
	for _, b := range baris {
		row, err := store.Create("karyawan", b.Isi)
		if err != nil {
			return len(dibuat), fmt.Errorf("baris %d (%s) gagal disimpan: %w; %d karyawan sudah tersimpan", b.Nomor, b.Isi["nama"], err, len(dibuat))
		}
		dibuat = append(dibuat, row)
	}
	if password == "" {
		log.Printf("impor karyawan awal: KARYAWAN_AWAL_PASSWORD kosong, akun login tidak dibuat")
		return len(dibuat), nil
	}
	for _, row := range dibuat {
		if row["penempatan"] != PenempatanPusat || row["status"] != "Aktif" {
			continue
		}
		kode := fmt.Sprint(row["kode"])
		jabatan := fmt.Sprint(row["jabatan"])
		role, ok := PeranUntukJabatan(jabatan)
		bolehAdmin := false
		if r, dipaksa := khusus[kode]; dipaksa {
			role, ok, bolehAdmin = r, true, true // role khusus dari KARYAWAN_ROLE_KHUSUS, boleh Asisten Direktur
		}
		if !ok {
			log.Printf("impor karyawan awal: %s (%s) tidak dibuatkan akun, jabatan %q belum punya role", kode, row["nama"], jabatan)
			continue
		}
		if _, err := BuatAkunKaryawan(store, users, kode, strings.ToLower(kode), password, role, bolehAdmin); err != nil {
			log.Printf("impor karyawan awal: akun %s gagal dibuat: %v", kode, err)
		}
	}
	return len(dibuat), nil
}

// ParseRoleKhusus membaca "KRY-028:ASDIR,KRY-029:ASDIR" menjadi peta kode karyawan → kode role.
// Kode role harus dikenal. Kosong = tidak ada.
func ParseRoleKhusus(teks string) (map[string]string, error) {
	out := map[string]string{}
	for _, bagian := range strings.Split(teks, ",") {
		bagian = strings.TrimSpace(bagian)
		if bagian == "" {
			continue
		}
		kode, role, ok := strings.Cut(bagian, ":")
		kode, role = strings.ToUpper(strings.TrimSpace(kode)), strings.ToUpper(strings.TrimSpace(role))
		if !ok || kode == "" || role == "" {
			return nil, fmt.Errorf("KARYAWAN_ROLE_KHUSUS: %q harus berbentuk KODE:ROLE", bagian)
		}
		if _, ada := auth.RoleByKode(role); !ada {
			return nil, fmt.Errorf("KARYAWAN_ROLE_KHUSUS: role %q tidak dikenal", role)
		}
		out[kode] = role
	}
	return out, nil
}
