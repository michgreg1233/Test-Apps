import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import Modal from '../components/Modal'
import Rupiah from '../components/Rupiah'
import { formatRupiah } from '../format.jsx'
import RupiahInput from '../components/RupiahInput'

const namaBulan = (periode) =>
  new Date(`${periode}-01T00:00:00Z`).toLocaleDateString('id-ID', { month: 'long', year: 'numeric', timeZone: 'UTC' })

const BULAN_ANGKA = Array.from({ length: 12 }, (_, i) => i + 1)

// Jumlah kolom tabel periode gaji (tanpa kolom aksi); kolom aksi ditambah bila ada.
const kolomTabel = (adaAksi) => 14 + (adaAksi ? 1 : 0)

// SDM › Periode Gaji: daftar periode gaji. Satu periode dibuka untuk diisi (lembur, potongan),
// lalu dicetak sebagai ringkasan atau disubmit. Submit mengunci periode dan membuat slip semua karyawan.
export default function SdmPeriodeGajiPage({ menu, sub }) {
  const { user } = useAuth()
  const kelola = user.kelola || (user.kelola_data || []).includes('gaji')
  const [terpilih, setTerpilih] = useState(null)
  const [flash, setFlash] = useState('')
  const [reload, setReload] = useState(0)

  useEffect(() => {
    if (!flash) return
    const t = setTimeout(() => setFlash(''), 4000)
    return () => clearTimeout(t)
  }, [flash])

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <div className="page-head">
        <h2>{terpilih ? namaBulan(terpilih) : sub.label}</h2>
        {!terpilih && kelola && <BuatPeriodeButton onBuat={(periode) => { setReload((n) => n + 1); setTerpilih(periode) }} />}
      </div>
      {flash && <div className="success" role="status">{flash}</div>}
      {terpilih ? (
        <PeriodeDetail
          key={terpilih}
          periode={terpilih}
          kelola={kelola}
          onKembali={() => { setReload((n) => n + 1); setTerpilih(null) }}
          onFlash={setFlash}
        />
      ) : (
        <DaftarPeriode key={reload} kelola={kelola} onBuka={setTerpilih} />
      )}
    </section>
  )
}

