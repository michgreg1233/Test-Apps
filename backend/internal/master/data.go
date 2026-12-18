// Package master menyediakan data master untuk submenu Profile.
//
// CATATAN: data di sini adalah DATA CONTOH awal agar tabel bisa ditampilkan.
// Daftar user dan role tidak di sini (lihat package auth). Tambah/hapus data
// lewat aplikasi disimpan di memori (lihat store.go) dan hilang saat server
// dimulai ulang. Ganti dengan database setelah struktur tabel disepakati.
package master

type Row = map[string]any

// Daftar Bank: satu baris = satu bank, dengan produk yang tersedia beserta batas usia/tenornya.
var bank = []Row{
	{"kode": "BNK-001", "nama_bank": "Bank Contoh Sejahtera", "usia_lunas_bank": 85,
		"produk":            []Produk{{"Reguler", 40, 75, 180, 21, 9.5, 3.2, 0}, {"Platinum", 70, 85, 120, 21, 10.5, 3.2, 0}},
		"maks_plafon":       350000000,
		"simpanan_koperasi": 100000, "admin": 1.5, "provisi": 1, "provisi_asabri": 0.5, "keanggotaan_koperasi": 50000,
		"pembukaan_rekening": 100000, "tatalaksana": 250000, "flagging": 75000,
		"mutasi": 150000, "bop": 2, "fee_pencairan": 1, "fee_korwil": 50000,
		"fee": 0.5, "display": 25000, "kantor_bayar": []string{"POS", "BRI"}, "pemasaran": "Tim Pemasaran Pusat", "limit_bank": 5000000000},
	{"kode": "BNK-002", "nama_bank": "Bank Contoh Nusantara", "usia_lunas_bank": 85,
		"produk":            []Produk{{"Reguler", 40, 75, 168, 21, 9, 4.5, 0}, {"Platinum", 70, 85, 120, 21, 11, 4.5, 0}, {"Plus", 80, 85, 60, 21, 11, 4.5, 0}, {"Yatim", 10, 17, 84, 21, 11, 4.5, 0}},
		"maks_plafon":       250000000,
		"simpanan_koperasi": 100000, "admin": 2, "provisi": 1, "provisi_asabri": 0.5, "keanggotaan_koperasi": 50000,
		"pembukaan_rekening": 100000, "tatalaksana": 250000, "flagging": 75000,
		"mutasi": 150000, "bop": 2.5, "fee_pencairan": 1, "fee_korwil": 50000,
		"fee": 0.5, "display": 25000, "kantor_bayar": []string{"POS", "MANTAP", "BTN", "BRI"}, "pemasaran": "Tim Pemasaran Pusat", "limit_bank": 10000000000},
	{"kode": "BNK-003", "nama_bank": "Bank Contoh Mandiri Jaya", "usia_lunas_bank": 80,
		"produk":            []Produk{{"Reguler", 45, 75, 180, 21, 8.5, 1.5, 0}},
		"maks_plafon":       150000000,
		"simpanan_koperasi": 50000, "admin": 1, "provisi": 0.5, "keanggotaan_koperasi": 25000,
		"pembukaan_rekening": 50000, "tatalaksana": 150000, "flagging": 50000,
		"mutasi": 100000, "bop": 1.5, "fee_pencairan": 0.75, "fee_korwil": 25000,
		"fee": 0.25, "display": 15000, "kantor_bayar": []string{"BRI"}, "pemasaran": "Area Jawa"},
}

var unit = []Row{
	{"kode": "UP-0101", "nama": "Unit Jakarta Timur", "status": "ACTIVE"},
	{"kode": "UP-0102", "nama": "Unit Bekasi", "status": "ACTIVE"},
	{"kode": "UP-0103", "nama": "Unit Depok", "status": "ACTIVE"},
	{"kode": "UP-0201", "nama": "Unit Bandung Kota", "status": "ACTIVE"},
	{"kode": "UP-0202", "nama": "Unit Cimahi", "status": "ACTIVE"},
	{"kode": "UP-0301", "nama": "Unit Semarang", "status": "ACTIVE"},
	{"kode": "UP-0302", "nama": "Unit Salatiga", "status": "ACTIVE"},
	{"kode": "UP-0401", "nama": "Unit Makassar", "status": "ACTIVE"},
}

var mitra = []Row{
	{"kode": "MT-001", "nama": "Bank Syariah Nusantara", "jenis": "Perbankan", "kontak": "Hendra Wijaya", "telepon": "021-5551001", "status": "Aktif"},
	{"kode": "MT-002", "nama": "PT Asuransi Jiwa Amanah", "jenis": "Asuransi", "kontak": "Maya Puspita", "telepon": "021-5552002", "status": "Aktif"},
	{"kode": "MT-003", "nama": "LPDB-KUMKM", "jenis": "Lembaga Pembiayaan", "kontak": "Rudi Hartono", "telepon": "021-5553003", "status": "Aktif"},
	{"kode": "MT-004", "nama": "CV Tani Sejahtera", "jenis": "Pemasok", "kontak": "Siti Aminah", "telepon": "0274-554004", "status": "Nonaktif"},
}
