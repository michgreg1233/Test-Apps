package master

// CekBarisKaryawan memeriksa satu baris impor karyawan dengan aturan yang sama seperti tambah data di aplikasi.
// Tidak menulis ke database. Pengecekan referensi (unit pelayanan) dilakukan saat data disimpan.
func CekBarisKaryawan(in map[string]string) error {
	_, _, err := validate("karyawan", in)
	return err
}
