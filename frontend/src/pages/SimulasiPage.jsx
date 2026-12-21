import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { useNavigate } from 'react-router-dom'
import { api } from '../api'
import RupiahInput from '../components/RupiahInput'
import HasilTabel from '../components/HasilTabel'
import CetakSimulasi from '../components/CetakSimulasi'
import InputTanggal from '../components/InputTanggal'
import { formatRupiah } from '../format.jsx'
import { snapshotSimulasi } from '../simSnapshot'

// Tenor rekomendasi per produk: bulan dari tanggal input ke tanggal usia lunas produk,
// dibatasi maks tenor produk. 0 bila usia masuk belum terpenuhi. Sama dengan TenorRekomendasi di server.
function bulanAntara(a, b) {
  let m = (b.y - a.y) * 12 + b.m - a.m
  if (b.d < a.d) m--
  return m
}
function tenorRekomendasi(lahir, input, p) {
  if (!lahir || !input) return 0
  const [ly, lm, ld] = lahir.split('-').map(Number)
  const [iy, im, id] = input.split('-').map(Number)
  const dari = { y: ly, m: lm, d: ld }
  const tgl = { y: iy, m: im, d: id }
  if (bulanAntara(dari, tgl) < p.usia_masuk * 12) return 0
  const lunas = new Date(ly + p.usia_lunas, lm - 1, ld)
  let t = bulanAntara(tgl, { y: lunas.getFullYear(), m: lunas.getMonth() + 1, d: lunas.getDate() })
  if (p.maks_tenor > 0 && t > p.maks_tenor) t = p.maks_tenor
  return Math.max(t, 0)
}

// Plafon rekomendasi per produk: plafon terbesar (dibatasi maks plafon bank) yang angsurannya di bawah
// 95% gaji bersih. Angsuran = PMT(rate CBD produk; tenor rekomendasi; plafon).
// Sisa gaji = gaji − angsuran; bila (gaji − sisa gaji) ÷ gaji > 95%, plafon diturunkan.
const BATAS_DBR = 95
function plafonRekomendasi(bank, gaji, produk, n) {
  const maks = Number(produk?.maks_plafon) || Number(bank?.maks_plafon) || 0
  const r = (produk?.rate_cbd || 0) / 1200
  const angsuranBatas = (gaji * BATAS_DBR) / 100
  const pv = r > 0 ? (angsuranBatas * (1 - Math.pow(1 + r, -n))) / r : angsuranBatas * n
  const plafon = Math.round(maks > 0 ? Math.min(pv, maks) : pv)
  const angsuran = r > 0 ? (plafon * r) / (1 - Math.pow(1 + r, -n)) : plafon / n
  return { produk: produk.produk, tenor: n, plafon, angsuran: Math.round(angsuran), dbr: (angsuran / gaji) * 100 }
}

// Isian yang wajib ada sebelum simulasi dihitung otomatis.
const WAJIB = ['jenis_pinjaman', 'nopen', 'nama_pensiunan', 'tanggal_input', 'jenis_pensiunan', 'kelompok_pensiun',
  'tanggal_lahir', 'status_pembiayaan', 'sumber_dana', 'kantor_bayar', 'tenor', 'plafon']

const today = () => new Date().toLocaleDateString('sv-SE') // YYYY-MM-DD, zona waktu lokal

const EMPTY = {
  jenis_pinjaman: '',
  nopen: '',
  nama_pensiunan: '',
  tanggal_input: today(),
  jenis_pensiunan: '',
  kelompok_pensiun: '',
  tanggal_lahir: '',
  gaji_bersih: '',
  status_pembiayaan: '',
  sumber_dana: '',
  pembiayaan_sebelumnya: '',
  tenor: '',
  plafon: '',
  deviasi: '0',
  extra_bop: '',
  pelunasan_take_over: '',
  potongan_dimuka: '0',
  kantor_bayar_sebelum: '',
  kantor_bayar: '',
}


