import { useEffect, useState } from 'react'
import { api } from '../api'
import CatatanModal from '../components/CatatanModal'
import DataTable from '../components/DataTable'
import RiwayatModal from '../components/RiwayatModal'
import { gayaTombolSekunder } from '../gayaUi'

// Tabel pengajuan yang ditolak di tiap tahap (Mich, 2026-12-21).
//   slik      Bank › Daftar SLIK Ditolak: status SLIK = Reject.
//   approval  Bank › Approval Ditolak: kosong dulu, belum ada aksi Tolak di approval.
//   pending   Pelayanan › Pending Verifikasi: ditolak di Verifikasi (ditolak_tahap = verifikasi)
//             atau di Komite (ditolak_tahap = komite).
// Data diambil dari daftar pengajuan lalu disaring di sini.

const KOLOM = [
  { key: 'nopen', label: 'Nopen' },
  { key: 'nama_ktp', label: 'Nama Debitur' },
  { key: 'bank', label: 'Sumber Dana' },
  { key: 'plafon', label: 'Plafon', type: 'rupiah' },
  { key: 'produk_dipakai', label: 'Produk' },
  { key: 'status_slik', label: 'Status SLIK' },
  { key: 'ditolak_tahap', label: 'Ditolak di' },
  { key: 'ditolak_oleh', label: 'Ditolak oleh' },
  { key: 'ditolak_catatan', label: 'Catatan' },
]

const SARING = {
  slik: (r) => r.status_slik === 'Reject',
  approval: () => false,
  pending: (r) => r.ditolak_tahap === 'verifikasi' || r.ditolak_tahap === 'komite',
}

export default function PengajuanDitolakPage({ menu, sub, tahap }) {
  const [rows, setRows] = useState(null)
  const [galat, setGalat] = useState('')
  const [muat, setMuat] = useState(0)
  const [aksi, setAksi] = useState(null) // { row, tipe: 'kembalikan' | 'riwayat' } bila popup terbuka

  useEffect(() => {
    let batal = false
    api.master('pengajuan')
      .then((d) => { if (!batal) { setRows((d.rows ?? []).filter(SARING[tahap] ?? (() => false))); setGalat('') } })
      .catch((e) => { if (!batal) setGalat(e.message) })
    return () => { batal = true }
  }, [tahap, muat])

  // Kembalikan: pengajuan kembali ke tabel verifikator yang mengambilnya (catatan wajib). Galat dilempar ke popup catatan.
  const kembalikan = async (row, catatan) => {
    await api.kembalikanPending(row.kode, catatan)
    setMuat((n) => n + 1)
    setAksi(null)
    return true
  }

  // Tombol aksi hanya di Pending Verifikasi; tahap lain cukup melihat Riwayat.
  const tombol = (row) => (
    <div style={{ display: 'flex', gap: '6px', justifyContent: 'flex-end', flexWrap: 'nowrap' }}>
      <button type="button" style={gayaTombolSekunder} onClick={() => setAksi({ row, tipe: 'riwayat' })} aria-label={`Riwayat ${row.nopen}`}>
        Riwayat
      </button>
      {tahap === 'pending' && (
        <button type="button" style={gayaTombolSekunder} onClick={() => setAksi({ row, tipe: 'kembalikan' })} aria-label={`Kembalikan ${row.nopen}`}>
          Kembalikan
        </button>
      )}
    </div>
  )

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      {galat && <p className="error-text" role="alert">{galat}</p>}
      <DataTable columns={KOLOM} rows={rows ?? []} actions={tombol} />
      {aksi?.tipe === 'riwayat' && (
        <RiwayatModal kode={aksi.row.kode} judul={`Riwayat ${aksi.row.nopen || aksi.row.kode}`} onClose={() => setAksi(null)} />
      )}
      {aksi?.tipe === 'kembalikan' && (
        <CatatanModal
          judul={`Kembalikan pengajuan ${aksi.row.nopen || aksi.row.kode}`}
          aksi="Kembalikan"
          tombol="Kembalikan pengajuan"
          onKirim={(c) => kembalikan(aksi.row, c)}
          onClose={() => setAksi(null)}
        />
      )}
    </section>
  )
}
