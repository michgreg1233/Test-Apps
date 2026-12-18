import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { api } from '../api'
import InputTanggal from '../components/InputTanggal'
import Rupiah from '../components/Rupiah'
import { BERKAS, HASIL_SIMULASI, SECTIONS } from '../formPengajuan'

// Form Pengajuan Pinjaman: data dari hasil simulasi sudah terisi, tim cabang melengkapi sisanya
// dan mengunggah empat berkas. Data disimpan ke pengajuan yang sama (kode PGJ-xxxx).

const tglDisplay = (v) => (v ? new Date(`${v}T00:00:00`).toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' }) : '')
const ukuranKb = (n) => (n >= 1 << 20 ? `${(n / (1 << 20)).toFixed(1)} MB` : `${Math.max(1, Math.round(n / 1024))} KB`)

// Nilai dari server ke isian form: kosong jadi '', tanggal dipotong ke YYYY-MM-DD.
function dariServer(row, tanggalKeys) {
  const out = {}
  for (const [k, v] of Object.entries(row)) {
    if (v == null) out[k] = ''
    else if (tanggalKeys.has(k)) out[k] = String(v).slice(0, 10)
    else out[k] = String(v)
  }
  return out
}

export default function FormPengajuanPage({ menu, sub }) {
  const [params, setParams] = useSearchParams()
  const kode = params.get('kode') || ''
  const [daftar, setDaftar] = useState(null)
  const [opsi, setOpsi] = useState({ simulasi: null, pelayanan: null })
  const [values, setValues] = useState({})
  const [berkas, setBerkas] = useState({})
  const [unggah, setUnggah] = useState({}) // kunci berkas → { busy, galat }
  const [simpan, setSimpan] = useState({ busy: false, teks: '', galat: false })
  const [error, setError] = useState('')

  const tanggalKeys = new Set(
    [...SECTIONS.flatMap((s) => s.fields), ...HASIL_SIMULASI].filter((f) => f.type === 'date').map((f) => f.key),
  )
  const row = daftar?.find((r) => r.kode === kode) || null

  useEffect(() => {
    Promise.all([api.master('pengajuan'), api.simulasiBank(), api.pengajuanOpsi()])
      .then(([m, sim, op]) => {
        setDaftar(m.rows)
        setOpsi({ simulasi: sim, pelayanan: op })
      })
      .catch((e) => setError(e.message))
  }, [])

  // Setiap ganti pengajuan: isian dan status berkas dimuat ulang dari server.
  useEffect(() => {
    if (!kode || !daftar) return
    const dipilih = daftar.find((r) => r.kode === kode)
    if (dipilih) setValues(dariServer(dipilih, tanggalKeys))
    setSimpan({ busy: false, teks: '', galat: false })
    api.berkasPengajuan(kode).then(setBerkas).catch((e) => setError(e.message))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [kode, daftar === null])

  const set = (key) => (e) => setValues((s) => ({ ...s, [key]: e.target.value }))
  const setTanggal = (key) => (v) => setValues((s) => ({ ...s, [key]: v }))

  const pilihanFor = (f) => {
    if (Array.isArray(f.pilihan)) return f.pilihan.map((v) => ({ value: v, label: v }))
    if (f.pilihan === 'unit') return (opsi.pelayanan?.unit_pelayanan || []).map((u) => ({ value: u.kode, label: `${u.nama} (${u.kode})` }))
    if (f.pilihan === 'ao') return (opsi.pelayanan?.account_officer || []).map((a) => ({ value: a.kode, label: `${a.nama} (${a.kode})` }))
    if (f.pilihan === 'simulasi.kelompok_pensiun') return (opsi.simulasi?.kelompok_pensiun || []).map((v) => ({ value: v, label: v }))
    if (f.pilihan === 'simulasi.jenis_pensiunan') return (opsi.simulasi?.jenis_pensiunan || []).map((v) => ({ value: v, label: v }))
    return []
  }

  const control = (f) => {
    const id = `fp-${f.key}`
    if (f.type === 'date') {
      return <InputTanggal id={id} name={f.key} value={values[f.key] || ''} onChange={setTanggal(f.key)} />
    }
    if (f.type === 'select') {
      const pilihan = pilihanFor(f)
      // Nilai lama tetap tampil walau sudah tidak ada di daftar (mis. unit yang sudah nonaktif).
      const ada = pilihan.some((p) => p.value === values[f.key])
      return (
        <select id={id} name={f.key} value={values[f.key] || ''} onChange={set(f.key)}>
          <option value="">— Pilih —</option>
          {values[f.key] && !ada && <option value={values[f.key]}>{values[f.key]}</option>}
          {pilihan.map((p) => <option key={p.value} value={p.value}>{p.label}</option>)}
        </select>
      )
    }
    if (f.type === 'textarea') {
      return <textarea id={id} name={f.key} rows={2} autoComplete="off" value={values[f.key] || ''} onChange={set(f.key)} />
    }
    return <input id={id} name={f.key} type="text" autoComplete="off" value={values[f.key] || ''} onChange={set(f.key)} />
  }

  const hasilText = (f) => {
    const v = values[f.key]
    if (v === undefined || v === '') return '—'
    if (f.type === 'date') return tglDisplay(v)
    if (f.type === 'rupiah') return null // ditampilkan dengan komponen Rupiah
    return v
  }

  const kirim = async (e) => {
    e.preventDefault()
    if (!kode) return
    setSimpan({ busy: true, teks: '', galat: false })
    try {
      const baru = await api.update('pengajuan', kode, values)
      setDaftar((d) => d.map((r) => (r.kode === kode ? { ...r, ...baru } : r)))
      setSimpan({ busy: false, teks: `Form pengajuan ${kode} tersimpan.`, galat: false })
    } catch (err) {
      setSimpan({ busy: false, teks: err.message, galat: true })
    }
  }

  const pilihBerkas = async (jenis, file) => {
    if (!file || !kode) return
    const b = BERKAS.find((x) => x.kunci === jenis)
    if (file.size > b.maks * 1024 * 1024) {
      setUnggah((s) => ({ ...s, [jenis]: { busy: false, galat: `${b.label} melebihi batas ${b.maks} MB` } }))
      return
    }
    setUnggah((s) => ({ ...s, [jenis]: { busy: true, galat: '' } }))
    try {
      const hasil = await api.unggahBerkas(kode, jenis, file)
      setBerkas((s) => ({ ...s, [jenis]: hasil }))
      setUnggah((s) => ({ ...s, [jenis]: { busy: false, galat: '' } }))
    } catch (err) {
      setUnggah((s) => ({ ...s, [jenis]: { busy: false, galat: err.message } }))
    }
  }

  if (error && !daftar) {
    return (
      <section>
        <div className="breadcrumb">{menu.label} / {sub.label}</div>
        <h2>{sub.label}</h2>
        <div className="alert" role="alert">{error}</div>
      </section>
    )
  }
  if (!daftar || !opsi.simulasi || !opsi.pelayanan) {
    return (
      <section>
        <div className="breadcrumb">{menu.label} / {sub.label}</div>
        <h2>{sub.label}</h2>
        <div className="card empty" role="status">Memuat…</div>
      </section>
    )
  }

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      <div className="card">
        <label htmlFor="fp-pilih">
          <span>Pengajuan</span>
          <select id="fp-pilih" value={kode} onChange={(e) => setParams(e.target.value ? { kode: e.target.value } : {})}>
            <option value="">— Pilih pengajuan —</option>
            {daftar.map((r) => (
              <option key={r.kode} value={r.kode}>{`${r.kode} · ${r.nama_pensiunan || '-'} (${r.nopen || '-'})`}</option>
            ))}
          </select>
        </label>
        {!kode && (
          <p className="muted">Pilih pengajuan yang sudah dibuat dari tombol Ajukan di Simulasi Pinjaman.</p>
        )}
      </div>

      {error && <div className="alert" role="alert">{error}</div>}

      {row && (
        <form className="card form-grid sim-form" onSubmit={kirim}>
          <fieldset className="form-section cols">
            <legend>Hasil Simulasi</legend>
            {HASIL_SIMULASI.map((f) => (
              <label key={f.key} htmlFor={`fp-${f.key}`}>
                <span>{f.label}</span>
                {f.type === 'rupiah' ? (
                  <span id={`fp-${f.key}`}><Rupiah value={values[f.key] ? Number(values[f.key]) : 0} /></span>
                ) : (
                  <input id={`fp-${f.key}`} type="text" readOnly value={hasilText(f) ?? ''} />
                )}
              </label>
            ))}
          </fieldset>

          {SECTIONS.map((s) => (
            <fieldset key={s.judul} className="form-section cols">
              <legend>{s.judul}</legend>
              {s.fields.map((f) => (
                <label key={f.key} htmlFor={`fp-${f.key}`} className={f.lebar === 'penuh' ? 'penuh' : undefined}>
                  <span>{f.label}</span>
                  {control(f)}
                </label>
              ))}
            </fieldset>
          ))}

          <fieldset className="form-section cols">
            <legend>File</legend>
            {BERKAS.map((b) => {
              const info = berkas[b.kunci]
              const st = unggah[b.kunci] || {}
              return (
                <label key={b.kunci} htmlFor={`fp-berkas-${b.kunci}`}>
                  <span>{b.label} <span className="muted">({b.format}, maks {b.maks} MB)</span></span>
                  <input id={`fp-berkas-${b.kunci}`} type="file" accept={b.accept} disabled={st.busy}
                    onChange={(e) => { pilihBerkas(b.kunci, e.target.files?.[0]); e.target.value = '' }} />
                  <small className={st.galat ? 'error-text' : 'muted'} role={st.galat ? 'alert' : undefined}>
                    {st.busy ? 'Mengunggah…' : st.galat || (info?.ada ? `Sudah diunggah (${ukuranKb(info.ukuran)}) · ` : 'Belum ada berkas')}
                    {info?.ada && !st.busy && !st.galat && (
                      <a href={api.berkasUrl(kode, b.kunci)} target="_blank" rel="noreferrer">Lihat</a>
                    )}
                  </small>
                </label>
              )
            })}
          </fieldset>

          {simpan.teks && (
            <div className={simpan.galat ? 'alert' : 'success'} role={simpan.galat ? 'alert' : 'status'}>{simpan.teks}</div>
          )}
          <div className="sim-actions">
            <button type="submit" className="btn-primary" disabled={simpan.busy}>{simpan.busy ? 'Menyimpan…' : 'Simpan Form Pengajuan'}</button>
          </div>
        </form>
      )}
    </section>
  )
}
