import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import DataTable from '../components/DataTable'
import InputTanggal from '../components/InputTanggal'
import KaryawanTree from '../components/KaryawanTree'
import Modal from '../components/Modal'

// Tiga bagian pemilihan dalam satu baris; turun baris otomatis di layar sempit.
const BARIS_TIGA = { display: 'flex', flexWrap: 'wrap', gap: '1rem', alignItems: 'flex-start' }
const KOLOM = { flex: '1 1 16rem', minWidth: 0, display: 'flex', flexDirection: 'column', gap: '14px' }
// Daftar karyawan yang dipilih: nama dan jabatan rata kiri dalam kolom tetap, dipisah garis tipis.
// tinggi tetap 10 baris sejak awal (tidak mengikuti isi), lebihnya digulir
const PANEL_PILIH_GULIR = { height: '23rem', overflowY: 'auto' }
const DAFTAR_PILIH = { textAlign: 'left', fontSize: '.92rem', height: '23rem', overflowY: 'auto' }
const BARIS_PILIH = { display: 'grid', gridTemplateColumns: 'minmax(0, 1fr) minmax(0, 1fr) auto', gap: '0.75rem', alignItems: 'center', padding: '6px 0', borderBottom: '1px solid var(--border)' }

const KOLOM_SAYA = [
  { key: 'tanggal', label: 'Tanggal', type: 'date' },
  { key: 'jam', label: 'Jam', type: 'number' },
  { key: 'konteks', label: 'Tujuan Lembur' },
  { key: 'hari', label: 'Hari' },
  { key: 'status', label: 'Status' },
]

const KOLOM_PERSETUJUAN = [
  { key: 'nama', label: 'Nama Karyawan' },
  { key: 'divisi', label: 'Divisi' },
  { key: 'jabatan', label: 'Jabatan' },
  { key: 'tanggal', label: 'Tanggal', type: 'date' },
  { key: 'jam', label: 'Jam', type: 'number' },
  { key: 'konteks', label: 'Tujuan Lembur' },
  { key: 'hari', label: 'Hari' },
  { key: 'status', label: 'Status' },
]

const KOLOM_BATCH = [
  { key: 'konteks', label: 'Tujuan Lembur' },
  { key: 'tanggal', label: 'Tanggal', type: 'date' },
  { key: 'jam', label: 'Jam', type: 'number' },
  { key: 'jumlah', label: 'Jumlah karyawan', type: 'number' },
]

const KOLOM_PREVIEW = [
  { key: 'nama', label: 'Nama' },
  { key: 'divisi', label: 'Divisi' },
  { key: 'jabatan', label: 'Jabatan' },
]

const tambahHari = (rows) =>
  rows.map((r) => ({ ...r, nama: r.nama || r.karyawan, hari: r.hari_libur ? 'Hari libur' : 'Hari kerja' }))

