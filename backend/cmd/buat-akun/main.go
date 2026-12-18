// Command buat-akun membuat akun login untuk karyawan Pusat yang aktif dan belum punya akun.
// Dijalankan manual, bukan dari website. Aturannya sama dengan tombol akun di Data Karyawan.
//
//	Cek saja (tanpa menulis):      go run ./cmd/buat-akun
//	Simpan ke database:            set DATABASE_URL=... lalu go run ./cmd/buat-akun -simpan
//	Pakai kata sandi tertentu:     ... -simpan -password "kata sandi"
//	Ganti kata sandi akun lama:    ... -reset-password -password "kata sandi" -simpan
//
// Role diambil dari jabatan tiap karyawan; nama role sama dengan jabatannya (lihat peranJabatan).
// -role mengganti role semua akun baru. Role Asisten Direktur (ASDIR) tidak bisa dibuat di sini;
// atur lewat website oleh Asisten Direktur atau Administrator.
// Username: -username kode (default, mis. kry-001) atau -username nip (NIP huruf kecil).
// Kata sandi tanpa -password dibuat acak dan dicetak sekali. Kata sandi tidak ditulis ke berkas mana pun.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
	"github.com/koperasi-cempaka/backend/internal/master"
)

const panjangPassword = 12

// peranUntuk memetakan jabatan ke kode role (lihat master.PeranUntukJabatan).
func peranUntuk(jabatan string) (string, bool) { return master.PeranUntukJabatan(jabatan) }

func main() {
	roleTetap := flag.String("role", "", "kode role untuk semua akun baru (opsional; tanpa ini role mengikuti jabatan)")
	pakai := flag.String("username", "kode", "username diambil dari: kode atau nip")
	kataSandi := flag.String("password", "", "kata sandi untuk akun yang dibuat atau direset (min 8 karakter). Kosong = dibuat acak (akun baru)")
	reset := flag.Bool("reset-password", false, "ganti kata sandi karyawan yang SUDAH punya akun (wajib -password)")
	simpan := flag.Bool("simpan", false, "tulis ke database (DATABASE_URL). Tanpa flag ini hanya dicek")
	flag.Parse()

	if *roleTetap != "" {
		if r, ok := auth.RoleByKode(*roleTetap); !ok {
			fail(2, "Role %q tidak dikenal.", *roleTetap)
		} else if r.Kode == auth.RoleAdmin {
			fail(2, "Role Asisten Direktur tidak bisa dibuat lewat perintah ini. Buat lewat website oleh Asisten Direktur.")
		}
	}
	if *pakai != "kode" && *pakai != "nip" {
		fail(2, "-username harus kode atau nip.")
	}
	if *kataSandi != "" && len(*kataSandi) < 8 {
		fail(2, "-password minimal 8 karakter.")
	}
	if *reset && *kataSandi == "" {
		fail(2, "-reset-password butuh -password.")
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fail(1, "DATABASE_URL belum diisi. Tidak ada yang dibuat.")
	}
	pool, err := db.Open(url)
	if err != nil {
		fail(1, "Gagal terhubung ke database: %v", err)
	}
	defer pool.Close()
	store := master.NewPGStore(pool)
	users := auth.NewPGUsers(pool)

	rows, err := store.List("karyawan")
	if err != nil {
		fail(1, "Gagal membaca data karyawan: %v", err)
	}
	if *reset {
		resetPassword(rows, users, *kataSandi, *simpan)
		return
	}

	var calon []master.Row
	for _, r := range rows {
		if r["penempatan"] != master.PenempatanPusat || r["status"] != "Aktif" {
			continue
		}
		if _, punya := r["username"]; punya {
			continue
		}
		calon = append(calon, r)
	}
	if len(calon) == 0 {
		fmt.Println("Tidak ada karyawan Pusat yang aktif dan belum punya akun.")
		return
	}

	// Cek semua baris dulu. Kalau ada yang belum bisa dibuatkan akun, tidak ada yang dibuat.
	type rencana struct{ kode, nama, username, role string }
	var daftar []rencana
	gagal := 0
	for _, r := range calon {
		kode := fmt.Sprint(r["kode"])
		nama := fmt.Sprint(r["nama"])
		role := *roleTetap
		if role == "" {
			jabatan, _ := r["jabatan"].(string)
			var ok bool
			if role, ok = peranUntuk(jabatan); !ok {
				gagal++
				fmt.Fprintf(os.Stderr, "%s %s (jabatan %q): belum ada role untuk jabatan ini\n", kode, nama, jabatan)
				continue
			}
		}
		u := strings.ToLower(kode)
		if *pakai == "nip" {
			nip, _ := r["nip"].(string)
			if strings.TrimSpace(nip) == "" {
				gagal++
				fmt.Fprintf(os.Stderr, "%s %s: belum punya NIP. Isi NIP dulu, atau pakai -username kode.\n", kode, nama)
				continue
			}
			u = strings.ToLower(strings.TrimSpace(nip))
		}
		daftar = append(daftar, rencana{kode, nama, u, role})
	}
	if gagal > 0 {
		fail(1, "%d karyawan belum bisa dibuatkan akun. Tidak ada yang dibuat. Lengkapi aturan atau data itu lalu jalankan lagi.", gagal)
	}

	fmt.Printf("%d akun akan dibuat:\n", len(daftar))
	for _, d := range daftar {
		fmt.Printf("  %s  %s  -> username %s, role %s\n", d.kode, d.nama, d.username, d.role)
	}
	if !*simpan {
		fmt.Println("Mode cek saja: belum ada akun yang dibuat. Tambahkan -simpan untuk membuat akun di database.")
		return
	}

	dibuat := 0
	for _, d := range daftar {
		pw, dicetak := *kataSandi, false
		if pw == "" {
			acak, err := master.PasswordAcak(panjangPassword)
			if err != nil {
				fail(1, "Gagal membuat kata sandi acak: %v. %d akun sudah dibuat sebelum ini.", err, dibuat)
			}
			pw, dicetak = acak, true
		}
		if _, err := master.BuatAkunKaryawan(store, users, d.kode, d.username, pw, d.role, false); err != nil {
			fail(1, "Akun untuk %s (%s) gagal dibuat: %v. %d akun sudah dibuat sebelum ini; perbaiki baris itu lalu jalankan lagi.", d.kode, d.nama, err, dibuat)
		}
		dibuat++
		// Kata sandi acak dicetak langsung setelah setiap akun berhasil, supaya tidak hilang bila perintah berhenti di tengah.
		if dicetak {
			fmt.Printf("dibuat: %s  %s  username: %s  role: %s  kata sandi: %s\n", d.kode, d.nama, d.username, d.role, pw)
		} else {
			fmt.Printf("dibuat: %s  %s  username: %s  role: %s  kata sandi: sesuai -password\n", d.kode, d.nama, d.username, d.role)
		}
	}
	fmt.Printf("Selesai. %d akun dibuat.\n", dibuat)
	if dicetak := *kataSandi == ""; dicetak {
		fmt.Println("Catat kata sandi di atas sekarang; kata sandi tidak bisa dilihat lagi.")
	}
}