// Daftar periode gaji: status draf atau sudah disubmit.
function DaftarPeriode({ onBuka }) {
  const [state, setState] = useState({ loading: true, rows: [], error: '' })

  useEffect(() => {
    let alive = true
    api
      .periodeMaster()
      .then((d) => alive && setState({ loading: false, rows: d.rows, error: '' }))
      .catch((e) => alive && setState({ loading: false, rows: [], error: e.message }))
    return () => {
      alive = false
    }
  }, [])

  if (state.loading) return <div className="card empty" role="status">Memuat data…</div>
  if (state.error) return <div className="alert" role="alert">{state.error}</div>
  return (
    <div className="card table-card">
      <div className="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Periode</th>
              <th>Status</th>
              <th>Tanggal Submit</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {state.rows.length === 0 && (
              <tr><td colSpan={4} className="empty-row">Belum ada periode gaji. Klik Buat Periode untuk memulai.</td></tr>
            )}
            {state.rows.map((p) => (
              <tr key={p.periode}>
                <td>{namaBulan(p.periode)}</td>
                <td><span className={p.status === 'submit' ? 'pill ok' : 'pill warn'}>{p.status === 'submit' ? 'Sudah disubmit' : 'Draf'}</span></td>
                <td>{p.tanggal_submit || '–'}</td>
                <td>
                  <div className="row-actions">
                    <button type="button" className="btn-small" onClick={() => onBuka(p.periode)}>Buka</button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}

// Tombol Buat Periode: memilih bulan dan tahun, lalu membuka periode baru.
function BuatPeriodeButton({ onBuat }) {
  const [open, setOpen] = useState(false)
  const [bulan, setBulan] = useState(() => new Date().getMonth() + 1)
  const [tahun, setTahun] = useState(() => new Date().getFullYear())
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSaving(true)
    try {
      await api.buatPeriode(Number(bulan), Number(tahun))
      setOpen(false)
      onBuat(`${tahun}-${String(bulan).padStart(2, '0')}`)
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  return (
    <>
      <button type="button" className="btn-primary" onClick={() => setOpen(true)}>Buat Periode</button>
      {open && (
        <Modal
          title="Buat Periode Gaji"
          onClose={() => setOpen(false)}
          footer={
            <>
              <button type="button" className="btn-outline" onClick={() => setOpen(false)}>Batal</button>
              <button type="submit" form="buat-periode-form" className="btn-primary" disabled={saving} aria-busy={saving}>
                {saving ? 'Membuat…' : 'Buat'}
              </button>
            </>
          }
        >
          <form id="buat-periode-form" className="form-grid" onSubmit={onSubmit}>
            {error && <div className="alert" role="alert">{error}</div>}
            <label htmlFor="periode-bulan">
              <span>Bulan</span>
              <select id="periode-bulan" value={bulan} onChange={(e) => setBulan(e.target.value)}>
                {BULAN_ANGKA.map((b) => (
                  <option key={b} value={b}>{namaBulan(`2000-${String(b).padStart(2, '0')}`).split(' ')[0]}</option>
                ))}
              </select>
            </label>
            <label htmlFor="periode-tahun">
              <span>Tahun</span>
              <input id="periode-tahun" type="number" min="2000" max="2100" value={tahun} onChange={(e) => setTahun(e.target.value)} />
            </label>
          </form>
        </Modal>
      )}
    </>
  )
}

// Isi satu periode: tabel seluruh karyawan. Setelah disubmit hanya bisa dilihat dan dicetak.
function PeriodeDetail({ periode, kelola, onKembali, onFlash }) {
  const [state, setState] = useState({ periode: '', rows: [], total: null, status: '', error: '' })
  const loading = state.periode !== periode
  const [ubah, setUbah] = useState(null)
  const [konfirmasi, setKonfirmasi] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [submitError, setSubmitError] = useState('')
  const terkunci = state.status === 'submit'

  const load = useCallback(() => {
    let alive = true
    api
      .periodeGaji(periode)
      .then((d) => alive && setState({ periode, rows: d.rows, total: d.total, status: d.status, error: '' }))
      .catch((e) => alive && setState({ periode, rows: [], total: null, status: '', error: e.message }))
    return () => {
      alive = false
    }
  }, [periode])

  useEffect(load, [load])

  const cetak = () => cetakRingkasan(periode, state.rows, state.total)

  const submit = async () => {
    setSubmitError('')
    setSubmitting(true)
    try {
      const d = await api.submitPeriode(periode)
      setKonfirmasi(false)
      onFlash(`Periode ${namaBulan(periode)} sudah disubmit dan terkunci. ${d.jumlah_slip} slip gaji dibuat.`)
      load()
    } catch (err) {
      setSubmitError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <>
      <div className="row-actions">
        <button type="button" className="btn-outline" onClick={onKembali}>← Daftar Periode</button>
        {!loading && !state.error && (
          <span className={terkunci ? 'pill ok' : 'pill warn'}>{terkunci ? 'Sudah disubmit, terkunci' : 'Draf'}</span>
        )}
      </div>
      {loading ? (
        <div className="card empty" role="status">Memuat data…</div>
      ) : state.error ? (
        <div className="alert" role="alert">{state.error}</div>
      ) : (
        <>
          <div className="card table-card">
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Nama</th>
                    <th>NIP</th>
                    <th className="num">Gaji Pokok</th>
                    <th className="num">Tunjangan</th>
                    <th className="num">Tunj. Komunikasi</th>
                    <th className="num">Lembur</th>
                    <th className="num">Terlambat</th>
                    <th className="num">BPJS Kesehatan</th>
                    <th className="num">BPJS Ketenagakerjaan</th>
                    <th className="num">PPh</th>
                    <th className="num">Iuran</th>
                    <th className="num">Potongan Pinjaman</th>
                    <th className="num">Potongan Absensi &amp; Manual</th>
                    <th className="num">Gaji Bersih</th>
                    {kelola && !terkunci && <th />}
                  </tr>
                </thead>
                <tbody>
                  {state.rows.length === 0 && (
                    <tr><td colSpan={kolomTabel(kelola && !terkunci)} className="empty-row">Belum ada karyawan.</td></tr>
                  )}
                  {state.rows.map((r) => (
                    <tr key={r.kode}>
                      <td>{r.nama}</td>
                      <td>{r.nip || '–'}</td>
                      <td className="num"><Rupiah nolTanpaRp value={r.gaji_pokok} /></td>
                      <td className="num"><Rupiah nolTanpaRp value={r.tunjangan} /></td>
                      <td className="num"><Rupiah nolTanpaRp value={r.tunj_komunikasi} /></td>
                      <td className="num"><Rupiah nolTanpaRp value={r.lembur} /></td>
                      <td className="num">{r.terlambat > 0 ? `${r.terlambat}×` : '–'}</td>
                      <td className="num"><Rupiah nolTanpaRp value={r.bpjs_kesehatan} /></td>
                      <td className="num"><Rupiah nolTanpaRp value={r.bpjs_ketenagakerjaan} /></td>
                      <td className="num"><Rupiah nolTanpaRp value={r.pph} /></td>
                      <td className="num"><Rupiah nolTanpaRp value={r.iuran} /></td>
                      <td className="num"><Rupiah nolTanpaRp value={r.potongan_pinjaman} /></td>
                      <td className="num"><Rupiah nolTanpaRp value={r.potongan} /></td>
                      <td className="num"><strong><Rupiah nolTanpaRp value={r.gaji_bersih} /></strong></td>
                      {kelola && !terkunci && (
                        <td>
                          <div className="row-actions">
                            <button type="button" className="btn-small" onClick={() => setUbah(r)}>Ubah</button>
                          </div>
                        </td>
                      )}
                    </tr>
                  ))}
                </tbody>
                {state.total && state.rows.length > 0 && (
                  <tfoot>
                    <tr>
                      <th colSpan={2}>Total {namaBulan(periode)}</th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.gaji_pokok} /></th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.tunjangan} /></th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.tunj_komunikasi} /></th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.lembur} /></th>
                      <th />
                      <th className="num"><Rupiah nolTanpaRp value={state.total.bpjs_kesehatan} /></th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.bpjs_ketenagakerjaan} /></th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.pph} /></th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.iuran} /></th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.potongan_pinjaman} /></th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.potongan} /></th>
                      <th className="num"><Rupiah nolTanpaRp value={state.total.gaji_bersih} /></th>
                      {kelola && !terkunci && <th />}
                    </tr>
                  </tfoot>
                )}
              </table>
            </div>
          </div>
          <div className="row-actions">
            <button type="button" className="btn-outline" onClick={cetak} disabled={state.rows.length === 0}>Cetak sebagai PDF</button>
            {kelola && !terkunci && (
              <button type="button" className="btn-primary" onClick={() => setKonfirmasi(true)} disabled={state.rows.length === 0}>Submit</button>
            )}
          </div>
        </>
      )}

      {ubah && (
        <UbahTambahanModal
          row={ubah}
          periode={periode}
          onClose={() => setUbah(null)}
          onSaved={(msg) => {
            setUbah(null)
            onFlash(msg)
            load()
          }}
        />
      )}

      {konfirmasi && (
        <Modal
          title={`Submit Periode ${namaBulan(periode)}`}
          onClose={() => setKonfirmasi(false)}
          footer={
            <>
              <button type="button" className="btn-outline" onClick={() => setKonfirmasi(false)} disabled={submitting}>Batal</button>
              <button type="button" className="btn-primary" onClick={submit} disabled={submitting} aria-busy={submitting}>
                {submitting ? 'Menyimpan…' : 'Submit'}
              </button>
            </>
          }
        >
          {submitError && <div className="alert" role="alert">{submitError}</div>}
          <p>Setelah disubmit, data periode ini terkunci dan tidak bisa diubah. Slip gaji semua karyawan dibuat dari data ini dan bisa dibuka di submenu Slip Gaji.</p>
        </Modal>
      )}
    </>
  )
}