// SDM › Pengajuan Lembur (total jam, tanpa nilai rupiah).
// Semua karyawan mengajukan sendiri lewat "Ajukan Lembur" dan menunggu persetujuan Manajer SDM.
// Manajer SDM juga bisa menyetujui pengajuan dan mencatat lembur untuk banyak karyawan sekaligus.
export default function SdmLemburPage({ menu, sub }) {
  const { user } = useAuth()
  const manajer = ['MANAJER_SDM', 'MANAGER_SDM_SARANA'].includes(user?.role) // menyetujui pengajuan
  // melihat persetujuan dan mencatat batch: cukup punya hak kelola data karyawan (sama dengan backend)
  const bisaLihat = Boolean(user?.kelola) || (user?.kelola_data || []).includes('karyawan')
  const [lihat, setLihat] = useState(null) // pengajuan yang detailnya sedang dibuka
  const [tab, setTab] = useState('saya') // 'saya' | 'persetujuan' | 'manajer'
  const [state, setState] = useState({ tab: '', rows: [], error: '' }) // tab: tab yang datanya sudah dimuat
  const loading = state.tab !== tab
  const [ajukan, setAjukan] = useState(false)
  const [flash, setFlash] = useState('')

  useEffect(() => {
    if (!flash) return
    const t = setTimeout(() => setFlash(''), 4000)
    return () => clearTimeout(t)
  }, [flash])

  // Memuat daftar untuk tab yang aktif. Tab "manajer" mengambil data karyawan sendiri.
  const muat = useCallback(() => {
    let alive = true
    const ambil = tab === 'persetujuan' ? api.lemburPersetujuan() : api.lemburSaya()
    ambil
      .then((d) => alive && setState({ tab, rows: tambahHari(d.rows || []), error: '' }))
      .catch((e) => alive && setState({ tab, rows: [], error: e.message }))
    return () => {
      alive = false
    }
  }, [tab])

  useEffect(() => {
    if (tab === 'manajer') return undefined
    return muat()
  }, [muat, tab])

  const putus = async (row, status) => {
    setFlash('')
    try {
      await api.putusLembur(row.kode, status)
      setFlash(`Pengajuan ${row.kode} ${status === 'Disetujui' ? 'disetujui' : 'ditolak'}.`)
      muat()
    } catch (e) {
      setState((s) => ({ ...s, error: e.message }))
    }
  }

  // Pengajuan Saya: karyawan bisa melihat detail pengajuannya sendiri yang sudah disetujui.
  // Persetujuan: Manajer SDM menyetujui atau menolak pengajuan yang masih diajukan.
  const aksi = (row) => {
    if (tab === 'saya') {
      return row.status === 'Disetujui' ? (
        <button type="button" className="btn-small" onClick={() => setLihat(row)}>Lihat</button>
      ) : null
    }
    if (tab !== 'persetujuan') return null
    if (row.status === 'Diajukan' && manajer) {
      return (
        <div className="row-actions">
          <button type="button" className="btn-small" onClick={() => putus(row, 'Disetujui')}>Setujui</button>
          <button type="button" className="btn-small danger" onClick={() => putus(row, 'Ditolak')}>Tolak</button>
        </div>
      )
    }
    return null
  }

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <div className="page-head">
        <h2>{sub.label}</h2>
        {tab === 'saya' && (
          <button type="button" className="btn-primary btn-add" onClick={() => setAjukan(true)}>
            + Ajukan Lembur
          </button>
        )}
      </div>

      {bisaLihat && (
        <div className="row-actions" role="group" aria-label="Bagian pengajuan lembur">
          <button type="button" className="btn-outline" aria-pressed={tab === 'saya'} onClick={() => setTab('saya')}>
            Pengajuan Saya
          </button>
          <button type="button" className="btn-outline" aria-pressed={tab === 'persetujuan'} onClick={() => setTab('persetujuan')}>
            Persetujuan
          </button>
          {bisaLihat && (
            <button type="button" className="btn-outline" aria-pressed={tab === 'manajer'} onClick={() => setTab('manajer')}>
              Ajukan untuk Karyawan
            </button>
          )}
        </div>
      )}

      {flash && <div className="success" role="status">{flash}</div>}

      {tab === 'manajer' ? (
        <AjukanUntukKaryawan onSaved={(msg) => setFlash(msg)} />
      ) : (
        <>
          {state.error && <div className="alert" role="alert">{state.error}</div>}
          {loading ? (
            <div className="card empty" role="status">Memuat data…</div>
          ) : (
            !state.error && (
              <DataTable
                columns={tab === 'persetujuan' ? KOLOM_PERSETUJUAN : KOLOM_SAYA}
                rows={state.rows}
                actions={aksi}
                sortAwal={{ key: 'tanggal', dir: -1 }}
              />
            )
          )}
        </>
      )}

      {lihat && <DetailLembur row={lihat} onClose={() => setLihat(null)} />}

      {ajukan && (
        <AjukanModal
          onClose={() => setAjukan(false)}
          onSaved={(msg) => {
            setAjukan(false)
            setFlash(msg)
            muat()
          }}
        />
      )}
    </section>
  )
}

