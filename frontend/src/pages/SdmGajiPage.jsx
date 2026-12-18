import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import DataTable from '../components/DataTable'
import InputTanggal from '../components/InputTanggal'
import Modal from '../components/Modal'
import RupiahInput from '../components/RupiahInput'
import Rupiah from '../components/Rupiah'
import { formatCell } from '../format.jsx'
import SlipGaji from '../components/SlipGaji'

const BULAN = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember']

// "2026-12" -> "Desember 2026"
const periodeTeks = (ym) => {
  if (!ym) return '–'
  const [y, m] = ym.split('-')
  return `${BULAN[Number(m) - 1]} ${y}`
}

// Pembagian total gaji (sama dengan backend sdmdata.BagikanTotal): pokok 65%, jabatan 20%, makan 8%, sisanya transport.
function bagikanTotal(total) {
  const n = Math.max(0, Math.round(Number(total) || 0))
  const pokok = Math.round(n * 0.65)
  const jabatan = Math.round(n * 0.2)
  const makan = Math.round(n * 0.08)
  return { pokok, jabatan, makan, transport: n - pokok - jabatan - makan }
}

const KOLOM_PERIODE = [
  { key: 'periode_teks', label: 'Periode' },
  { key: 'tanggal_submit', label: 'Tanggal Submit' },
]

const KOLOM_SLIP = [
  { key: 'nip', label: 'NIP' },
  { key: 'nama', label: 'Nama' },
  { key: 'jabatan', label: 'Jabatan' },
  { key: 'departemen', label: 'Departemen' },
  { key: 'gaji_bersih', label: 'Gaji Bersih', type: 'rupiah' },
]

const KOLOM_MASTER = [
  { key: 'nip', label: 'NIP' },
  { key: 'nama', label: 'Nama' },
  { key: 'no_rekening', label: 'No. Rekening' },
  { key: 'status_kerja', label: 'Status Kerja' },
  { key: 'total', label: 'Total Gaji', type: 'rupiah' },
  { key: 'pkwt_awal', label: 'Tanggal Awal PKWT', type: 'date' },
  { key: 'pkwt_akhir', label: 'Tanggal Akhir PKWT', type: 'date' },
]

