// Hasil simulasi diratakan menjadi kolom sim_ pengajuan (keputusan Mich, 2026-12-19).
// Daftar nama kolom harus sama dengan kolomSimulasi di backend/internal/master/simulasi_pengajuan.go.

// Isian yang dipakai untuk menghitung (tampil.isian), kolom sim_in_*.
const ISIAN = [
  'gaji_bersih', 'deviasi', 'extra_bop', 'pelunasan_take_over', 'potongan_dimuka',
  'kantor_bayar_sebelum', 'sumber_dana', 'tenor', 'plafon', 'status_pembiayaan', 'pembiayaan_sebelumnya',
]

// Angka hasil hitung di tingkat atas, kolom sim_<nama>.
const SKALAR = [
  'bop_bank', 'deviasi', 'extra_bop', 'extra_bop_persen', 'total_bop', 'suku_bunga',
  'rate_bank', 'angsuran', 'simpanan_koperasi', 'angsuran_net', 'baa', 'angsuran_eff',
  'gaji_bersih', 'sisa_gaji', 'asuransi_persen', 'total_potongan', 'potongan_dimuka',
  'angsuran_dimuka', 'pelunasan', 'terima_bersih', 'pencairan_tahap1', 'pencairan_tahap2',
]

// Usia: sim_<usia>_<tahun|bulan|hari>.
const USIA = ['usia', 'usia_masuk', 'usia_lunas']
const UNIT_USIA = ['tahun', 'bulan', 'hari']

// Produk bank yang dipakai, kolom sim_produk_dipakai_<field>.
const PRODUK_DIPAKAI = [
  'produk', 'usia_masuk', 'usia_lunas', 'maks_tenor', 'rate_cbd', 'rate_bank', 'asuransi', 'maks_plafon',
]

// Nilai ke teks. Objek dan daftar disimpan sebagai JSON; kosong menjadi string kosong.
function teks(v) {
  if (v === undefined || v === null) return ''
  if (typeof v === 'object') return JSON.stringify(v)
  return String(v)
}

// snapshotSimulasi mengubah hasil simulasi (tampil) menjadi isian kolom sim_ untuk form pengajuan.
export function snapshotSimulasi(tampil) {
  if (!tampil) return {}
  const out = {}
  for (const k of ISIAN) out[`sim_in_${k}`] = teks(tampil.isian?.[k])
  for (const k of SKALAR) out[`sim_${k}`] = teks(tampil[k])
  for (const g of USIA) {
    for (const u of UNIT_USIA) out[`sim_${g}_${u}`] = teks(tampil[g]?.[u])
  }
  for (const f of PRODUK_DIPAKAI) out[`sim_produk_dipakai_${f}`] = teks(tampil.produk_dipakai?.[f])
  out.sim_produk_tersedia = JSON.stringify(tampil.produk ?? [])
  out.sim_potongan = JSON.stringify(tampil.potongan ?? [])
  out.sim_peringatan = JSON.stringify(tampil.peringatan ?? [])
  out.sim_rekomendasi = JSON.stringify(tampil.rekomendasi ?? [])
  out.sim_bank_kode = teks(tampil.bank?.kode)
  out.sim_bank_nama = teks(tampil.bank?.nama_bank)
  return out
}

// hasilDariPengajuan membaca kolom sim_ dari satu pengajuan dan menyusunnya lagi menjadi objek hasil simulasi,
// supaya bisa ditampilkan dengan HasilTabel (hanya dibaca). Mengembalikan null bila pengajuan tidak punya data simulasi.
export function hasilDariPengajuan(row) {
  if (!row || row.sim_angsuran === undefined || row.sim_angsuran === null || row.sim_angsuran === '') return null
  const angka = (v) => Number(v) || 0
  const usia = (g) => ({ tahun: angka(row[`sim_${g}_tahun`]), bulan: angka(row[`sim_${g}_bulan`]), hari: angka(row[`sim_${g}_hari`]) })
  let potongan = []
  try {
    potongan = JSON.parse(row.sim_potongan || '[]')
  } catch {
    potongan = []
  }
  return {
    isian: {
      nopen: row.nopen, nama_pensiunan: row.nama_pensiunan, jenis_pinjaman: row.jenis_pinjaman,
      tanggal_lahir: row.tanggal_lahir, tanggal_input: row.tanggal_input,
      tenor: row.sim_in_tenor, plafon: angka(row.sim_in_plafon), sumber_dana: row.sim_in_sumber_dana,
    },
    bank: { nama_bank: row.sim_bank_nama || '' },
    produk_dipakai: { produk: row.sim_produk_dipakai_produk || '' },
    usia: usia('usia'),
    usia_lunas: usia('usia_lunas'),
    angsuran: angka(row.sim_angsuran),
    sisa_gaji: angka(row.sim_sisa_gaji),
    terima_bersih: angka(row.sim_terima_bersih),
    potongan,
    total_potongan: angka(row.sim_total_potongan),
    angsuran_dimuka: angka(row.sim_angsuran_dimuka),
    extra_bop: angka(row.sim_extra_bop),
    pelunasan: angka(row.sim_pelunasan),
  }
}