// Cetak ringkasan semua karyawan pada periode ini, dibuka di jendela baru lalu dialog cetak.
function cetakRingkasan(periode, rows, total) {
  const sel = (v) => (v ? formatRupiah(v, true) : '-')
  // Diurutkan per divisi lalu nama; karyawan tanpa divisi di paling bawah.
  const urut = [...rows].sort((a, b) => {
    const da = a.divisi || ''
    const db = b.divisi || ''
    if (!da !== !db) return da ? -1 : 1
    return da.localeCompare(db, 'id') || (a.nama || '').localeCompare(b.nama || '', 'id')
  })
  const baris = urut
    .map((r) => `<tr><td>${r.nama}</td><td>${r.nip || '–'}</td><td>${r.divisi || '–'}</td><td>${r.jabatan || '–'}</td>` +
      `<td class="n">${sel(r.gaji_pokok)}</td><td class="n">${sel(r.tunjangan)}</td><td class="n">${sel(r.tunj_komunikasi)}</td>` +
      `<td class="n">${sel(r.lembur)}</td><td class="n">${r.terlambat > 0 ? `${r.terlambat}×` : '–'}</td>` +
      `<td class="n">${sel(r.bpjs_kesehatan)}</td><td class="n">${sel(r.bpjs_ketenagakerjaan)}</td><td class="n">${sel(r.pph)}</td>` +
      `<td class="n">${sel(r.iuran)}</td><td class="n">${sel(r.potongan_pinjaman)}</td>` +
      `<td class="n">${sel(r.potongan)}</td><td class="n"><b>${sel(r.gaji_bersih)}</b></td></tr>`)
    .join('')
  const html = `<!doctype html><html lang="id"><head><meta charset="utf-8"><title>Ringkasan Gaji ${namaBulan(periode)}</title>
<style>body{font-family:Arial,sans-serif;font-size:10px;margin:12mm}h1{font-size:15px;margin:0 0 8px}
table{width:100%;border-collapse:collapse}th,td{border:1px solid #999;padding:3px 4px}th{background:#eee}
.n{text-align:right;white-space:nowrap}tfoot th{text-align:left}@page{size:A4 landscape;margin:10mm}</style></head><body>
<h1>Ringkasan Gaji ${namaBulan(periode)}</h1>
<table><thead><tr><th>Nama</th><th>NIP</th><th>Divisi</th><th>Jabatan</th><th>Gaji Pokok</th><th>Tunjangan</th><th>Tunj. Komunikasi</th><th>Lembur</th><th>Terlambat</th>` +
  `<th>BPJS Kesehatan</th><th>BPJS Ketenagakerjaan</th><th>PPh</th><th>Iuran</th><th>Potongan Pinjaman</th><th>Potongan Absensi &amp; Manual</th><th>Gaji Bersih</th></tr></thead>
<tbody>${baris}</tbody>
${total ? `<tfoot><tr><th colspan="4">Total</th><th class="n">${sel(total.gaji_pokok)}</th><th class="n">${sel(total.tunjangan)}</th><th class="n">${sel(total.tunj_komunikasi)}</th>` +
  `<th class="n">${sel(total.lembur)}</th><th></th><th class="n">${sel(total.bpjs_kesehatan)}</th>` +
  `<th class="n">${sel(total.bpjs_ketenagakerjaan)}</th><th class="n">${sel(total.pph)}</th><th class="n">${sel(total.iuran)}</th>` +
  `<th class="n">${sel(total.potongan_pinjaman)}</th><th class="n">${sel(total.potongan)}</th><th class="n">${sel(total.gaji_bersih)}</th></tr></tfoot>` : ''}
</table></body></html>`
  const w = window.open('', '_blank')
  if (!w) return
  w.document.write(html)
  w.document.close()
  w.focus()
  setTimeout(() => w.print(), 300)
}