export default function SimulasiPage({ menu, sub }) {
  const [opsi, setOpsi] = useState(null)
  const [values, setValues] = useState(EMPTY)
  // Hasil terakhir disimpan bersama salinan isian saat dihitung.
  const [hasil, setHasil] = useState(null)
  const [error, setError] = useState('')
  // Pesan penolakan server dari hitung otomatis, ditampilkan merah di bawah form.
  const [salahIsian, setSalahIsian] = useState('')
  const reqId = useRef(0)
  const navigate = useNavigate()

  useEffect(() => {
    api
      .simulasiBank()
      .then(setOpsi)
      .catch((e) => setError(e.message))
  }, [])

  const bank = opsi?.bank.find((b) => b.kode === values.sumber_dana)
  const rekomTenor = (bank?.produk || [])
    .map((p) => ({ produk: p.produk, tenor: tenorRekomendasi(values.tanggal_lahir, values.tanggal_input, p) }))
    .filter((r) => r.tenor > 0)
  const gajiBersih = Number(String(values.gaji_bersih ?? '').replace(/\./g, '').replace(',', '.')) || 0
  const rekomPlafon = bank && gajiBersih > 0
    ? rekomTenor
      .map((r) => plafonRekomendasi(bank, gajiBersih, bank.produk.find((p) => p.produk === r.produk), r.tenor))
      .filter((r) => r.plafon > 0)
    : []
  // Hasil dihitung otomatis setelah isian wajib lengkap. Bila belum lengkap, hasil dikosongkan.
  // Bila server menolak isian, hasil dikosongkan dan pesan penolakan ditampilkan.
  const lengkap = !!bank && WAJIB.every((k) => String(values[k] ?? '').trim() !== '')
  const tampil = lengkap ? hasil : null
  const pesanSalah = lengkap ? salahIsian : ''
  useEffect(() => {
    const id = ++reqId.current
    if (!lengkap) return undefined
    const t = setTimeout(async () => {
      try {
        const res = await api.simulasiHitung(values)
        if (id === reqId.current) {
          setSalahIsian('')
          setHasil({ ...res, isian: values, bank })
        }
      } catch (e) {
        if (id === reqId.current) {
          setHasil(null)
          setSalahIsian(e.message)
        }
      }
    }, 400)
    return () => clearTimeout(t)
  }, [values, lengkap, bank])
  const set = (key) => (e) => {
    const v = e.target.value
    setValues((s) => {
      const next = { ...s, [key]: v }
      if (key === 'sumber_dana') {
        const b = opsi.bank.find((x) => x.kode === v)
        if (!b?.kantor_bayar.includes(s.kantor_bayar)) next.kantor_bayar = ''
      }
      return next
    })
  }

  // Dialog cetak browser dipakai sebagai "Simpan sebagai PDF". Nama file diambil dari judul dokumen.
  // Ajukan hanya membawa hasil simulasi ke Form Pengajuan lewat memori halaman. Tidak ada yang disimpan ke server;
  // pengajuan baru dibuat saat form di-Submit.
  const ajukan = () => {
    if (!tampil) return
    const digit = (v) => String(v ?? '').replace(/\./g, '')
    const isian = tampil.isian
    const prefill = {
      nopen: isian.nopen,
      nama_pensiunan: isian.nama_pensiunan,
      nama_ktp: isian.nama_pensiunan,
      tanggal_input: isian.tanggal_input,
      tanggal_lahir: isian.tanggal_lahir,
      jenis_pinjaman: isian.jenis_pinjaman,
      jenis_pensiunan: isian.jenis_pensiunan,
      kelompok_pensiun: isian.kelompok_pensiun,
      status_pembiayaan: isian.status_pembiayaan,
      bank: tampil.bank?.nama_bank ?? '',
      produk_dipakai: tampil.produk_dipakai?.produk ?? '',
      tenor: String(isian.tenor),
      plafon: digit(isian.plafon),
      angsuran: String(Math.round(tampil.angsuran)),
      total_potongan: String(Math.round(tampil.total_potongan)),
      terima_bersih: String(Math.round(tampil.terima_bersih)),
      kantor_bayar: isian.kantor_bayar,
      pembiayaan_sebelumnya: isian.pembiayaan_sebelumnya,
      juru_bayar_awal: isian.kantor_bayar_sebelum,
      jenis_akad: 'Konven',
      jenis_margin: 'Anuitas',
    }
    navigate(`/${menu.key}/form-pengajuan`, { state: { snapshot: { hasil: tampil, prefill: { ...prefill, ...snapshotSimulasi(tampil) } } } })
  }

  const eksporPdf = () => {
    const sheet = document.querySelector('.cetak-sheet')
    if (!sheet || !tampil) return
    const judul = `Simulasi ${tampil.isian.nopen || ''} ${tampil.isian.nama_pensiunan || ''}`.trim()
    let css = ''
    for (const lembar of document.styleSheets) {
      let aturan
      try { aturan = lembar.cssRules } catch { continue }
      for (const r of aturan) {
        if (r instanceof CSSStyleRule && /cetak-/.test(r.selectorText)) css += `${r.cssText}\n`
      }
    }
    const frame = document.createElement('iframe')
    frame.title = 'Cetak simulasi'
    frame.setAttribute('aria-hidden', 'true')
    frame.style.cssText = 'position:fixed;left:-10000px;top:0;width:900px;height:1200px;border:0'
    document.body.appendChild(frame)
    const win = frame.contentWindow
    const logo = `${window.location.origin}/logo-koperasi.jpg`
    const isi = sheet.outerHTML.replace('src="/logo-koperasi.jpg"', `src="${logo}"`)
    win.document.open()
    win.document.write(`<!doctype html><html><head><meta charset="utf-8"><title>${judul.replace(/[<&]/g, '')}</title><style>${css}</style><style>@page { size: A4; margin: 12mm; } html, body { margin: 0; padding: 0; background: #fff; } .cetak-sheet { display: block !important; position: static !important; visibility: visible !important; width: 100%; }</style></head><body>${isi}</body></html>`)
    win.document.close()
    win.addEventListener('afterprint', () => frame.remove())
    const mulai = () => {
      win.focus()
      win.print()
    }
    // Beri waktu bagi logo dan gaya untuk termuat sebelum dialog cetak dibuka.
    if (win.document.readyState === 'complete') setTimeout(mulai, 300)
    else win.addEventListener('load', () => setTimeout(mulai, 300))
  }

  // Hasil sudah dihitung otomatis; submit (Enter) hanya mencegah muat ulang halaman.
  const onSubmit = (e) => e.preventDefault()

  const field = (key, label, input, opts = {}) => (
    <label key={key} htmlFor={`s-${key}`}>
      <span>
        {label}
        {opts.required && <span className="req"> *</span>}
      </span>
      {opts.unit ? (
        <span className={`with-unit ${opts.unit === 'Rp' ? 'prefix' : ''}`}>
          {input}
          <span className="unit">{opts.unit}</span>
        </span>
      ) : (
        input
      )}
      {opts.hint && <small className={opts.hintError ? 'error-text' : opts.hintRed ? 'sim-rekom-hint' : 'muted'} id={`s-${key}-hint`}>{opts.hint}</small>}
    </label>
  )
  const text = (key, label, opts = {}) =>
    field(key, label, <input id={`s-${key}`} name={key} autoComplete="off" value={values[key]} onChange={set(key)} required={opts.required} />, opts)
  const number = (key, label, unit, opts = {}) =>
    unit === 'Rp' ? field(
      key,
      label,
      <RupiahInput
        id={`s-${key}`}
        name={key}
        value={values[key]}
        onChange={(v) => set(key)({ target: { value: v } })}
        required={opts.required}
      />,
      { ...opts, unit },
    ) : field(
      key,
      label,
      <input
        id={`s-${key}`}
        name={key}
        autoComplete="off"
        type="number"
        inputMode={unit === '%' ? 'decimal' : 'numeric'}
        min="0"
        step={unit === '%' ? '0.0001' : '1'}
        value={values[key]}
        onChange={set(key)}
        required={opts.required}
      />,
      { ...opts, unit },
    )
  const select = (key, label, options, opts = {}) =>
    field(
      key,
      label,
      <select id={`s-${key}`} name={key} value={values[key]} onChange={set(key)} required={opts.required} disabled={opts.disabled}>
        {!opts.noEmpty && <option value="">— Pilih —</option>}
        {options.map((o) => (
          <option key={o.value ?? o} value={o.value ?? o}>{o.label ?? o}</option>
        ))}
      </select>,
      opts,
    )

  if (!opsi) {
    return (
      <section>
        <div className="breadcrumb">{menu.label} / {sub.label}</div>
        <h2>{sub.label}</h2>
        {error ? <div className="alert" role="alert">{error}</div> : <div className="card empty" role="status">Memuat…</div>}
      </section>
    )
  }

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      <div className="sim-layout">
      <form className="card form-grid sim-form" onSubmit={onSubmit}>
        <fieldset className="form-section cols">
          <legend>Data Pensiunan</legend>
          {select('jenis_pinjaman', 'Jenis Pinjaman', opsi.jenis_pinjaman, { required: true })}
          {text('nopen', 'Nopen', { required: true })}
          {text('nama_pensiunan', 'Nama Pensiunan', { required: true })}
          {field('tanggal_input', 'Tanggal Input',
            <InputTanggal id="s-tanggal_input" name="tanggal_input" value={values.tanggal_input} onChange={(v) => setValues((s) => ({ ...s, tanggal_input: v }))} required />,
            { required: true })}
          {select('jenis_pensiunan', 'Jenis Pensiunan', opsi.jenis_pensiunan, { required: true })}
          {select('kelompok_pensiun', 'Kelompok Pensiun', opsi.kelompok_pensiun, { required: true })}
          {field('tanggal_lahir', 'Tanggal Lahir',
            <InputTanggal id="s-tanggal_lahir" name="tanggal_lahir" value={values.tanggal_lahir} onChange={(v) => setValues((s) => ({ ...s, tanggal_lahir: v }))} required max={values.tanggal_input || undefined} />,
            { required: true })}
          {number('gaji_bersih', 'Gaji Bersih', 'Rp')}
        </fieldset>

        <fieldset className="form-section cols">
          <legend>Pembiayaan</legend>
          {select('status_pembiayaan', 'Status Pembiayaan', opsi.status_pembiayaan, { required: true })}
          {select(
            'sumber_dana',
            'Sumber Dana',
            opsi.bank.map((b) => ({ value: b.kode, label: `${b.nama_bank} | ${b.limit_bank ? formatRupiah(b.limit_bank) : 'Limit belum diisi'}` })),
            { required: true },
          )}
          {text('pembiayaan_sebelumnya', 'Pembiayaan Sebelumnya')}
          {select('kantor_bayar', 'Kantor Bayar Tujuan', bank?.kantor_bayar || [], {
            required: true,
            disabled: !bank,
            hint: bank ? (bank.kantor_bayar.length ? '' : 'Bank ini belum punya kantor bayar') : 'Pilih sumber dana dulu',
          })}
          {number('tenor', 'Tenor', 'bulan', {
            required: true,
            hint: rekomTenor.length > 0 ? `Rekomendasi: ${rekomTenor.map((r) => `${r.produk} ${r.tenor} bulan`).join(' · ')}` : null,
            hintRed: true,
          })}
          {number('plafon', 'Plafon', 'Rp', {
            required: true,
            hint: rekomPlafon.length > 0 ? `Rekomendasi: ${rekomPlafon.map((x) => `${x.produk} ${formatRupiah(x.plafon)}`).join(' · ')}` : null,
            hintRed: true,
          })}
          {select('deviasi', 'Deviasi BOP (%)', opsi.deviasi_bop.map((d) => ({ value: d, label: `${d}%` })), { noEmpty: true })}
          {number('extra_bop', 'Extra BOP', 'Rp')}
          {number('pelunasan_take_over', 'Pelunasan Take Over', 'Rp')}
          {select('potongan_dimuka', 'Potongan di Muka', ['0', '1', '2', '3', '4', '5'], { noEmpty: true })}
          {text('kantor_bayar_sebelum', 'Kantor Bayar Sebelum')}
        </fieldset>

        {bank && (
          <div className="sim-bank muted">
            <div className="sim-bank-bagian">
              <strong>Penjelasan Produk</strong>
              <div>Bank {bank.nama_bank}</div>
              {bank.produk.map((p) => (
                <div key={p.produk} className="sim-bank-bagian">
                  <div>{p.produk} · usia masuk {p.usia_masuk} tahun · usia lunas maks {p.usia_lunas} tahun{p.maks_tenor ? ` · maks tenor ${p.maks_tenor} bulan` : ''}</div>
                  <div>Maks plafon: {p.maks_plafon || bank.maks_plafon ? formatRupiah(p.maks_plafon || bank.maks_plafon) : 'belum diatur'}</div>
                </div>
              ))}
            </div>
          </div>
        )}
        {(error || pesanSalah) && <div className="alert" role="alert">{error || pesanSalah}</div>}
        <div className="sim-actions">
          <button type="button" className="btn-outline" onClick={() => setValues({ ...EMPTY, tanggal_input: today() })}>
            Kosongkan
          </button>
        </div>
      </form>

      <p className="sr-only" aria-live="polite">
        {tampil ? `Simulasi selesai. Terima bersih ${formatRupiah(tampil.terima_bersih)}.` : ''}
      </p>
      <div className="sim-preview">
        {tampil ? (
          <HasilCard hasil={tampil} onEkspor={eksporPdf} onAjukan={ajukan} />
        ) : (
          <div className="card empty">Isi form lalu klik Hitung Simulasi. Hasilnya tampil di sini.</div>
        )}
      </div>
      </div>
      {tampil && createPortal(<CetakSimulasi hasil={tampil} bank={tampil.bank} />, document.body)}
    </section>
  )
}


// Tampilan hasil mengikuti contoh "Informasi Pembiayaan" dari tim pusat.
function HasilCard({ hasil, onEkspor, onAjukan }) {
  return (
    <div className="card sim-hasil">
      <div className="sim-hasil-aksi">
        <button type="button" className="btn-primary" onClick={onAjukan}>Ajukan</button>
        <button type="button" className="btn-outline" onClick={onEkspor}>Ekspor PDF</button>
      </div>
      {hasil.peringatan.length > 0 && (
        <div className="alert" role="alert">
          <ul>{hasil.peringatan.map((w) => <li key={w}>{w}</li>)}</ul>
        </div>
      )}
      <HasilTabel hasil={hasil} />
    </div>
  )
}
