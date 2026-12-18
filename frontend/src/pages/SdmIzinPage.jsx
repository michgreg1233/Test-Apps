import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import DataTable from '../components/DataTable'
import InputTanggal from '../components/InputTanggal'
import Modal from '../components/Modal'

const KOLOM = [
  { key: 'nama', label: 'Nama Karyawan' },
  { key: 'jenis', label: 'Jenis' },
  { key: 'mulai', label: 'Mulai', type: 'date' },
  { key: 'selesai', label: 'Selesai', type: 'date' },
  { key: 'alasan', label: 'Alasan', wrap: true },
  { key: 'status', label: 'Status' },
]

const JENIS = ['Cuti', 'Izin', 'Sakit']

// SDM › Pengajuan Cuti-Izin-Sakit. Karyawan hanya melihat pengajuannya sendiri;
// Admin SDM dan Manajer SDM melihat semua dan memutuskan (Setujui/Tolak).
export default function SdmIzinPage({ menu, sub }) {
  const [state, setState] = useState({ loading: true, rows: [], kelola: false, error: '' })
  const kelola = state.kelola
  const [membuat, setMembuat] = useState(false)
  const [flash, setFlash] = useState('')

  useEffect(() => {
    if (!flash) return
    const t = setTimeout(() => setFlash(''), 4000)
    return () => clearTimeout(t)
  }, [flash])

  const load = useCallback(() => {
    let alive = true
    api
      .sdmIzin()
      .then((d) => alive && setState({ loading: false, rows: d.rows, kelola: d.bisa_putus, error: '' }))
      .catch((e) => alive && setState({ loading: false, rows: [], kelola: false, error: e.message }))
    return () => {
      alive = false
    }
  }, [])

  useEffect(load, [load])

  const putus = async (row, status) => {
    setFlash('')
    try {
      await api.putusIzin(row.kode, { status })
      setFlash(`Pengajuan ${row.kode} ${status === 'Disetujui' ? 'disetujui' : 'ditolak'}.`)
      load()
    } catch (e) {
      setState((s) => ({ ...s, error: e.message }))
    }
  }

  const actions = (row) =>
    kelola && row.status === 'Diajukan' ? (
      <div className="row-actions">
        <button type="button" className="btn-small" onClick={() => putus(row, 'Disetujui')}>Setujui</button>
        <button type="button" className="btn-small danger" onClick={() => putus(row, 'Ditolak')}>Tolak</button>
      </div>
    ) : null

  const rows = state.rows.map((r) => ({ ...r, nama: r.nama || r.karyawan }))

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <div className="page-head">
        <h2>{sub.label}</h2>
        <button type="button" className="btn-primary btn-add" onClick={() => setMembuat(true)}>
          + Buat Pengajuan
        </button>
      </div>
      {flash && <div className="success" role="status">{flash}</div>}
      {state.error && <div className="alert" role="alert">{state.error}</div>}
      {state.loading ? (
        <div className="card empty" role="status">Memuat data…</div>
      ) : (
        !state.error && <DataTable columns={KOLOM} rows={rows} actions={actions} />
      )}

      {membuat && (
        <BuatIzinModal
          kelola={kelola}
          onClose={() => setMembuat(false)}
          onSaved={(msg) => {
            setMembuat(false)
            setFlash(msg)
            load()
          }}
        />
      )}
    </section>
  )
}

function BuatIzinModal({ kelola, onClose, onSaved }) {
  const [karyawanList, setKaryawanList] = useState([])
  const [karyawan, setKaryawan] = useState('')
  const [jenis, setJenis] = useState('Cuti')
  const [mulai, setMulai] = useState('')
  const [selesai, setSelesai] = useState('')
  const [alasan, setAlasan] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (!kelola) return
    let alive = true
    api
      .master('karyawan')
      .then((d) => alive && setKaryawanList(d.rows))
      .catch((e) => alive && setError(e.message))
    return () => {
      alive = false
    }
  }, [kelola])

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSaving(true)
    try {
      const data = { karyawan, jenis, mulai, selesai, alasan }
      await api.buatIzin(data)
      onSaved('Pengajuan berhasil dikirim.')
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  return (
    <Modal
      title="Buat Pengajuan Cuti-Izin-Sakit"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="izin-form" className="btn-primary" disabled={saving} aria-busy={saving}>
            {saving ? 'Mengirim…' : 'Kirim Pengajuan'}
          </button>
        </>
      }
    >
      <form id="izin-form" className="form-grid" onSubmit={onSubmit}>
        {error && <div className="alert" role="alert">{error}</div>}
        {kelola && (
          <label htmlFor="izin-karyawan">
            <span>Karyawan <span className="req">*</span></span>
            <select id="izin-karyawan" value={karyawan} onChange={(e) => setKaryawan(e.target.value)} required>
              <option value="">Pilih karyawan</option>
              {karyawanList.map((k) => (
                <option key={k.kode} value={k.kode}>{k.nama} ({k.kode})</option>
              ))}
            </select>
          </label>
        )}
        <label htmlFor="izin-jenis">
          <span>Jenis <span className="req">*</span></span>
          <select id="izin-jenis" value={jenis} onChange={(e) => setJenis(e.target.value)} required>
            {JENIS.map((j) => <option key={j} value={j}>{j}</option>)}
          </select>
        </label>
        <label htmlFor="izin-mulai">
          <span>Tanggal Mulai <span className="req">*</span></span>
          <InputTanggal id="izin-mulai" name="mulai" value={mulai} onChange={setMulai} required />
        </label>
        <label htmlFor="izin-selesai">
          <span>Tanggal Selesai <span className="req">*</span></span>
          <InputTanggal id="izin-selesai" name="selesai" value={selesai} min={mulai || undefined} onChange={setSelesai} required />
        </label>
        <label htmlFor="izin-alasan">
          <span>Alasan</span>
          <textarea id="izin-alasan" rows={3} value={alasan} maxLength={500} onChange={(e) => setAlasan(e.target.value)} />
        </label>
      </form>
    </Modal>
  )
}