// SDM › Slip Gaji: tabel periode yang sudah disubmit. Tiap periode dibuka untuk melihat slip tiap karyawan.
// Di bawah tabel periode ada data total gaji karyawan (sumber pembagian). Hanya Admin SDM yang bisa membuka halaman ini (diatur di roles.go).
export default function SdmGajiPage({ menu, sub }) {
  const { user } = useAuth()
  const kelola = user.kelola || (user.kelola_data || []).includes('gaji')
  const [daftarPeriode, setDaftarPeriode] = useState({ loading: true, rows: [], error: '' })
  const [terbuka, setTerbuka] = useState('')
  const [slips, setSlips] = useState({ periode: '', rows: [], error: '' })
  const [master, setMaster] = useState({ loading: true, rows: [], error: '' })
  const [slip, setSlip] = useState(null)
  const [lihat, setLihat] = useState(null)
  const [ubah, setUbah] = useState(null)
  const [flash, setFlash] = useState('')

  useEffect(() => {
    if (!flash) return
    const t = setTimeout(() => setFlash(''), 4000)
    return () => clearTimeout(t)
  }, [flash])

  useEffect(() => {
    let alive = true
    api
      .periodeMaster()
      .then((d) => alive && setDaftarPeriode({ loading: false, rows: d.rows.filter((p) => p.status === 'submit'), error: '' }))
      .catch((e) => alive && setDaftarPeriode({ loading: false, rows: [], error: e.message }))
    return () => {
      alive = false
    }
  }, [])

  useEffect(() => {
    if (!terbuka) return
    let alive = true
    api
      .slipGaji(terbuka)
      .then((d) => alive && setSlips({ periode: terbuka, rows: d.rows, error: '' }))
      .catch((e) => alive && setSlips({ periode: terbuka, rows: [], error: e.message }))
    return () => {
      alive = false
    }
  }, [terbuka])

  const loadMaster = useCallback(() => {
    let alive = true
    api
      .sdmGaji()
      .then((d) => alive && setMaster({ loading: false, rows: d.rows, error: '' }))
      .catch((e) => alive && setMaster({ loading: false, rows: [], error: e.message }))
    return () => {
      alive = false
    }
  }, [])

  useEffect(loadMaster, [loadMaster])

  const periodeRows = useMemo(
    () => daftarPeriode.rows.map((p) => ({ ...p, periode_teks: periodeTeks(p.periode), tanggal_submit: p.tanggal_submit || '–' })),
    [daftarPeriode.rows],
  )

  const actionsPeriode = (row) => (
    <div className="row-actions">
      <button type="button" className="btn-small" onClick={() => setTerbuka(row.periode)}>Buka</button>
    </div>
  )

  const actionsSlip = (row) => (
    <div className="row-actions">
      <button type="button" className="btn-small" onClick={() => setSlip(row)}>Slip Gaji</button>
    </div>
  )

  const actionsMaster = (row) => (
    <div className="row-actions">
      <button type="button" className="btn-small" onClick={() => setLihat(row)}>Lihat</button>
      {kelola && <button type="button" className="btn-small" onClick={() => setUbah(row)}>Ubah</button>}
    </div>
  )

  const b = lihat ? bagikanTotal(lihat.total) : null
  const slipLoading = terbuka && slips.periode !== terbuka

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <div className="page-head">
        <h2>{terbuka ? `Slip Gaji ${periodeTeks(terbuka)}` : sub.label}</h2>
      </div>
      {flash && <div className="success" role="status">{flash}</div>}

      {terbuka ? (
        <>
          <div className="row-actions">
            <button type="button" className="btn-outline" onClick={() => setTerbuka('')}>← Daftar Periode</button>
          </div>
          {slipLoading ? (
            <div className="card empty" role="status">Memuat data…</div>
          ) : slips.error ? (
            <div className="alert" role="alert">{slips.error}</div>
          ) : slips.rows.length === 0 ? (
            <div className="card empty">Belum ada slip untuk periode ini.</div>
          ) : (
            <DataTable columns={KOLOM_SLIP} rows={slips.rows} actions={actionsSlip} className="tabel-slip" />
          )}
        </>
      ) : (
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 16, alignItems: 'flex-start' }}>
          <div style={{ flex: '1 1 320px', minWidth: 0 }}>
          <h3>Daftar Periode</h3>
          {daftarPeriode.loading ? (
            <div className="card empty" role="status">Memuat data…</div>
          ) : daftarPeriode.error ? (
            <div className="alert" role="alert">{daftarPeriode.error}</div>
          ) : periodeRows.length === 0 ? (
            <div className="card empty">Belum ada periode yang disubmit. Slip dibuat setelah Manajer SDM menekan Submit di Periode Gaji.</div>
          ) : (
            <DataTable columns={KOLOM_PERIODE} rows={periodeRows} actions={actionsPeriode} className="tabel-periode" />
          )}

          </div>
          <div style={{ flex: '2 1 480px', minWidth: 0 }}>
          <h3>Data Total Gaji Karyawan</h3>
          {master.loading ? (
            <div className="card empty" role="status">Memuat data…</div>
          ) : master.error ? (
            <div className="alert" role="alert">{master.error}</div>
          ) : (
            <DataTable columns={KOLOM_MASTER} rows={master.rows} actions={actionsMaster} className="tabel-gaji" />
          )}
          </div>
        </div>
      )}

      {slip && <SlipModal row={slip} periode={terbuka} onClose={() => setSlip(null)} />}

      {lihat && (
        <Modal
          title={`Gaji ${lihat.nama}`}
          onClose={() => setLihat(null)}
          footer={<button type="button" className="btn-outline" onClick={() => setLihat(null)}>Tutup</button>}
        >
          <div className="gaji-lihat">
            <section>
              <h4>Karyawan</h4>
              <dl>
                <div className="gaji-baris"><dt>NIP</dt><dd>{lihat.nip || '–'}</dd></div>
                <div className="gaji-baris"><dt>Nama</dt><dd>{lihat.nama}</dd></div>
                <div className="gaji-baris"><dt>Status Kerja</dt><dd>{lihat.status_kerja || '–'}</dd></div>
                <div className="gaji-baris"><dt>No. Rekening</dt><dd>{lihat.no_rekening || '–'}</dd></div>
              </dl>
            </section>
            <section>
              <h4>Rincian Gaji</h4>
              <dl>
                <div className="gaji-baris"><dt>Gaji Pokok (65%)</dt><dd><Rupiah value={b.pokok} /></dd></div>
                <div className="gaji-baris"><dt>Tunjangan Jabatan (20%)</dt><dd><Rupiah value={b.jabatan} /></dd></div>
                <div className="gaji-baris"><dt>Tunjangan Makan (8%)</dt><dd><Rupiah value={b.makan} /></dd></div>
                <div className="gaji-baris"><dt>Tunjangan Transport (7%)</dt><dd><Rupiah value={b.transport} /></dd></div>
                <div className="gaji-baris gaji-total"><dt>Total Gaji</dt><dd><Rupiah value={lihat.total} /></dd></div>
              </dl>
            </section>
            <section>
              <h4>Masa PKWT</h4>
              <dl>
                <div className="gaji-baris"><dt>Tanggal Awal PKWT</dt><dd>{formatCell(lihat.pkwt_awal, 'date')}</dd></div>
                <div className="gaji-baris"><dt>Tanggal Akhir PKWT</dt><dd>{formatCell(lihat.pkwt_akhir, 'date')}</dd></div>
              </dl>
            </section>
          </div>
        </Modal>
      )}

      {ubah && (
        <UbahGajiModal
          row={ubah}
          onClose={() => setUbah(null)}
          onSaved={(msg) => {
            setUbah(null)
            setFlash(msg)
            setMaster((m) => ({ ...m, loading: true }))
            loadMaster()
          }}
        />
      )}
    </section>
  )
}

