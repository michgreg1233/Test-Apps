import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import DataTable from '../components/DataTable'
import InputTanggal from '../components/InputTanggal'
import Modal from '../components/Modal'
import Rupiah from '../components/Rupiah'
import RupiahInput from '../components/RupiahInput'
import { formatCell } from '../format.jsx'

const KOLOM = [
  { key: 'nama', label: 'Nama Karyawan' },
  { key: 'tujuan', label: 'Tujuan', wrap: true },
  { key: 'berangkat', label: 'Berangkat', type: 'date' },
  { key: 'kembali', label: 'Kembali', type: 'date' },
  { key: 'nominal', label: 'Nominal Biaya', type: 'rupiah' },
  { key: 'status', label: 'Status' },
]

const MAKS_BUKTI = 2 * 1024 * 1024 // sesuai batas di backend: 2 MB

// SDM › Pengajuan Perjalanan Dinas. Karyawan melihat riwayat pengajuannya sendiri dan
// mengunggah bukti penggunaan dana; Admin SDM dan Manajer SDM memutuskan (Setujui/Tolak).
export default function SdmPerjadinPage({ menu, sub }) {
  const [state, setState] = useState({ loading: true, rows: [], kelola: false, error: '' })
  const [membuat, setMembuat] = useState(false)
  const [lihat, setLihat] = useState(null)
  const [tolak, setTolak] = useState(null)
  const [flash, setFlash] = useState('')

  useEffect(() => {
    if (!flash) return
    const t = setTimeout(() => setFlash(''), 4000)
    return () => clearTimeout(t)
  }, [flash])

  const load = useCallback(() => {
    let alive = true
    api
      .sdmPerjadin()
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
      await api.putusPerjadin(row.kode, { status })
      setFlash(`Pengajuan ${row.kode} ${status === 'Disetujui' ? 'disetujui' : 'ditolak'}.`)
      load()
    } catch (e) {
      setState((s) => ({ ...s, error: e.message }))
    }
  }

  const actions = (row) => (
    <div className="row-actions">
      <button type="button" className="btn-small" onClick={() => setLihat(row)}>Lihat</button>
      {state.kelola && row.status === 'Diajukan' && (
        <>
          <button type="button" className="btn-small" onClick={() => putus(row, 'Disetujui')}>Setujui</button>
          <button type="button" className="btn-small danger" onClick={() => setTolak(row)}>Tolak</button>
        </>
      )}
    </div>
  )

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
        <BuatPerjadinModal
          kelola={state.kelola}
          onClose={() => setMembuat(false)}
          onSaved={(msg) => {
            setMembuat(false)
            setFlash(msg)
            load()
          }}
        />
      )}
      {tolak && (
        <TolakPerjadinModal
          row={tolak}
          onClose={() => setTolak(null)}
          onDone={(msg) => {
            setTolak(null)
            setFlash(msg)
            load()
          }}
        />
      )}
      {lihat && (
        <DetailPerjadinModal
          row={lihat}
          onClose={() => {
            setLihat(null)
            load()
          }}
        />
      )}
    </section>
  )
}

function BuatPerjadinModal({ kelola, onClose, onSaved }) {
  const [karyawanList, setKaryawanList] = useState([])
  const [karyawan, setKaryawan] = useState('')
  const [tujuan, setTujuan] = useState('')
  const [berangkat, setBerangkat] = useState('')
  const [kembali, setKembali] = useState('')
  const [keperluan, setKeperluan] = useState('')
  const [nominal, setNominal] = useState('')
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
      await api.buatPerjadin({
        karyawan,
        tujuan,
        berangkat,
        kembali,
        keperluan,
        nominal: Number(nominal || 0),
      })
      onSaved('Pengajuan perjalanan dinas berhasil dikirim.')
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  return (
    <Modal
      title="Buat Pengajuan Perjalanan Dinas"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="perjadin-form" className="btn-primary" disabled={saving} aria-busy={saving}>
            {saving ? 'Mengirim…' : 'Kirim Pengajuan'}
          </button>
        </>
      }
    >
      <form id="perjadin-form" className="form-grid" onSubmit={onSubmit}>
        {error && <div className="alert" role="alert">{error}</div>}
        {kelola && (
          <label htmlFor="perjadin-karyawan">
            <span>Karyawan <span className="req">*</span></span>
            <select id="perjadin-karyawan" value={karyawan} onChange={(e) => setKaryawan(e.target.value)} required>
              <option value="">Pilih karyawan</option>
              {karyawanList.map((k) => (
                <option key={k.kode} value={k.kode}>{k.nama} ({k.kode})</option>
              ))}
            </select>
          </label>
        )}
        <label htmlFor="perjadin-tujuan">
          <span>Tujuan <span className="req">*</span></span>
          <input id="perjadin-tujuan" value={tujuan} maxLength={200} onChange={(e) => setTujuan(e.target.value)} required />
        </label>
        <label htmlFor="perjadin-berangkat">
          <span>Tanggal Keberangkatan <span className="req">*</span></span>
          <InputTanggal id="perjadin-berangkat" name="berangkat" value={berangkat} onChange={setBerangkat} required />
        </label>
        <label htmlFor="perjadin-kembali">
          <span>Tanggal Kembali <span className="req">*</span></span>
          <InputTanggal id="perjadin-kembali" name="kembali" value={kembali} min={berangkat || undefined} onChange={setKembali} required />
        </label>
        <label htmlFor="perjadin-keperluan">
          <span>Keperluan</span>
          <textarea id="perjadin-keperluan" rows={3} value={keperluan} maxLength={500} onChange={(e) => setKeperluan(e.target.value)} />
        </label>
        <label htmlFor="perjadin-nominal">
          <span>Nominal Biaya (Rp)</span>
          <RupiahInput id="perjadin-nominal" value={nominal} onChange={setNominal} />
        </label>
      </form>
    </Modal>
  )
}

