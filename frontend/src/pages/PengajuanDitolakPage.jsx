import { useEffect, useState } from 'react'
import { api } from '../api'
import CatatanModal from '../components/CatatanModal'
import DataTable from '../components/DataTable'
import RiwayatModal from '../components/RiwayatModal'
import Modal from '../components/Modal'
import FormPengajuanIsi from '../components/FormPengajuanIsi'
import { gayaTombolSekunder } from '../gayaUi'

// Tabel pengajuan yang ditolak di tiap tahap (Mich, 2026-12-21).
//   slik      Bank › Daftar SLIK Ditolak: status SLIK = Reject.
//   approval  Bank › Approval Ditolak: ditolak bank di Daftar Approval (ditolak_tahap = approval).
//   pending   Pelayanan › Pending Verifikasi: ditolak di Verifikasi (ditolak_tahap = verifikasi)
//             atau di Komite (ditolak_tahap = komite).
// Data diambil dari daftar pengajuan lalu disaring di sini.
// Di Pending Verifikasi ada tombol Lengkapi (popup yang sama dengan Daftar Pengajuan > Lengkapi), Riwayat, dan Kembalikan.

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

// Hanya Pending Verifikasi yang menyaring di frontend. SLIK dan Approval Ditolak disaring di backend (ditolak.go).
const SARING = {
  pending: (r) => r.ditolak_tahap === 'verifikasi' || r.ditolak_tahap === 'komite',
}

const gayaTombol = { ...gayaTombolSekunder, minWidth: '7.5rem', whiteSpace: 'nowrap' }

export default function PengajuanDitolakPage({ menu, sub, tahap }) {
  const [rows, setRows] = useState(null)
  const [galat, setGalat] = useState('')
  const [muat, setMuat] = useState(0)
  const [aksi, setAksi] = useState(null) // { row, tipe: 'lengkapi' | 'kembalikan' } bila popup terbuka
  const [riwayat, setRiwayat] = useState(null) // baris yang riwayatnya dibuka

  useEffect(() => {
    let batal = false
    // SLIK dan Approval Ditolak memakai endpoint khusus (akses per submenu). Pending Verifikasi tetap lewat daftar pengajuan.
    const ambil = tahap === 'pending'
      ? api.master('pengajuan').then((d) => (d.rows ?? []).filter(SARING.pending))
      : api.pengajuanDitolak(tahap).then((d) => d.rows ?? [])
    ambil
      .then((hasil) => { if (!batal) { setRows(hasil); setGalat('') } })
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

  // Tombol aksi tiap baris. Lengkapi dan Kembalikan hanya di Pending Verifikasi, Riwayat di semua tahap.
  const tombol = (row) => (
    <div style={{ display: 'flex', gap: '6px', justifyContent: 'flex-end', flexWrap: 'nowrap' }}>
      {tahap === 'pending' && (
        <button type="button" style={gayaTombol} onClick={() => setAksi({ row, tipe: 'lengkapi' })} aria-label={`Lengkapi ${row.nopen}`}>
          Lengkapi
        </button>
      )}
      <button type="button" style={gayaTombol} onClick={() => setRiwayat(row)} aria-label={`Riwayat ${row.nopen}`}>
        Riwayat
      </button>
      {tahap === 'pending' && (
        <button type="button" style={gayaTombol} onClick={() => setAksi({ row, tipe: 'kembalikan' })} aria-label={`Kembalikan ${row.nopen}`}>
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
      {aksi?.tipe === 'lengkapi' && (
        <Modal title={[aksi.row.nopen, aksi.row.nama_pensiunan].filter(Boolean).join(' - ') || aksi.row.kode} onClose={() => setAksi(null)} kelas="modal-lengkapi">
          <FormPengajuanIsi
            kode={aksi.row.kode}
            popup
            onSelesai={() => { setAksi(null); setMuat((n) => n + 1) }}
          />
        </Modal>
      )}
      {riwayat && (
        <RiwayatModal kode={riwayat.kode} judul={`Riwayat ${riwayat.nopen || riwayat.kode}`} onClose={() => setRiwayat(null)} />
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