// Slip gaji satu karyawan untuk periode yang sudah disubmit. Data diambil dari salinan slip, bukan data berjalan.
// Cetak menyalin slip ke jendela cetak tersembunyi, lalu membuka dialog cetak.
export function SlipModal({ row, periode, onClose }) {
  const slipRef = useRef(null)
  const bulan = periode ? periodeTeks(periode) : ''
  // SlipGaji membaca bagian tambahan dengan nama lama; salinan slip memakai nama kolom backend.
  const tambahan = {
    bonus: row.bonus,
    lembur: row.lembur,
    potongan_terlambat: row.potongan_absensi,
    potongan_manual: row.potongan_lainnya,
  }

  const cetak = () => {
    const judul = `Slip Gaji ${row.nama} ${bulan}`
    // Tanggal Bayar pada hasil cetak = tanggal hari cetak dilakukan.
    const salinan = slipRef.current.cloneNode(true)
    const tanggalEl = salinan.querySelector('[data-tanggal-cetak]')
    if (tanggalEl) tanggalEl.textContent = new Date().toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })
    // Hanya aturan layar yang disalin: aturan @media print milik fitur lain (mis. cetak simulasi) ikut menyembunyikan isi jendela ini.
    const gaya = [...document.styleSheets]
      .map((sheet) => {
        try {
          return [...sheet.cssRules]
            .filter((r) => !(r instanceof CSSMediaRule && r.media.mediaText.includes('print')))
            .map((r) => r.cssText)
            .join('\n')
        } catch {
          return ''
        }
      })
      .map((css) => `<style>${css}</style>`)
      .join('')
    const frame = document.createElement('iframe')
    frame.setAttribute('aria-hidden', 'true')
    frame.style.cssText = 'position:fixed;width:0;height:0;border:0;right:0;bottom:0'
    document.body.appendChild(frame)
    const doc = frame.contentDocument
    doc.open()
    doc.write(`<!doctype html><html lang="id"><head><meta charset="utf-8"><title>${judul}</title>${gaya}` +
      '<style>@page { size: A4; margin: 12mm; } body { margin: 0; background: #fff; } .slip-layar { border: 0; border-radius: 0; padding: 0; } .slip-layar * { -webkit-print-color-adjust: exact; print-color-adjust: exact; }</style>' +
      // Alamat logo dibuat absolut: jendela cetak tidak punya alamat dasar aplikasi.
      `</head><body>${salinan.outerHTML.replaceAll('src="/logo-koperasi.jpg"', `src="${location.origin}/logo-koperasi.jpg"`)}</body></html>`)
    doc.close()
    const win = frame.contentWindow
    const hapus = () => frame.remove()
    win.addEventListener('afterprint', hapus)
    // Beri waktu bagi stylesheet untuk termuat sebelum dialog cetak dibuka.
    setTimeout(() => {
      win.focus()
      win.print()
    }, 300)
  }

  return (
    <Modal
      wide
      title={`Slip Gaji ${row.nama}`}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Tutup</button>
          <button type="button" className="btn-primary" onClick={cetak}>Cetak / Simpan PDF</button>
        </>
      }
    >
      <p className="hint">Periode {bulan}. Slip dibuat saat periode disubmit dan tidak berubah setelahnya.</p>
      <div ref={slipRef}>
        <SlipGaji row={row} periode={periode} tambahan={tambahan} />
      </div>
    </Modal>
  )
}