// Penolakan pengajuan: alasan wajib diisi dan disimpan bersama pengajuan.
function TolakPerjadinModal({ row, onClose, onDone }) {
  const [alasan, setAlasan] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSaving(true)
    try {
      await api.putusPerjadin(row.kode, { status: 'Ditolak', catatan: alasan.trim() })
      onDone(`Pengajuan ${row.kode} ditolak.`)
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  return (
    <Modal
      title={`Tolak Perjalanan Dinas ${row.kode}`}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="tolak-perjadin-form" className="btn-primary" disabled={saving || !alasan.trim()} aria-busy={saving}>
            {saving ? 'Menyimpan…' : 'Tolak Pengajuan'}
          </button>
        </>
      }
    >
      <form id="tolak-perjadin-form" className="form-grid" onSubmit={onSubmit}>
        {error && <div className="alert" role="alert">{error}</div>}
        <p className="muted">Pengajuan {row.nama || row.karyawan} ke {row.tujuan} akan ditolak.</p>
        <label className="tolak-alasan" htmlFor="tolak-alasan">
          <span>Alasan penolakan <span className="req">*</span></span>
          <textarea
            id="tolak-alasan"
            value={alasan}
            maxLength={500}
            required
            rows={4}
            onChange={(e) => setAlasan(e.target.value)}
          />
        </label>
      </form>
    </Modal>
  )
}

// Detail satu perjalanan dinas, dengan daftar bukti penggunaan dana dan tombol unggah.
function DetailPerjadinModal({ row, onClose }) {
  const [bukti, setBukti] = useState(row.bukti ?? [])
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [buka, setBuka] = useState(false)

  const unggah = (e) => {
    const file = e.target.files?.[0]
    e.target.value = ''
    if (!file) return
    setError('')
    if (file.size > MAKS_BUKTI) {
      setError('Berkas bukti maksimal 2 MB.')
      return
    }
    const reader = new FileReader()
    reader.onload = async () => {
      setBusy(true)
      try {
        const d = await api.unggahBukti(row.kode, { nama: file.name, data: reader.result })
        setBukti((list) => [...list, { id: d.id, nama: d.nama, jenis: d.jenis }])
      } catch (err) {
        setError(err.message)
      } finally {
        setBusy(false)
      }
    }
    reader.onerror = () => setError('Berkas tidak bisa dibaca.')
    reader.readAsDataURL(file)
  }

  return (
    <Modal
      title={`Perjalanan Dinas ${row.kode}`}
      onClose={onClose}
      wide
      footer={<button type="button" className="btn-outline" onClick={onClose}>Tutup</button>}
    >
      {error && <div className="alert" role="alert">{error}</div>}
      <div className="detail-section">
        <dl className="perjadin-dl">
          <div className="detail-item"><dt>Nama Karyawan</dt><dd>{row.nama || row.karyawan}</dd></div>
          <div className="detail-item"><dt>Tujuan</dt><dd>{row.tujuan}</dd></div>
          <div className="detail-item"><dt>Berangkat</dt><dd>{formatCell(row.berangkat, 'date')}</dd></div>
          <div className="detail-item"><dt>Kembali</dt><dd>{formatCell(row.kembali, 'date')}</dd></div>
          <div className="detail-item"><dt>Nominal Biaya</dt><dd><Rupiah value={row.nominal} /></dd></div>
          <div className="detail-item"><dt>Status</dt><dd>{row.status}</dd></div>
          <div className="detail-item"><dt>Keperluan</dt><dd>{row.keperluan || '–'}</dd></div>
          {row.catatan && (
            <div className="detail-item detail-wide">
              <dt>{row.status === 'Ditolak' ? 'Alasan penolakan' : 'Catatan'}</dt><dd>{row.catatan}</dd>
            </div>
          )}
        </dl>
      </div>
      <div className="detail-section">
        <div className="bukti-head">
          <h4>Bukti Penggunaan Dana</h4>
          {bukti.length > 0 && (
            <span className="bukti-aksi">
              <a className="btn-small" href={`/api/sdm/perjadin/${encodeURIComponent(row.kode)}/bukti.zip`}>Unduh semua (.zip)</a>
              <button type="button" className="btn-small" aria-expanded={buka} onClick={() => setBuka((b) => !b)}>
                {buka ? 'Tutup pratinjau' : 'Buka pratinjau'}
              </button>
            </span>
          )}
        </div>
        {bukti.length === 0 ? (
          <p className="muted">Belum ada bukti yang diunggah.</p>
        ) : (
          buka && <BuktiViewer kode={row.kode} daftar={bukti} />
        )}
        {row.bisa_unggah && (
          <div className="bukti-unggah">
            <label className="bukti-unggah-tombol" htmlFor="bukti-file">
              + Pilih berkas
              <input id="bukti-file" type="file" accept="image/*,application/pdf" onChange={unggah} disabled={busy} />
            </label>
            <span className="bukti-unggah-teks">Gambar atau PDF, maks. 2 MB</span>
          </div>
        )}
        {busy && <p className="muted" role="status">Mengunggah…</p>}
      </div>
    </Modal>
  )
}

