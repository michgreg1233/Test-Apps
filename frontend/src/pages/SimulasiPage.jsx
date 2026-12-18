import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { useNavigate } from 'react-router-dom'
import { api } from '../api'
import RupiahInput from '../components/RupiahInput'
import Rupiah from '../components/Rupiah'
import CetakSimulasi from '../components/CetakSimulasi'
import InputTanggal from '../components/InputTanggal'
import { formatRupiah } from '../format.jsx'
import { useAuth } from '../AuthContext'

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
  const { user } = useAuth()
  const [ajuan, setAjuan] = useState({ busy: false, pesan: '', galat: false })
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
  // Simpan hasil simulasi sebagai pengajuan (menu Daftar Pengajuan).
  const ajukan = async () => {
    if (!tampil) return
    const digit = (v) => String(v ?? '').replace(/\./g, '')
    const isian = tampil.isian
    setAjuan({ busy: true, pesan: '', galat: false })
    try {
      const row = await api.create('pengajuan', {
        nopen: isian.nopen,
        nama_pensiunan: isian.nama_pensiunan,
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
        dibuat_oleh: user?.nama || user?.username || '',
        kantor_bayar: isian.kantor_bayar,
        pembiayaan_sebelumnya: isian.pembiayaan_sebelumnya,
      })
      // Hasil simulasi pindah ke Form Pengajuan untuk dilengkapi tim cabang.
      if (row?.kode) navigate(`/${menu.key}/form-pengajuan?kode=${encodeURIComponent(row.kode)}`)
      else setAjuan({ busy: false, pesan: 'Pengajuan tersimpan. Lihat di Daftar Pengajuan.', galat: false })
    } catch (err) {
      setAjuan({ busy: false, pesan: err.message, galat: true })
    }
  }

  const eksporPdf = () => {
    const judul = `Simulasi ${tampil.isian.nopen || ''} ${tampil.isian.nama_pensiunan || ''}`.trim()
    const awal = document.title
    document.title = judul
    const kembali = () => {
      document.title = awal
      window.removeEventListener('afterprint', kembali)
    }
    window.addEventListener('afterprint', kembali)
    window.print()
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
          {select('kantor_bayar', 'Kantor Bayar', bank?.kantor_bayar || [], {
            required: true,
            disabled: !bank,
            hint: bank ? (bank.kantor_bayar.length ? '' : 'Bank ini belum punya kantor bayar') : 'Pilih sumber dana dulu',
          })}
          {text('kantor_bayar_sebelum', 'Kantor Bayar Sebelum')}
          {text('pembiayaan_sebelumnya', 'Pembiayaan Sebelumnya')}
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
          <HasilCard hasil={tampil} values={tampil.isian} bank={tampil.bank} onEkspor={eksporPdf} onAjukan={ajukan} ajuan={ajuan} />
        ) : (
          <div className="card empty">Isi form lalu klik Hitung Simulasi. Hasilnya tampil di sini.</div>
        )}
      </div>
      </div>
      {tampil && createPortal(<CetakSimulasi hasil={tampil} bank={tampil.bank} />, document.body)}
    </section>
  )
}


const tglPanjang = (v) =>
  new Date(`${v}T00:00:00`).toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })
const usia = (u, hari) => `${u.tahun} Tahun ${u.bulan} Bulan${hari ? ` ${u.hari} Hari` : ''}`

// Tampilan hasil mengikuti contoh "Informasi Pembiayaan" dari tim pusat.

function HasilCard({ hasil, values, bank, onEkspor, onAjukan, ajuan }) {
  const produk = hasil.produk_dipakai?.produk || 'Tidak ada'
  const baris = (label, isi, cls = '') => (
    <tr key={label} className={cls}>
      <td>{label}</td>
      <td className="sep">:</td>
      <td>{isi}</td>
    </tr>
  )
  const rp = (v) => <Rupiah value={v} />
  return (
    <div className="card sim-hasil">
      <div className="sim-hasil-aksi">
        <button type="button" className="btn-primary" onClick={onAjukan} disabled={ajuan.busy}>{ajuan.busy ? 'Menyimpan…' : 'Ajukan'}</button>
        <button type="button" className="btn-outline" onClick={onEkspor}>Ekspor PDF</button>
      </div>
      {ajuan.pesan && (
        <div className={ajuan.galat ? 'alert' : 'success'} role={ajuan.galat ? 'alert' : 'status'}>{ajuan.pesan}</div>
      )}
      {hasil.peringatan.length > 0 && (
        <div className="alert" role="alert">
          <ul>{hasil.peringatan.map((w) => <li key={w}>{w}</li>)}</ul>
        </div>
      )}
      <table className="info-table">
        <thead>
          <tr><th colSpan={3}>INFORMASI PEMBIAYAAN</th></tr>
        </thead>
        <tbody>
          {baris('Nama Pensiunan', `${values.nama_pensiunan} (Nopen ${values.nopen})`)}
          {baris('Jenis Pinjaman', values.jenis_pinjaman)}
          {baris('Tanggal Lahir', tglPanjang(values.tanggal_lahir))}
          {baris('Usia', usia(hasil.usia, true))}
          {baris('Tanggal Input', tglPanjang(values.tanggal_input))}
          {baris('Sumber Dana', bank?.nama_bank ?? values.sumber_dana)}
          {baris('Produk', produk)}
          {baris('Usia Lunas', usia(hasil.usia_lunas))}
          {baris('Tenor', `${values.tenor} Bulan`)}
          {baris('Plafond', rp(values.plafon))}
          {baris('Angsuran', rp(hasil.angsuran))}
          {baris('Sisa Gaji', rp(hasil.sisa_gaji))}
          <tr className="head"><td colSpan={3}>Rincian Biaya Potongan</td></tr>
          {hasil.potongan.length === 0 && baris('Tidak ada biaya', rp(0))}
          {hasil.potongan.map((p) => baris(p.nama, rp(p.jumlah)))}
          {baris('Jumlah Biaya Potongan', rp(hasil.total_potongan), 'head')}
          {baris(`Angsuran Dimuka`, rp(hasil.angsuran_dimuka))}
          {baris('Extra BOP', rp(hasil.extra_bop))}
          {baris('Pelunasan', rp(hasil.pelunasan))}
        </tbody>
      </table>
      <div className="terima-bersih">
        <span>Terima Bersih</span>
        <strong>{formatRupiah(hasil.terima_bersih)}</strong>
      </div>
    </div>
  )
}
