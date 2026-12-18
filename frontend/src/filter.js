import { describeAkses } from './access'

// Kolom yang tidak masuk akal difilter per nilai: angka/rupiah/persen/tanggal
// (terlalu banyak nilai unik) dan kolom berisi daftar.
const TIDAK_DIFILTER = ['number', 'rupiah', 'pct', 'date', 'produk', 'list']
// Filter hanya ditawarkan bila nilai uniknya tidak terlalu banyak.
const MAKS_PILIHAN = 40

// Teks nilai sel sebagaimana ditampilkan, dipakai untuk memfilter dan memilih.
export function nilaiFilter(row, c) {
  const v = row[c.key]
  if (c.type === 'akses') return describeAkses(v)
  if (c.type === 'usulan') return v ? 'Usulan' : 'Ditetapkan'
  return v === null || v === undefined || v === '' ? '(kosong)' : String(v)
}

// Kolom yang bisa difilter: nilai unik 2 sampai MAKS_PILIHAN. Bila hanyaKey
// diisi (daftar key kolom), hanya kolom itu yang difilter.
export function kolomBisaFilter(columns, rows, hanyaKey) {
  return columns
    .filter((c) => (!hanyaKey || hanyaKey.includes(c.key)) && !c.tanpaFilter && !TIDAK_DIFILTER.includes(c.type))
    .map((c) => {
      const nilai = [...new Set(rows.map((r) => nilaiFilter(r, c)))].sort((a, b) => a.localeCompare(b, 'id'))
      return { ...c, pilihan: nilai }
    })
    .filter((c) => c.pilihan.length >= 1 && c.pilihan.length <= MAKS_PILIHAN)
}
