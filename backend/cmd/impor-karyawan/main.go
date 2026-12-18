// Command impor-karyawan mengimpor data karyawan dari file CSV. Dijalankan manual, bukan dari website.
//
//	Cek saja (tanpa database):  go run ./cmd/impor-karyawan -file karyawan.csv
//	Simpan ke database:         set DATABASE_URL=... lalu go run ./cmd/impor-karyawan -file karyawan.csv -simpan
//
// Kolom CSV: nama,nip,jabatan,divisi,penempatan,status_kerja,unit,tanggal_masuk,telepon,no_rekening,status
// Pemisah boleh koma atau titik koma. Tanggal boleh dd/mm/yyyy atau yyyy-mm-dd.
// Kode karyawan (KRY-xxx) dibuat otomatis. Akun login tidak dibuat di sini.
package main

import (
	"bytes"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/db"
	"github.com/koperasi-cempaka/backend/internal/master"
)

var kolomWajib = []string{"nama"}

var tanggalDMY = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{4})$`)

var kolomDikenal = map[string]bool{
	"nama": true, "nip": true, "jabatan": true, "divisi": true, "penempatan": true, "status_kerja": true,
	"unit": true, "tanggal_masuk": true, "telepon": true, "no_rekening": true, "status": true,
}

func main() {
	file := flag.String("file", "", "berkas CSV karyawan")
	simpan := flag.Bool("simpan", false, "tulis ke database (DATABASE_URL). Tanpa flag ini hanya dicek")
	flag.Parse()
	if *file == "" {
		fmt.Fprintln(os.Stderr, "Isi -file dengan berkas CSV.")
		os.Exit(2)
	}
	baris, err := bacaCSV(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal membaca CSV:", err)
		os.Exit(1)
	}

	// Cek semua baris dulu. Kalau ada yang salah, tidak ada yang ditulis.
	gagal := 0
	for _, b := range baris {
		if err := master.CekBarisKaryawan(b.isi); err != nil {
			gagal++
			fmt.Fprintf(os.Stderr, "baris %d (%s): %v\n", b.nomor, b.isi["nama"], err)
		}
	}
	if gagal > 0 {
		fmt.Fprintf(os.Stderr, "%d dari %d baris belum valid. Tidak ada yang disimpan. Perbaiki CSV lalu jalankan lagi.\n", gagal, len(baris))
		os.Exit(1)
	}
	fmt.Printf("%d baris valid.\n", len(baris))
	if !*simpan {
		fmt.Println("Mode cek saja: belum ada yang disimpan. Tambahkan -simpan untuk menulis ke database.")
		return
	}

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL belum diisi. Tidak ada yang disimpan.")
		os.Exit(1)
	}
	pool, err := db.Open(url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal terhubung ke database:", err)
		os.Exit(1)
	}
	defer pool.Close()
	store := master.NewPGStore(pool)

	for n, b := range baris {
		row, err := store.Create("karyawan", b.isi)
		if err != nil {
			// Setiap baris disimpan dalam transaksinya sendiri, jadi baris sebelumnya sudah tersimpan.
			fmt.Fprintf(os.Stderr, "baris %d (%s) gagal disimpan: %v\n", b.nomor, b.isi["nama"], err)
			fmt.Fprintf(os.Stderr, "%d baris sudah tersimpan sebelum ini. Perbaiki baris tersebut lalu impor sisanya.\n", n)
			os.Exit(1)
		}
		fmt.Printf("tersimpan: %v (%s)\n", row["kode"], b.isi["nama"])
	}
	fmt.Printf("Selesai. %d karyawan tersimpan.\n", len(baris))
}

type barisCSV struct {
	nomor int
	isi   map[string]string
}

func bacaCSV(path string) ([]barisCSV, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF")) // BOM dari Excel
	// Pemisah kolom: koma, atau titik koma (format Excel berbahasa Indonesia). Dipilih dari baris header.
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
	for i, h := range header {
		kolom[i] = strings.ToLower(strings.TrimSpace(h))
		if !kolomDikenal[kolom[i]] {
			return nil, fmt.Errorf("kolom %q tidak dikenal", h)
		}
	}
	for _, w := range kolomWajib {
		ada := false
		for _, k := range kolom {
			if k == w {
				ada = true
			}
		}
		if !ada {
			return nil, fmt.Errorf("kolom %q wajib ada", w)
		}
	}
	var out []barisCSV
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
		if len(rec) != len(kolom) {
			return nil, fmt.Errorf("baris %d: jumlah kolom %d, seharusnya %d", nomor, len(rec), len(kolom))
		}
		isi := map[string]string{}
		for i, v := range rec {
			isi[kolom[i]] = strings.TrimSpace(v)
		}
		// Tanggal dd/mm/yyyy (format Indonesia) diubah ke yyyy-mm-dd yang dipakai aplikasi.
		if t, ada := isi["tanggal_masuk"]; ada {
			if m := tanggalDMY.FindStringSubmatch(t); m != nil {
				isi["tanggal_masuk"] = fmt.Sprintf("%s-%02s-%02s", m[3], m[2], m[1])
			}
		}
		if strings.TrimSpace(strings.Join(rec, "")) == "" {
			continue // baris kosong
		}
		out = append(out, barisCSV{nomor: nomor, isi: isi})
	}
	return out, nil
}