// Detail satu pengajuan, untuk direview. Hanya membaca.
function DetailLembur({ row, onClose }) {
  const baris = [
    ['Kode', row.kode],
    ['Nama', row.nama],
    ['Divisi', row.divisi],
    ['Jabatan', row.jabatan],
    ['Tanggal', row.tanggal],
    ['Jam', row.jam],
    ['Hari', row.hari],
    ['Status', row.status],
    row.konteks ? ['Tujuan Lembur', row.konteks] : ['Diajukan oleh', row.diajukan_oleh],
    ['Diputus oleh', row.diputus_oleh],
  ]
  return (
    <Modal
      title="Detail Pengajuan Lembur"
      onClose={onClose}
      footer={<button type="button" className="btn-outline" onClick={onClose}>Tutup</button>}
    >
      <dl style={{ display: 'grid', gridTemplateColumns: 'max-content 1fr', gap: '8px 20px', margin: 0 }}>
        {baris.map(([label, nilai]) => (
          <div key={label} style={{ display: 'contents' }}>
            <dt className="muted">{label}</dt>
            <dd style={{ margin: 0, fontWeight: 500, overflowWrap: 'anywhere' }}>{nilai || '–'}</dd>
          </div>
        ))}
      </dl>
    </Modal>
  )
}

// Pengajuan mandiri: tanggal dan jam. Nama, divisi, dan jabatan diambil dari akun di server.
function AjukanModal({ onClose, onSaved }) {
  const [tanggal, setTanggal] = useState('')
  const [jam, setJam] = useState('')
  const [info, setInfo] = useState(null) // { hari_libur, maks_jam }
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (!tanggal) return undefined
    let alive = true
    api
      .lemburHari(tanggal)
      .then((d) => alive && setInfo(d))
      .catch((e) => {
        if (alive) {
          setInfo(null)
          setError(e.message)
        }
      })
    return () => {
      alive = false
    }
  }, [tanggal])

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    const n = Number(jam)
    if (info && n > info.maks_jam) {
      setError(`Lembur pada ${info.hari_libur ? 'hari libur' : 'hari kerja'} maksimal ${info.maks_jam} jam.`)
      return
    }
    setSaving(true)
    try {
      await api.ajukanLembur({ tanggal, jam: n })
      onSaved('Pengajuan lembur dikirim. Menunggu persetujuan Manajer SDM.')
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  return (
    <Modal
      title="Ajukan Lembur"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="lembur-form" className="btn-primary" disabled={saving} aria-busy={saving}>
            {saving ? 'Mengirim…' : 'Kirim Pengajuan'}
          </button>
        </>
      }
    >
      <form id="lembur-form" className="form-grid" onSubmit={onSubmit}>
        {error && <div className="alert" role="alert">{error}</div>}
        <label htmlFor="lembur-tanggal">
          <span>Tanggal <span className="req">*</span></span>
          <InputTanggal id="lembur-tanggal" name="tanggal" value={tanggal} onChange={setTanggal} required />
        </label>
        {info && (
          <p className="muted">
            {info.hari_libur ? 'Hari libur' : 'Hari kerja'}: maksimal {info.maks_jam} jam.
          </p>
        )}
        <label htmlFor="lembur-jam">
          <span>Jumlah jam <span className="req">*</span></span>
          <input id="lembur-jam" name="jam" type="number" inputMode="decimal" step="0.5" min="0.5" value={jam} onChange={(e) => setJam(e.target.value)} required />
        </label>
      </form>
    </Modal>
  )
}

