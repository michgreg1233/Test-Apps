import { useEffect, useState } from 'react'
import { api } from '../api'
import DataTable from './DataTable'
import Modal from './Modal'

// Riwayat tahap satu pengajuan (Mich, 2026-12-21): semua tahap dalam satu tabel, dibuka dari tombol Riwayat.
// Setiap entri: tahap, aksi, user yang melakukan, waktu, dan catatan.

const TAHAP = { pelengkapan: 'Pelengkapan Data', verifikasi: 'Verifikasi', komite: 'Komite', pending: 'Pending Verifikasi' }
const AKSI = { approve: 'Approve', setujui: 'Setujui', tolak: 'Tolak', revisi: 'Revisi', kembalikan: 'Kembalikan' }

const KOLOM = [
  { key: 'tahap', label: 'Tahap', render: (v) => TAHAP[v] || v || '–' },
  { key: 'aksi', label: 'Aksi', render: (v) => AKSI[v] || v || '–' },
  { key: 'pelaku', label: 'Oleh', render: (v) => v || '–' },
  { key: 'pada', label: 'Waktu', type: 'waktu' },
  { key: 'catatan', label: 'Catatan', render: (v) => v || '–' },
]

export default function RiwayatModal({ kode, judul, onClose }) {
  const [rows, setRows] = useState(null)
  const [galat, setGalat] = useState('')

  useEffect(() => {
    let batal = false
    api.riwayat(kode)
      .then((d) => { if (!batal) setRows(d.riwayat ?? []) })
      .catch((e) => { if (!batal) setGalat(e.message) })
    return () => { batal = true }
  }, [kode])

  return (
    <Modal title={judul || `Riwayat ${kode}`} onClose={onClose} wide>
      {galat && <p className="error-text" role="alert">{galat}</p>}
      {rows === null && !galat && <p className="muted">Memuat…</p>}
      {rows !== null && <DataTable columns={KOLOM} rows={rows} />}
    </Modal>
  )
}
