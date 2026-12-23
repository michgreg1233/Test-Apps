import { useEffect, useState } from 'react'
import { api } from '../api'
import DataTable from './DataTable'
import Modal from './Modal'

// Riwayat tahap satu pengajuan (Mich, 2026-12-21): semua tahap dalam satu tabel, dibuka dari tombol Riwayat.
// Setiap entri: tahap, aksi, user yang melakukan, waktu, dan catatan.

const TAHAP = { pelengkapan: 'Pelengkapan Data', verifikasi: 'Verifikasi', komite: 'Komite', pending: 'Pending Verifikasi', slik: 'Hasil SLIK' }
const AKSI = { approve: 'Approve', setujui: 'Setujui', tolak: 'Tolak', revisi: 'Revisi', kembalikan: 'Kembalikan', pass: 'Pass', reject: 'Reject' }

// Warna per aksi (Mich, 2026-12-21): merah = Ditolak, kuning = Revisi (dan Kembalikan), hijau = Setujui (dan Approve).
const WARNA = {
  tolak: { bg: 'var(--danger-light)', teks: 'var(--danger-dark)', garis: '#f6c9c5' },
  reject: { bg: 'var(--danger-light)', teks: 'var(--danger-dark)', garis: '#f6c9c5' },
  pass: { bg: '#e7f5ec', teks: '#1e6b3f', garis: '#c4e3d2' },
  revisi: { bg: 'var(--warn-bg)', teks: 'var(--warn-text)', garis: 'var(--warn-border)' },
  kembalikan: { bg: 'var(--warn-bg)', teks: 'var(--warn-text)', garis: 'var(--warn-border)' },
  setujui: { bg: '#e7f5ec', teks: '#1e6b3f', garis: '#c4e3d2' },
  approve: { bg: '#e7f5ec', teks: '#1e6b3f', garis: '#c4e3d2' },
}
const gayaWarna = (aksi) => {
  const w = WARNA[aksi]
  return w ? { background: w.bg, color: w.teks, border: `1px solid ${w.garis}`, borderRadius: 'var(--radius-sm)', padding: '4px 8px' } : undefined
}

const KOLOM = [
  { key: 'tahap', label: 'Tahap', render: (v) => TAHAP[v] || v || '–' },
  { key: 'aksi', label: 'Aksi', render: (v) => <span style={{ ...gayaWarna(v), display: 'inline-block' }}>{AKSI[v] || v || '–'}</span> },
  { key: 'pelaku', label: 'Oleh', render: (v) => v || '–' },
  { key: 'pada', label: 'Waktu', type: 'waktu' },
  { key: 'catatan', label: 'Catatan', render: (v, r) => <div style={gayaWarna(r?.aksi)}>{v || '–'}</div> },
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
      {rows !== null && <DataTable columns={KOLOM} rows={rows} sortAwal={{ key: 'pada', dir: -1 }} />}
    </Modal>
  )
}