// Manajer SDM mencatat lembur untuk banyak karyawan sekaligus (mode batch). Pilih Divisi, lalu Jabatan,
// lalu karyawan. Tanggal dan jam diisi sekali untuk semua karyawan yang dipilih. Langsung disetujui.
function AjukanUntukKaryawan({ onSaved }) {
  const [karyawan, setKaryawan] = useState([])
  const [pilih, setPilih] = useState({}) // kode → { kode, nama }
  const [tanggal, setTanggal] = useState('')
  const [jam, setJam] = useState('')
  const [info, setInfo] = useState(null) // { hari_libur, maks_jam }
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  const [konteks, setKonteks] = useState('')
  const [versi, setVersi] = useState(0) // dinaikkan setiap batch tersimpan, agar daftar batch dimuat ulang

  useEffect(() => {
    let alive = true
    api
      .master('karyawan')
      .then((d) => alive && setKaryawan(d.rows || []))
      .catch((e) => alive && setError(e.message))
    return () => {
      alive = false
    }
  }, [])

  useEffect(() => {
    if (!tanggal) return undefined
    let alive = true
    api
      .lemburHari(tanggal)
      .then((d) => alive && setInfo(d))
      .catch((e) => {
        if (alive) {
          setInfo(null)
          setError(e.message)
        }
      })
    return () => {
      alive = false
    }
  }, [tanggal])

  // Karyawan selain nonaktif tampil dalam pohon Divisi → Jabatan → Karyawan. Yang nonaktif tidak bisa dicatat lembur.
  const tampil = karyawan.filter((k) => k.status !== 'Nonaktif')

  const tambah = (list) =>
    setPilih((p) => {
      const next = { ...p }
      list.forEach((k) => {
        if (!next[k.kode]) next[k.kode] = { kode: k.kode, nama: k.nama, jabatan: k.jabatan }
      })
      return next
    })

  const lepas = (kode) =>
    setPilih((p) => {
      const next = { ...p }
      delete next[kode]
      return next
    })

  const lepasBanyak = (list) =>
    setPilih((p) => {
      const next = { ...p }
      list.forEach((k) => delete next[k.kode])
      return next
    })

  const daftarPilih = Object.values(pilih).sort((a, b) => a.nama.localeCompare(b.nama, 'id'))

  const simpan = async (e) => {
    e.preventDefault()
    setError('')
    if (daftarPilih.length === 0) {
      setError('Pilih minimal satu karyawan.')
      return
    }
    if (!konteks.trim()) {
      setError('Isi tujuan lembur, yaitu untuk keperluan apa lembur ini.')
      return
    }
    if (!tanggal) {
      setError('Isi tanggal lembur.')
      return
    }
    const n = Number(jam)
    if (!(n > 0)) {
      setError('Isi jumlah jam lembur.')
      return
    }
    if (info && n > info.maks_jam) {
      setError(`Lembur pada ${info.hari_libur ? 'hari libur' : 'hari kerja'} maksimal ${info.maks_jam} jam.`)
      return
    }
    setSaving(true)
    try {
      await api.lemburManajer(daftarPilih.map((k) => ({ karyawan: k.kode, tanggal, jam: n })), konteks.trim())
      setPilih({})
      setKonteks('')
      setVersi((v) => v + 1)
      onSaved(`Lembur tercatat untuk ${daftarPilih.length} karyawan.`)
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <>
    <form onSubmit={simpan} className="form-grid">
      {error && <div className="alert" role="alert">{error}</div>}

      <div style={BARIS_TIGA}>
        <div style={KOLOM}>
        <fieldset>
          <legend>Pilih karyawan ({tampil.length} tampil)</legend>
          <div style={PANEL_PILIH_GULIR}>
          <KaryawanTree
            karyawan={tampil}
            terpilih={new Set(Object.keys(pilih))}
            onPilih={(list, on) => (on ? tambah(list) : lepasBanyak(list))}
          />
          </div>
        </fieldset>
        </div>
        <div style={KOLOM}>
        <fieldset>
          <legend>Karyawan yang dipilih ({daftarPilih.length})</legend>
          {daftarPilih.length === 0 ? (
            <p className="muted">Belum ada karyawan yang dipilih.</p>
          ) : (
            <div style={DAFTAR_PILIH}>
              {daftarPilih.map((k) => (
                <div key={k.kode} style={BARIS_PILIH}>
                  <span style={{ fontWeight: 500 }}>{k.nama}</span>
                  <span className="muted">{k.jabatan || '–'}</span>
                  <button type="button" className="btn-small danger" onClick={() => lepas(k.kode)}>Lepas</button>
                </div>
              ))}
            </div>
          )}
        </fieldset>
        </div>
        <div style={KOLOM}>
        <fieldset>
          <legend>Tujuan lembur, tanggal, dan jam untuk semua karyawan di atas</legend>
          <label htmlFor="lembur-konteks-batch">
            <span>Tujuan Lembur <span className="req">*</span></span>
            <input id="lembur-konteks-batch" name="konteks" type="text" maxLength={200} value={konteks} onChange={(e) => setKonteks(e.target.value)} required />
          </label>
          <label htmlFor="lembur-tanggal-batch">
            <span>Tanggal <span className="req">*</span></span>
            <InputTanggal id="lembur-tanggal-batch" name="tanggal" value={tanggal} onChange={setTanggal} required />
          </label>
          {info && (
            <p className="muted">
              {info.hari_libur ? 'Hari libur' : 'Hari kerja'}: maksimal {info.maks_jam} jam.
            </p>
          )}
          <label htmlFor="lembur-jam-batch">
            <span>Jumlah jam <span className="req">*</span></span>
            <input id="lembur-jam-batch" name="jam" type="number" inputMode="decimal" step="0.5" min="0.5" value={jam} onChange={(e) => setJam(e.target.value)} required />
          </label>
        </fieldset>
        </div>
      </div>

      <div className="row-actions">
        <button type="submit" className="btn-primary" disabled={saving || daftarPilih.length === 0} aria-busy={saving}>
          {saving ? 'Menyimpan…' : 'Simpan Lembur'}
        </button>
      </div>
    </form>
      <DaftarBatch versi={versi} />
    </>
  )
}

// Daftar pengajuan batch yang sudah dicatat, dengan jumlah karyawan dan tombol untuk melihat daftarnya.
function DaftarBatch({ versi }) {
  const [state, setState] = useState({ v: -1, rows: [], error: '' }) // v: versi yang datanya sudah dimuat
  const [preview, setPreview] = useState(null)
  const loading = state.v !== versi

  useEffect(() => {
    let alive = true
    api
      .lemburBatch()
      .then((d) => alive && setState({ v: versi, rows: d.rows || [], error: '' }))
      .catch((e) => alive && setState({ v: versi, rows: [], error: e.message }))
    return () => {
      alive = false
    }
  }, [versi])

  return (
    <>
      <fieldset style={{ marginTop: '1rem' }}>
        <legend>Pengajuan batch yang sudah dicatat</legend>
        {loading ? (
          <p className="muted" role="status">Memuat data…</p>
        ) : state.error ? (
          <div className="alert" role="alert">{state.error}</div>
        ) : (
          <DataTable
            columns={KOLOM_BATCH}
            rows={state.rows}
            actions={(row) => (
              <button type="button" className="btn-small" onClick={() => setPreview(row)}>Lihat karyawan</button>
            )}
            sortAwal={{ key: 'tanggal', dir: -1 }}
          />
        )}
      </fieldset>
      {preview && <PreviewBatch row={preview} onClose={() => setPreview(null)} />}
    </>
  )
}

// Preview: daftar karyawan yang ikut dalam satu pengajuan batch. Hanya membaca.
function PreviewBatch({ row, onClose }) {
  return (
    <Modal
      title="Karyawan pada pengajuan batch"
      onClose={onClose}
      footer={<button type="button" className="btn-outline" onClick={onClose}>Tutup</button>}
    >
      <p className="muted">
        {row.konteks} · {row.tanggal} · {row.jam} jam · {row.jumlah} karyawan
      </p>
      <DataTable columns={KOLOM_PREVIEW} rows={row.karyawan || []} sortAwal={{ key: 'nama', dir: 1 }} />
    </Modal>
  )
}