function UbahGajiModal({ row, onClose, onSaved }) {
  const [total, setTotal] = useState(String(row.total ?? ''))
  const [pkwtAwal, setPkwtAwal] = useState(row.pkwt_awal ?? '')
  const [pkwtAkhir, setPkwtAkhir] = useState(row.pkwt_akhir ?? '')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  const b = bagikanTotal(total)

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSaving(true)
    try {
      await api.ubahGaji(row.kode, {
        total: Number(total || 0),
        pkwt_awal: pkwtAwal,
        pkwt_akhir: pkwtAkhir,
      })
      onSaved(`Data gaji ${row.nama} berhasil disimpan. Perubahan ini hanya berlaku untuk periode yang belum disubmit.`)
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  return (
    <Modal
      title={`Ubah Gaji ${row.nama}`}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="gaji-form" className="btn-primary" disabled={saving} aria-busy={saving}>
            {saving ? 'Menyimpan…' : 'Simpan'}
          </button>
        </>
      }
    >
      <form id="gaji-form" className="form-grid" onSubmit={onSubmit}>
        {error && <div className="alert" role="alert">{error}</div>}
        <label htmlFor="gaji-total">
          <span>Total Gaji (Rp)</span>
          <RupiahInput id="gaji-total" value={total} onChange={setTotal} />
        </label>
        <div className="hint" aria-live="polite">
          <div>Dibagi otomatis:</div>
          <div style={{ display: 'grid', gridTemplateColumns: 'max-content max-content max-content', columnGap: 8, rowGap: 2, marginTop: 4 }}>
            <span>Gaji Pokok (65%)</span><span>:</span><span style={{ textAlign: 'right' }}><Rupiah value={b.pokok} /></span>
            <span>Tunjangan Jabatan (20%)</span><span>:</span><span style={{ textAlign: 'right' }}><Rupiah value={b.jabatan} /></span>
            <span>Tunjangan Makan (8%)</span><span>:</span><span style={{ textAlign: 'right' }}><Rupiah value={b.makan} /></span>
            <span>Tunjangan Transport (7%)</span><span>:</span><span style={{ textAlign: 'right' }}><Rupiah value={b.transport} /></span>
          </div>
        </div>
        <label htmlFor="gaji-pkwt-awal">
          <span>Tanggal Awal PKWT</span>
          <InputTanggal id="gaji-pkwt-awal" name="pkwt_awal" value={pkwtAwal} onChange={setPkwtAwal} />
        </label>
        <label htmlFor="gaji-pkwt-akhir">
          <span>Tanggal Akhir PKWT</span>
          <InputTanggal id="gaji-pkwt-akhir" name="pkwt_akhir" value={pkwtAkhir} min={pkwtAwal || undefined} onChange={setPkwtAkhir} />
        </label>
      </form>
    </Modal>
  )
}
