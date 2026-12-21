import { useEffect, useState } from 'react'
import { api } from '../api'

// Dashboard › Dashboard Operasional (sementara, Mich 2026-12-19).
// Total Lama Antrian pengajuan, dan total jam per divisi (Bisnis, Bank).

const KARTU = [
  { key: 'jumlah', label: 'Pengajuan Dihitung' },
  { key: 'total_lama_antrian', label: 'Total Lama Antrian', satuan: 'jam' },
  { key: 'total_bisnis', label: 'Divisi Bisnis', satuan: 'jam' },
  { key: 'total_bank', label: 'Divisi Bank', satuan: 'jam' },
  { key: 'total_ops', label: 'Divisi Operasional', satuan: 'jam' },
]

export default function DashboardOperasionalPage({ menu, sub }) {
  const [data, setData] = useState(null)
  const [galat, setGalat] = useState('')
  const [muat, setMuat] = useState(0)

  useEffect(() => {
    let batal = false
    api.dashboardOperasional()
      .then((d) => { if (!batal) { setData(d); setGalat('') } })
      .catch((e) => { if (!batal) setGalat(e.message) })
    return () => { batal = true }
  }, [muat])

  // Muat ulang tiap 1 menit, sama seperti Daftar Verifikasi.
  useEffect(() => {
    const jeda = setInterval(() => setMuat((n) => n + 1), 60000)
    return () => clearInterval(jeda)
  }, [])

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      {galat && <p className="error-text" role="alert">{galat}</p>}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: '12px' }}>
        {KARTU.map((k) => (
          <div key={k.key} className="card">
            <div className="muted">{k.label}</div>
            <div style={{ fontSize: '1.6rem', fontWeight: 600 }}>
              {data ? `${data[k.key] ?? 0}${k.satuan ? ` ${k.satuan}` : ''}` : '–'}
            </div>
          </div>
        ))}
      </div>
    </section>
  )
}