// resetPassword mengganti kata sandi semua karyawan yang sudah punya akun. Nama dan role akun tidak berubah.
func resetPassword(rows []master.Row, users auth.Users, pw string, simpan bool) {
	var punya []master.Row
	for _, r := range rows {
		if u, ok := r["username"].(string); ok && u != "" {
			punya = append(punya, r)
		}
	}
	if len(punya) == 0 {
		fmt.Println("Tidak ada karyawan yang sudah punya akun.")
		return
	}
	fmt.Printf("%d akun karyawan akan diganti kata sandinya:\n", len(punya))
	for _, r := range punya {
		fmt.Printf("  %v  %v  -> username %v\n", r["kode"], r["nama"], r["username"])
	}
	if !simpan {
		fmt.Println("Mode cek saja: belum ada kata sandi yang diganti. Tambahkan -simpan untuk menyimpan.")
		return
	}
	for _, r := range punya {
		u := fmt.Sprint(r["username"])
		akun, err := users.Get(u)
		if err != nil {
			fail(1, "Akun %s tidak bisa dibaca: %v. Tidak ada kata sandi yang diganti setelah ini.", u, err)
		}
		if err := users.Update(u, akun.Name, akun.Role, pw); err != nil {
			fail(1, "Kata sandi %s gagal diganti: %v", u, err)
		}
		fmt.Printf("diganti: %s  username: %s\n", r["kode"], u)
	}
	fmt.Printf("Selesai. %d kata sandi diganti.\n", len(punya))
}

func fail(code int, format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(code)
}
