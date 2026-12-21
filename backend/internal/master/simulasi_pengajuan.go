package master

// Hasil simulasi disimpan di pengajuan sebagai kolom sim_ (keputusan Mich, 2026-12-19), supaya bisa
// ditampilkan di daftar lain bila diperlukan. Nama kolom mengikuti JSON hasil simulasi dengan prefix sim_:
//   - sim_in_*: isian yang dipakai untuk menghitung;
//   - sim_usia_*, sim_usia_masuk_*, sim_usia_lunas_*: usia (tahun, bulan, hari);
//   - sim_produk_dipakai_*: produk bank yang dipakai;
//   - sim_produk_tersedia, sim_potongan, sim_peringatan, sim_rekomendasi: daftar, disimpan sebagai JSON;
//   - sim_bank_*: bank sumber dana.
//
// Frontend (simSnapshot.js) mengisi kolom ini dari hasil simulasi saat Ajukan. Nilai disimpan sebagai teks.
var kolomSimulasi = []string{
	"sim_in_gaji_bersih", "sim_in_deviasi", "sim_in_extra_bop", "sim_in_pelunasan_take_over",
	"sim_in_potongan_dimuka", "sim_in_kantor_bayar_sebelum", "sim_in_sumber_dana", "sim_in_tenor", "sim_in_plafon",
	"sim_in_status_pembiayaan", "sim_in_pembiayaan_sebelumnya",

	"sim_bop_bank", "sim_deviasi", "sim_extra_bop", "sim_extra_bop_persen", "sim_total_bop", "sim_suku_bunga",
	"sim_rate_bank", "sim_angsuran", "sim_simpanan_koperasi", "sim_angsuran_net", "sim_baa", "sim_angsuran_eff",
	"sim_gaji_bersih", "sim_sisa_gaji", "sim_asuransi_persen", "sim_total_potongan", "sim_potongan_dimuka",
	"sim_angsuran_dimuka", "sim_pelunasan", "sim_terima_bersih", "sim_pencairan_tahap1", "sim_pencairan_tahap2",

	"sim_usia_tahun", "sim_usia_bulan", "sim_usia_hari",
	"sim_usia_masuk_tahun", "sim_usia_masuk_bulan", "sim_usia_masuk_hari",
	"sim_usia_lunas_tahun", "sim_usia_lunas_bulan", "sim_usia_lunas_hari",

	"sim_produk_dipakai_produk", "sim_produk_dipakai_usia_masuk", "sim_produk_dipakai_usia_lunas",
	"sim_produk_dipakai_maks_tenor", "sim_produk_dipakai_rate_cbd", "sim_produk_dipakai_rate_bank",
	"sim_produk_dipakai_asuransi", "sim_produk_dipakai_maks_plafon",

	"sim_produk_tersedia", "sim_potongan", "sim_peringatan", "sim_rekomendasi",

	"sim_bank_kode", "sim_bank_nama",
}

// Kolom sim_ ikut dibaca dan ditulis seperti isian pengajuan lain (lewat daftar editable).
func init() {
	for _, k := range kolomSimulasi {
		editable["pengajuan"] = append(editable["pengajuan"], field{key: k, label: "Simulasi " + k, kind: "panjang"})
	}
}
