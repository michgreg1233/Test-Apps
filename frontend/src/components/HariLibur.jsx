import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import ConfirmDelete from './ConfirmDelete'
import DataTable from './DataTable'
import InputTanggal from './InputTanggal'
import Modal from './Modal'

const KOLOM = [
  { key: 'tanggal', label: 'Tanggal', type: 'date' },
  { key: 'jenis', label: 'Jenis' },
  { key: 'keterangan', label: 'Keterangan', wrap: true },
]

// Kartu Hari Libur di menu Absensi. Semua yang boleh membuka absensi bisa melihat daftarnya.
// Admin SDM dan Manajer SDM bisa menambah dan menghapus. Sabtu dan Minggu sudah otomatis libur
// (kecuali Sabtu tanggal 1–7), jadi daftar ini hanya berisi tanggal merah dan libur lain.
export default function HariLiburCard({ kelola, onChanged }) {
  const [buka, setBuka] = useState(false)
  return (
    <div className="card">
      <h3>Hari Libur</h3>
      <p className="muted">
        Tanggal merah dan libur lain. Dipakai untuk batas jam pengajuan lembur dan PDF absensi. Sabtu dan Minggu sudah
        otomatis libur, kecuali Sabtu tanggal 1–7. Tanggal yang dijadikan hari kerja tambahan tidak dihitung libur.
      </p>
      <button type="button" className="btn-outline" onClick={() => setBuka(true)}>
        {kelola ? 'Atur hari libur' : 'Lihat hari libur'}
      </button>
      {buka && <DaftarLibur kelola={kelola} onChanged={onChanged} onClose={() => setBuka(false)} />}
    </div>
  )
}

function DaftarLibur({ kelola, onChanged, onClose }) {
  const [libur, setLibur] = useState(null)
  const [error, setError] = useState('')
  const [tanggal, setTanggal] = useState('')
  const [keterangan, setKeterangan] = useState('')
  const [busy, setBusy] = useState(false)
  const [hapus, setHapus] = useState(null)

  const muat = useCallback(() => {
    api
      .absensiLibur()
      .then((d) => setLibur(d.libur || []))
      .catch((e) => setError(e.message))
  }, [])

  useEffect(() => {
    muat()
  }, [muat])

  // kerjaTambahan: tanggal ini disimpan sebagai hari kerja tambahan, bukan hari libur.
  const simpan = async (kerjaTambahan) => {
    setError('')
    setBusy(true)
    try {
      await api.simpanLibur({ tanggal, keterangan, kerja_tambahan: kerjaTambahan })
      setTanggal('')
      setKeterangan('')
      muat()
      onChanged(kerjaTambahan ? 'Hari kerja tambahan disimpan.' : 'Hari libur disimpan.')
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  const actions = (row) =>
    kelola ? (
      <div className="row-actions">
        <button type="button" className="btn-small danger" onClick={() => setHapus(row)}>Hapus</button>
      </div>
    ) : null

  return (
    <Modal title="Hari Libur" onClose={onClose} wide>
      {error && <div className="alert" role="alert">{error}</div>}
      {libur === null ? (
        <div className="card empty" role="status">Memuat data…</div>
      ) : libur.length === 0 ? (
        <p className="muted">Belum ada hari libur tambahan.</p>
      ) : (
        <DataTable
          columns={KOLOM}
          rows={libur.map((h) => ({ ...h, jenis: h.kerja_tambahan ? 'Hari kerja tambahan' : 'Hari libur' }))}
          actions={actions}
        />
      )}

      {kelola && (
        <form onSubmit={(e) => { e.preventDefault(); simpan(false) }} className="form-grid">
          <label htmlFor="libur-tanggal">
            <span>Tanggal <span className="req">*</span></span>
            <InputTanggal id="libur-tanggal" name="tanggal" value={tanggal} onChange={setTanggal} required />
          </label>
          <label htmlFor="libur-keterangan">
            <span>Keterangan <span className="req">*</span></span>
            <input id="libur-keterangan" name="keterangan" value={keterangan} maxLength={100} onChange={(e) => setKeterangan(e.target.value)} placeholder="mis. Hari Natal" required autoComplete="off" />
          </label>
          <div className="row-actions">
            <button type="submit" className="btn-primary" disabled={busy} aria-busy={busy}>
              {busy ? 'Menyimpan…' : 'Tambah Hari Libur'}
            </button>
            <button
              type="button"
              className="btn-outline"
              disabled={busy}
              onClick={(e) => {
                if (e.currentTarget.form.reportValidity()) simpan(true)
              }}
            >
              Tambah Hari Kerja Tambahan
            </button>
          </div>
        </form>
      )}

      {hapus && (
        <ConfirmDelete
          title="Hari Libur"
          label={`${hapus.tanggal} (${hapus.keterangan})`}
          onClose={() => setHapus(null)}
          onConfirm={async () => {
            await api.hapusLibur(hapus.tanggal)
            setHapus(null)
            muat()
            onChanged('Hari libur dihapus.')
          }}
        />
      )}
    </Modal>
  )
}
