import { useEffect, useMemo, useState } from 'react'
import { api } from '../api'
import DataTable from '../components/DataTable'
import { SlipModal } from './SdmGajiPage'

const BULAN = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember']

const periodeTeks = (ym) => {
  const [y, m] = ym.split('-')
  return `${BULAN[Number(m) - 1]} ${y}`
}

const KOLOM = [
  { key: 'periode_teks', label: 'Periode Gaji' },
  { key: 'gaji_bersih', label: 'Gaji Bersih', type: 'rupiah' },
]

// Slip Gaji Saya: karyawan melihat dan mencetak slip miliknya sendiri dari periode yang sudah disubmit.
export default function SlipSayaPage({ menu, sub }) {
  const [state, setState] = useState({ loading: true, rows: [], error: '' })
  const [slip, setSlip] = useState(null)

  useEffect(() => {
    let alive = true
    api
      .slipSaya()
      .then((d) => alive && setState({ loading: false, rows: d.rows, error: '' }))
      .catch((e) => alive && setState({ loading: false, rows: [], error: e.message }))
    return () => {
      alive = false
    }
  }, [])

  const rows = useMemo(() => state.rows.map((r) => ({ ...r, periode_teks: periodeTeks(r.periode) })), [state.rows])

  const actions = (row) => (
    <div className="row-actions">
      <button type="button" className="btn-small" onClick={() => setSlip(row)}>Lihat Slip</button>
    </div>
  )

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <div className="page-head">
        <h2>{sub.label}</h2>
      </div>
      {state.loading ? (
        <div className="card empty" role="status">Memuat data…</div>
      ) : state.error ? (
        <div className="alert" role="alert">{state.error}</div>
      ) : rows.length === 0 ? (
        <div className="card empty">Belum ada slip gaji untuk akun ini.</div>
      ) : (
        <DataTable columns={KOLOM} rows={rows} actions={actions} className="tabel-slip" />
      )}

      {slip && <SlipModal row={slip} periode={slip.periode} onClose={() => setSlip(null)} />}
    </section>
  )
}
