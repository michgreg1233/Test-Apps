import { describeAkses } from './access'
import Rupiah from './components/Rupiah'

// Menampilkan nilai sel sesuai tipe kolom.
export function formatCell(value, type) {
  if (type === 'akses') return describeAkses(value)
  if (type === 'usulan') return value ? <span className="pill warn">Usulan</span> : <span className="pill ok">Ditetapkan</span>
  if (type === 'produk') {
    if (!Array.isArray(value) || value.length === 0) return '–'
    // Persentase CBD, bank, dan asuransi hanya tampil di detail bank, tidak di daftar.
    return (
      <div className="produk-daftar">
        {value.map((p) => (
          <div className="produk-baris" key={p.produk}>
            <span>{p.produk}</span>
            <span>{p.usia_masuk}–{p.usia_lunas} th</span>
            <span>{p.maks_tenor ? `${p.maks_tenor} bln` : '–'}</span>
          </div>
        ))}
      </div>
    )
  }
  if (type === 'list') return Array.isArray(value) && value.length ? value.join(', ') : '–'
  if (value === null || value === undefined || value === '') return '–'
  if (type === 'rupiah') return <Rupiah value={value} />
  if (type === 'pct') return `${Number(value).toLocaleString('id-ID', { maximumFractionDigits: 4 })}%`
  if (type === 'number') return Number(value).toLocaleString('id-ID')
  if (type === 'date') return formatTanggal(value)
  if (type === 'waktu') return formatWaktu(value)
  if (type === 'status') {
    // Aktif hijau, Nonaktif merah, Cuti abu-abu (Mich, 2026-12-18). Nilai lain tetap kuning.
    const cls = ['Aktif', 'ACTIVE'].includes(value) ? 'hijau' : ['Nonaktif', 'INACTIVE'].includes(value) ? 'bad' : value === 'Cuti' ? 'off' : 'warn'
    return <span className={`pill ${cls}`}>{value}</span>
  }
  if (typeof value === 'string' && /^\d{4}-\d{2}-\d{2}/.test(value)) return formatTanggal(value)
  return value
}

// Tanggal dan jam tampilan dd-mm-yyyy hh:mm:ss (waktu lokal), contoh 19-12-2026 09:30:33.
export function formatWaktu(value) {
  if (value === null || value === undefined || value === '') return '–'
  const d = new Date(value)
  if (isNaN(d)) return String(value)
  const dua = (n) => String(n).padStart(2, '0')
  return `${dua(d.getDate())}-${dua(d.getMonth() + 1)}-${d.getFullYear()} ${dua(d.getHours())}:${dua(d.getMinutes())}:${dua(d.getSeconds())}`
}

// Tanggal tampilan dd-mm-yyyy. Nilai dari server berbentuk YYYY-MM-DD; isian form tetap YYYY-MM-DD.
export function formatTanggal(value) {
  if (value === null || value === undefined || value === '') return '–'
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(value))
  if (m) return `${m[3]}-${m[2]}-${m[1]}`
  const d = new Date(value)
  if (isNaN(d)) return String(value)
  const dd = String(d.getDate()).padStart(2, '0')
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  return `${dd}-${mm}-${d.getFullYear()}`
}

const NAMA_BULAN = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember']

// Memeriksa tanggal isian (YYYY-MM-DD). Mengembalikan pesan kesalahan, atau '' bila valid.
// Contoh: 31 November dan 30 Februari ditolak.
export function cekTanggal(value) {
  if (value === null || value === undefined || value === '') return ''
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(String(value))
  if (!m) return 'Tanggal tidak valid.'
  const tahun = Number(m[1])
  const bulan = Number(m[2])
  const hari = Number(m[3])
  if (bulan < 1 || bulan > 12) return 'Bulan tidak valid.'
  const jumlahHari = new Date(tahun, bulan, 0).getDate()
  if (hari < 1 || hari > jumlahHari) {
    return `Tanggal tidak valid: ${NAMA_BULAN[bulan - 1]} hanya ${jumlahHari} hari, jadi ${hari} ${NAMA_BULAN[bulan - 1]} tidak ada.`
  }
  return ''
}

// Format akuntansi rupiah: "Rp 1.500.000", nol "Rp -", minus dalam kurung "(Rp 1.500.000)".
export function formatRupiah(value, nolTanpaRp = false) {
  const n = Number(value)
  if (value === null || value === undefined || value === '' || isNaN(n)) return '–'
  if (Math.round(n) === 0) return nolTanpaRp ? '-' : 'Rp -'
  return n < 0 ? `(Rp ${Rupiah.angka(n)})` : `Rp ${Rupiah.angka(n)}`
}

// Label pilihan dropdown dari tabel lain, mis. "Bank Contoh – Reguler (BNK-001)".
export const optionLabel = (r) =>
  `${r.nama ?? r.nama_bank ?? r.kode}${r.nama_produk ? ` – ${r.nama_produk}` : ''} (${r.kode})`

// Kelompokkan isian per bagian (`section`) agar form panjang mudah dibaca.
export function groupFields(fields) {
  const groups = []
  for (const f of fields) {
    if (f.section || groups.length === 0) groups.push({ title: f.section, fields: [] })
    groups[groups.length - 1].fields.push(f)
  }
  return groups
}
