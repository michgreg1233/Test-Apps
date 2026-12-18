package master

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// BuatAkunKaryawan membuat akun login untuk karyawan Pusat yang aktif dan belum punya akun,
// lalu menghubungkannya ke data karyawan. Dipakai jalur manual (POST /api/master/karyawan/{kode}/akun)
// dan jalur otomatis (cmd/buat-akun), jadi aturannya sama.
// Pemeriksaan hak akses pengguna dilakukan pemanggil; bolehAdmin menandai apakah role Administrator boleh diberikan.
func BuatAkunKaryawan(store Repo, users auth.Users, kode, username, password, role string, bolehAdmin bool) (Row, error) {
	if len(password) < 8 {
		return nil, InputError("Kata sandi minimal 8 karakter")
	}
	r, ok := auth.RoleByKode(role)
	if !ok {
		return nil, InputError("Role tidak dikenal")
	}
	if r.Kode == auth.RoleAdmin && !bolehAdmin {
		return nil, InputError("Role Asisten Direktur hanya bisa diberikan oleh Asisten Direktur")
	}
	kode = strings.ToUpper(strings.TrimSpace(kode))
	k, err := store.Karyawan(kode)
	if err != nil {
		return nil, err
	}
	if k["penempatan"] != PenempatanPusat {
		return nil, InputError("Akun login hanya untuk karyawan Koperasi CBD Pusat")
	}
	if k["status"] != "Aktif" {
		return nil, InputError("Akun hanya bisa dibuat untuk karyawan yang berstatus Aktif")
	}
	if _, punya := k["username"]; punya {
		return nil, ConflictError("Karyawan ini sudah punya akun login")
	}
	nama, _ := k["nama"].(string)
	if err := users.Create(username, password, nama, r.Kode); err != nil {
		return nil, akunErr(err)
	}
	created, err := users.Get(strings.ToLower(strings.TrimSpace(username)))
	if err != nil {
		return nil, akunErr(err)
	}
	// Karyawan pusat yang punya akun wajib absen: akun otomatis mendapat sub-role Karyawan.
	if err := users.SetSubRole(created.Username, auth.SubRoleKaryawan); err != nil {
		_ = users.Delete(created.Username)
		return nil, akunErr(err)
	}
	if err := store.SetAkun(kode, created.Username); err != nil {
		_ = users.Delete(created.Username) // jangan sampai ada akun tanpa karyawan
		return nil, err
	}
	row, err := store.Karyawan(kode)
	if err != nil {
		return nil, err
	}
	row["akun_role"], row["akun_role_nama"] = r.Kode, r.Nama
	row["akun"] = created.Username + " (" + r.Nama + ")"
	return row, nil
}

// akunErr menerjemahkan kesalahan dari paket auth ke kesalahan yang dikenali writeErr (HTTP 400/409).
func akunErr(err error) error {
	var ie auth.InputError
	if errors.As(err, &ie) {
		return InputError(ie.Error())
	}
	if errors.Is(err, auth.ErrUserExists) {
		return ConflictError(auth.ErrUserExists.Error())
	}
	return err
}

// alfabetPassword sengaja tanpa karakter yang mudah tertukar (0/O, 1/l/I).
const alfabetPassword = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ23456789"

// PasswordAcak membuat kata sandi acak dengan crypto/rand.
func PasswordAcak(panjang int) (string, error) {
	out := make([]byte, panjang)
	batas := big.NewInt(int64(len(alfabetPassword)))
	for i := range out {
		n, err := rand.Int(rand.Reader, batas)
		if err != nil {
			return "", err
		}
		out[i] = alfabetPassword[n.Int64()]
	}
	return string(out), nil
}
