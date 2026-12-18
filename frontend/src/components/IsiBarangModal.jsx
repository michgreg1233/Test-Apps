import { useEffect, useState } from 'react'
import { api } from '../api'
import CetakQR from './CetakQR'
import ConfirmDelete from './ConfirmDelete'
import FotoBukti from './FotoBukti'
import DataTable from './DataTable'
import Modal from './Modal'

const KOLOM = [
  { key: 'kode', label: 'Kode Unit' },
  { key: 'lokasi', label: 'Lokasi', wrap: true },
]

// Isi satu jenis barang: daftar unit fisiknya. Tiap unit punya QR sendiri.
export default function IsiBarangModal({ barang, onClose }) {
  const [state, setState] = useState({ loading: true, barang: null, rows: [], kelola: false, error: '' })
  const [lokasiBaru, setLokasiBaru] = useState('')
  const [terbuka, setTerbuka] = useState(null) // unit yang QR dan fotonya ditampilkan (satu saja)
  const [cetak, setCetak] = useState(null) // daftar unit yang sedang dicetak labelnya
  const [pilih, setPilih] = useState([]) // kode unit yang dicentang untuk dicetak
  const [ubahFor, setUbahFor] = useState(null) // unit yang lokasinya diubah
  const [lokasiUbah, setLokasiUbah] = useState('')
  const [hapusFor, setHapusFor] = useState(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const load = () =>
    api
      .saranaUnit(barang.kode)
      .then((d) => setState({ loading: false, barang: d.barang, rows: d.rows, kelola: d.bisa_kelola, error: '' }))
      .catch((e) => setState({ loading: false, barang: null, rows: [], kelola: false, error: e.message }))

  useEffect(() => {
    let alive = true
    api
      .saranaUnit(barang.kode)
      .then((d) => alive && setState({ loading: false, barang: d.barang, rows: d.rows, kelola: d.bisa_kelola, error: '' }))
      .catch((e) => alive && setState({ loading: false, barang: null, rows: [], kelola: false, error: e.message }))
    return () => {
      alive = false
    }
  }, [barang.kode])

  // Menjalankan aksi lalu memuat ulang daftar unit; galat tampil di dalam dialog.
  const aksi = async (fn) => {
    setError('')
    setBusy(true)
    try {
      await fn()
      setBusy(false)
      await load()
    } catch (err) {
      setError(err.message)
      setBusy(false)
    }
  }

  const tambah = (e) => {
    e.preventDefault()
    aksi(async () => {
      await api.saranaTambahUnit(barang.kode, lokasiBaru)
      setLokasiBaru('')
    })
  }

  const simpanLokasi = (e) => {
    e.preventDefault()
    aksi(async () => {
      await api.saranaUbahUnit(ubahFor.kode, lokasiUbah)
      setUbahFor(null)
    })
  }

  const actions = (row) => (
    <div className="row-actions">
      <button type="button" className="btn-small" aria-expanded={terbuka?.kode === row.kode} onClick={() => setTerbuka(row)}>QR</button>
      <button type="button" className="btn-small" aria-expanded={terbuka?.kode === row.kode} onClick={() => setTerbuka(row)}>Foto</button>
      {state.kelola && (
        <>
          <button
            type="button"
            className="btn-small"
            onClick={() => {
              setUbahFor(row)
              setLokasiUbah(row.lokasi)
            }}
          >
            Ubah Lokasi
          </button>
          <button type="button" className="btn-small danger" onClick={() => setHapusFor(row)}>Hapus</button>
        </>
      )}
    </div>
  )

  const b = state.barang ?? barang // jumlah dan data terbaru dari server

  return (
    <Modal title={`Isi Barang: ${barang.nama} (${barang.kode})`} onClose={onClose} wide>
      {error && <div className="alert" role="alert">{error}</div>}
      <p className="muted">
        Departemen: {b.departemen || '–'} · Satuan: {b.satuan || '–'} · Jumlah unit: {b.jumlah}
      </p>

      {state.kelola && (
        <form className="unit-tambah" onSubmit={tambah}>
          <label htmlFor="unit-lokasi-baru">
            <span>Tambah unit baru: lokasi <span className="req">*</span></span>
            <input
              id="unit-lokasi-baru"
              value={lokasiBaru}
              onChange={(e) => setLokasiBaru(e.target.value)}
              placeholder="Contoh: Lantai 2, ruang Sekretariatan"
              maxLength={300}
              required
            />
          </label>
          <button type="submit" className="btn-primary" disabled={busy} aria-busy={busy}>
            {busy ? 'Menyimpan…' : 'Tambah Unit'}
          </button>
        </form>
      )}

      {ubahFor && (
        <form className="unit-tambah" onSubmit={simpanLokasi}>
          <label htmlFor="unit-lokasi-ubah">
            <span>Lokasi {ubahFor.kode} <span className="req">*</span></span>
            <input id="unit-lokasi-ubah" value={lokasiUbah} onChange={(e) => setLokasiUbah(e.target.value)} maxLength={300} required />
          </label>
          <button type="button" className="btn-outline" onClick={() => setUbahFor(null)}>Batal</button>
          <button type="submit" className="btn-primary" disabled={busy} aria-busy={busy}>Simpan Lokasi</button>
        </form>
      )}

      {state.rows.length > 0 && (
        <fieldset className="cetak-pilih">
          <legend>Cetak label QR</legend>
          <div className="cetak-pilih-daftar">
            {state.rows.map((r) => (
              <label key={r.kode} className="cetak-pilih-item">
                <input
                  type="checkbox"
                  checked={pilih.includes(r.kode)}
                  onChange={(e) =>
                    setPilih((p) => (e.target.checked ? [...p, r.kode] : p.filter((k) => k !== r.kode)))
                  }
                />
                <span>{r.kode}</span>
                <small className="muted">{r.lokasi}</small>
              </label>
            ))}
          </div>
          <div className="unit-aksi-panel">
            <button type="button" className="btn-outline" onClick={() => setPilih(state.rows.map((r) => r.kode))}>
              Pilih semua
            </button>
            <button type="button" className="btn-outline" onClick={() => setPilih([])}>Kosongkan</button>
            <button
              type="button"
              className="btn-primary"
              disabled={pilih.length === 0}
              onClick={() => setCetak(state.rows.filter((r) => pilih.includes(r.kode)))}
            >
              Cetak terpilih ({pilih.length})
            </button>
          </div>
        </fieldset>
      )}

      {cetak && (
        <CetakQR barang={b} units={cetak} onSelesai={() => setCetak(null)} />
      )}

      {terbuka && (
        <div className="unit-qr card unit-detail-panel" role="region" aria-label={`QR dan foto unit ${terbuka.kode}`}>
          <div className="unit-qr-kolom">
            <img src={api.saranaQrUrl(terbuka.kode)} alt={`QR code unit ${terbuka.kode}`} width="220" height="220" />
            <p><b>{terbuka.kode}</b></p>
            <p className="muted">Lokasi: {terbuka.lokasi}</p>
            <p className="muted">Scan QR ini dengan kamera HP untuk membuka halaman unit beserta lokasinya.</p>
          </div>
          <div className="unit-foto-kolom">
            <FotoBukti key={terbuka.kode} kode={terbuka.kode} bisaUbah={state.kelola} />
          </div>
          <div className="unit-aksi-panel">
            <button type="button" className="btn-outline" onClick={() => setCetak([terbuka])}>Cetak Label QR</button>
            <button type="button" className="btn-outline" onClick={() => setTerbuka(null)}>Tutup</button>
          </div>
        </div>
      )}

      {state.loading ? (
        <div className="card empty" role="status">Memuat data…</div>
      ) : (
        !state.error && <DataTable key={barang.kode} columns={KOLOM} rows={state.rows} actions={actions} />
      )}

      {hapusFor && (
        <ConfirmDelete
          title="Unit"
          label={`${hapusFor.kode} – ${hapusFor.lokasi}`}
          onClose={() => setHapusFor(null)}
          onConfirm={async () => {
            await api.saranaHapusUnit(hapusFor.kode)
            setHapusFor(null)
            await load()
          }}
        />
      )}
    </Modal>
  )
}