// Satu tempat pratinjau: pilih bukti dari daftar, gambar atau PDF tampil di panel yang sama.
function BuktiViewer({ kode, daftar }) {
  const [pilih, setPilih] = useState(daftar[0].id)
  const [cache, setCache] = useState({}) // id bukti -> { nama, jenis, data }
  const [error, setError] = useState('')
  const aktif = daftar.find((b) => b.id === pilih) ?? daftar[0]
  const data = cache[aktif.id]
  const blobUrl = useBlobUrl(data?.data)

  useEffect(() => {
    if (cache[aktif.id]) return
    let alive = true
    api
      .bukti(kode, aktif.id)
      .then((d) => alive && setCache((c) => ({ ...c, [aktif.id]: d })))
      .catch((e) => alive && setError(e.message))
    return () => {
      alive = false
    }
  }, [kode, aktif.id, cache])

  return (
    <div className="bukti-viewer">
      <div className="bukti-tab" role="tablist" aria-label="Pilih bukti">
        {daftar.map((b) => (
          <button
            key={b.id}
            type="button"
            role="tab"
            aria-selected={b.id === aktif.id}
            className={b.id === aktif.id ? 'aktif' : ''}
            onClick={() => setPilih(b.id)}
          >
            {b.nama}
          </button>
        ))}
      </div>
      {error && <div className="alert" role="alert">{error}</div>}
      <div className="bukti-panel" role="tabpanel">
        <div className="bukti-panel-head">
          <span>{aktif.nama}</span>
          {data && blobUrl && <a className="btn-small" href={blobUrl} download={data.nama}>Unduh</a>}
        </div>
        {!data && !error && <p className="muted" role="status">Memuat pratinjau…</p>}
        {data && data.jenis === 'application/pdf' && blobUrl && (
          <iframe key={aktif.id} className="bukti-pratinjau bukti-pdf" title={`Pratinjau ${data.nama}`} src={blobUrl} />
        )}
        {data && data.jenis !== 'application/pdf' && <img className="bukti-pratinjau" src={data.data} alt={data.nama} />}
      </div>
    </div>
  )
}

// Data URL yang panjang (berkas ±1,5 MB ke atas) ditolak Chrome/Edge di iframe dan di tautan unduh,
// hasilnya kosong. Karena itu PDF dan unduhan memakai blob URL, yang tidak kena batas itu.
function useBlobUrl(dataUrl) {
  const [url, setUrl] = useState('')

  useEffect(() => {
    if (!dataUrl) return
    const mime = dataUrl.slice(5, dataUrl.indexOf(';'))
    const biner = atob(dataUrl.slice(dataUrl.indexOf(',') + 1))
    const bytes = new Uint8Array(biner.length)
    for (let i = 0; i < biner.length; i++) bytes[i] = biner.charCodeAt(i)
    const blobUrl = URL.createObjectURL(new Blob([bytes], { type: mime }))
    setUrl(blobUrl)
    return () => {
      URL.revokeObjectURL(blobUrl)
      setUrl('')
    }
  }, [dataUrl])

  return url
}
