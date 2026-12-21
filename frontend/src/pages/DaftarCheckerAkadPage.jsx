import { useEffect, useState } from 'react'
import { api } from '../api'
import DataTable from '../components/DataTable'

// Operasional > Checker Akad (Mich, 2026-12-21): pengajuan yang sudah disetujui bank di Daftar Approval.
// Data dari GET /api/checker-akad. Halaman ini hanya menampilkan. Aksi Checker Akad belum ada.

const KOLOM = [
  { key: 'nopen', label: 'Nopen' },
  { key: 'nama_ktp', label: 'Nama Debitur' },
  { key: 'bank', label: 'Sumber Dana' },
  { key: 'plafon', label: 'Plafon', type: 'rupiah' },
  { key: 'produk_dipakai', label: 'Produk' },
  { key: 'status_task', label: 'Status Task' },
]

export default function DaftarCheckerAkadPage({ menu, sub }) {
  const [rows, setRows] = useState(null)
  const [galat, setGalat] = useState('')

  useEffect(() => {
    let batal = false
    api.checkerAkad()
      .then((d) => { if (!batal) { setRows(d.rows ?? []); setGalat('') } })
      .catch((e) => { if (!batal) setGalat(e.message) })
    return () => { batal = true }
  }, [])

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      {galat && <p className="error-text" role="alert">{galat}</p>}
      <DataTable columns={KOLOM} rows={rows ?? []} />
    </section>
  )
}
