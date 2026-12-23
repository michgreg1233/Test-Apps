package master

import (
	"fmt"
	"log"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// DataAccountOfficerAwal: data Account Officer awal, diisi oleh kode saat server mulai.
// Belum diisi: isi kolom nama, cabang (kode unit_pelayanan yang sudah ada, dipisah koma bila lebih dari satu), telepon, dan status setelah Mich mengirim datanya.
// Kode AO (AO-001, ...) dibuat otomatis oleh Create.
var DataAccountOfficerAwal = []map[string]string{}

// SeedAccountOfficerAwal mengisi Account Officer dari DataAccountOfficerAwal, hanya bila tabelnya masih kosong.
// Mengembalikan jumlah AO yang dibuat. Bila tabel sudah berisi, tidak ada yang ditulis.
// Baris dengan nama atau unit kosong dilewati dan dicatat di log.
func SeedAccountOfficerAwal(store Repo) (int, error) {
	existing, err := store.List("account-officer")
	if err != nil {
		return 0, err
	}
	if len(existing) > 0 {
		return 0, nil
	}
	dibuat := 0
	for i, isi := range DataAccountOfficerAwal {
		if isi["nama"] == "" || isi["cabang"] == "" {
			log.Printf("seed account officer: baris %d dilewati, nama atau cabang kosong", i+1)
			continue
		}
		if _, err := store.Create("account-officer", isi); err != nil {
			return dibuat, fmt.Errorf("account officer %q: %w", isi["nama"], err)
		}
		dibuat++
	}
	return dibuat, nil
}

// UserAwal: satu akun login awal. Password diisi dari luar kode (tidak ditulis mentah di sini).
type UserAwal struct {
	Username, Nama, Role, Password string
}

// DataUserAwal: akun login awal, diisi oleh kode saat server mulai. Belum diisi: isi setelah Mich mengirim datanya.
// Password tidak boleh ditulis mentah di kode; cara pengisiannya ditentukan Mich.
var DataUserAwal = []UserAwal{}

// SeedUserAwal membuat akun dari data yang diberikan. Entri dilewati (dan dicatat di log) bila:
// Password kosong, role tidak dikenal, atau username sudah ada. Akun yang sudah ada tidak diubah.
func SeedUserAwal(users auth.Users, data []UserAwal) (int, error) {
	dibuat := 0
	for _, u := range data {
		if u.Password == "" {
			log.Printf("seed user: %s dilewati, kata sandi kosong", u.Username)
			continue
		}
		if _, ok := auth.RoleByKode(u.Role); !ok {
			log.Printf("seed user: %s dilewati, role %q tidak dikenal", u.Username, u.Role)
			continue
		}
		if _, err := users.Get(u.Username); err == nil {
			log.Printf("seed user: %s dilewati, username sudah ada", u.Username)
			continue
		}
		if err := users.Create(u.Username, u.Password, u.Nama, u.Role); err != nil {
			return dibuat, fmt.Errorf("user %s: %w", u.Username, err)
		}
		dibuat++
	}
	return dibuat, nil
}
