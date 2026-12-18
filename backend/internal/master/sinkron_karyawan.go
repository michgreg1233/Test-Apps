package master

import (
	"errors"
	"fmt"
)

// SinkronKaryawan memastikan user ber-sub-role Karyawan juga tercatat di daftar karyawan
// (penempatan Pusat, status Aktif) dan akun login-nya terhubung ke data karyawan itu.
type SinkronKaryawan struct{ store Repo }

func NewSinkronKaryawan(store Repo) *SinkronKaryawan { return &SinkronKaryawan{store: store} }

// PastikanKaryawan tidak membuat data ganda: bila akun sudah terhubung ke karyawan, tidak ada yang dibuat.
func (s *SinkronKaryawan) PastikanKaryawan(username, nama string) error {
	_, err := s.store.KaryawanByUsername(username)
	if err == nil {
		return nil
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	row, err := s.store.Create("karyawan", map[string]string{"nama": nama})
	if err != nil {
		return err
	}
	kode := fmt.Sprint(row["kode"])
	if err := s.store.SetAkun(kode, username); err != nil {
		_ = s.store.Delete("karyawan", kode) // jangan sampai ada karyawan tanpa akun yang benar
		return err
	}
	return nil
}