// Potongan yang diisi per karyawan (mengurangi gaji bersih), selain potongan manual dan terlambat.
const POTONGAN_ISIAN = [
  { key: 'bpjs_kesehatan', label: 'BPJS Kesehatan (Rp)' },
  { key: 'bpjs_ketenagakerjaan', label: 'BPJS Ketenagakerjaan (Rp)' },
  { key: 'pph', label: 'PPh (Rp)' },
  { key: 'iuran', label: 'Iuran (Rp)' },
  { key: 'potongan_pinjaman', label: 'Potongan Pinjaman (Rp)' },
]

function UbahTambahanModal({ row, periode, onClose, onSaved }) {
  const [lembur, setLembur] = useState(String(row.lembur ?? ''))
  const [tunjKomunikasi, setTunjKomunikasi] = useState(String(row.tunj_komunikasi ?? ''))
  // Hanya potongan manual yang diubah di sini; potongan terlambat dihitung otomatis dari absensi.
  const [potongan, setPotongan] = useState(String(row.potongan_manual ?? ''))
  const [potonganIsi, setPotonganIsi] = useState(() =>
    Object.fromEntries(POTONGAN_ISIAN.map((f) => [f.key, String(row[f.key] ?? '')])),
  )
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSaving(true)
    try {
      const angka = (v) => Number(v) || 0
      const isi = Object.fromEntries(POTONGAN_ISIAN.map((f) => [f.key, angka(potonganIsi[f.key])]))
      await api.ubahPeriodeGaji(row.kode, periode, {
        tunj_komunikasi: angka(tunjKomunikasi),
        lembur: angka(lembur),
        potongan: angka(potongan),
        ...isi,
      })
      onSaved(`Tunjangan, lembur, dan potongan ${row.nama} untuk ${namaBulan(periode)} berhasil disimpan.`)
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  return (
    <Modal
      title={`Ubah Tunjangan dan Potongan: ${row.nama}`}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="periode-form" className="btn-primary" disabled={saving} aria-busy={saving}>
            {saving ? 'Menyimpan…' : 'Simpan'}
          </button>
        </>
      }
    >
      <form id="periode-form" className="form-grid" onSubmit={onSubmit}>
        {error && <div className="alert" role="alert">{error}</div>}
        <label htmlFor="periode-tunj-komunikasi">
          <span>Tunjangan Komunikasi (Rp)</span>
          <RupiahInput id="periode-tunj-komunikasi" value={tunjKomunikasi} onChange={setTunjKomunikasi} />
          <small className="muted">Menambah gaji bersih.</small>
        </label>
        <label htmlFor="periode-lembur">
          <span>Lembur (Rp)</span>
          <RupiahInput id="periode-lembur" value={lembur} onChange={setLembur} allowNegative />
        </label>
        <label htmlFor="periode-potongan">
          <span>Potongan Manual (Rp)</span>
          <RupiahInput id="periode-potongan" value={potongan} onChange={setPotongan} allowNegative />
          <small className="muted">Isi minus untuk mengurangi potongan.</small>
          <small className="muted">Potongan terlambat ({row.terlambat}×: {row.potongan_terlambat ? formatRupiah(row.potongan_terlambat) : 'tidak ada'}) dihitung otomatis dari absensi.</small>
        </label>
        {POTONGAN_ISIAN.map((f) => (
          <label key={f.key} htmlFor={`periode-${f.key}`}>
            <span>{f.label}</span>
            <RupiahInput
              id={`periode-${f.key}`}
              value={potonganIsi[f.key]}
              onChange={(v) => setPotonganIsi((s) => ({ ...s, [f.key]: v }))}
            />
          </label>
        ))}
        <small className="muted">Potongan BPJS, PPh, iuran, dan pinjaman dikurangkan dari gaji bersih.</small>
      </form>
    </Modal>
  )
}
