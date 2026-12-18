import { useEffect, useState } from 'react'
import { useLocation, useSearchParams } from 'react-router-dom'
import { useAuth } from '../AuthContext'
import { api } from '../api'
import InputTanggal from '../components/InputTanggal'
import HasilTabel from '../components/HasilTabel'
import { BERKAS, HASIL_SIMULASI, SECTIONS } from '../formPengajuan'

// Form Pengajuan Pinjaman: data dari hasil simulasi sudah terisi, tim cabang melengkapi sisanya
// dan mengunggah empat berkas. Data disimpan ke pengajuan yang sama (kode PGJ-xxxx).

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
  const location = useLocation()
  const { user } = useAuth()
  const kode = params.get('kode') || ''
  // Hasil dan isian awal dari Simulasi dibawa lewat memori halaman (location.state), tidak disimpan di server.
  const [dariSimulasi, setDariSimulasi] = useState(() => location.state?.snapshot ?? null)
  const [daftar, setDaftar] = useState(null)
  const [opsi, setOpsi] = useState({ simulasi: null, pelayanan: null })
  const [values, setValues] = useState(() => dariSimulasi?.prefill ?? { jenis_akad: 'Konven', jenis_margin: 'Anuitas' })
  const [berkas, setBerkas] = useState({})
  const [pilihFile, setPilihFile] = useState({}) // berkas yang dipilih, diunggah saat Simpan
  const [galatFile, setGalatFile] = useState({}) // kunci berkas → pesan galat pemilihan/unggah
  const [simpan, setSimpan] = useState({ busy: false, teks: '', galat: false })
  const [error, setError] = useState('')

  const tanggalKeys = new Set(
    [...SECTIONS.flatMap((s) => s.fields), ...HASIL_SIMULASI].filter((f) => f.type === 'date').map((f) => f.key),
  )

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
    if (!kode) {
      setBerkas({})
      return
    }
    if (!daftar) return
    const dipilih = daftar.find((r) => r.kode === kode)
    if (dipilih) setValues(dariServer(dipilih, tanggalKeys))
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

  // Pilih berkas: hanya disimpan di form. Format dan ukuran dicek dulu, lalu diunggah saat Simpan.
  const pilihBerkas = (jenis, file) => {
    if (!file) return
    const b = BERKAS.find((x) => x.kunci === jenis)
    let galat = ''
    if (!file.name.toLowerCase().endsWith(`.${b.format.toLowerCase()}`)) galat = `${b.label} harus berformat ${b.format}`
    else if (file.size > b.maks * 1024 * 1024) galat = `${b.label} melebihi batas ${b.maks} MB`
    setGalatFile((s) => ({ ...s, [jenis]: galat }))
    setPilihFile((s) => {
      const n = { ...s }
      if (galat) delete n[jenis]
      else n[jenis] = file
      return n
    })
  }

  // Unggah berkas yang dipilih ke pengajuan target. Berkas yang gagal tetap dipilih. Mengembalikan pesan galat.
  const unggahPilihan = async (target) => {
    const sisa = {}
    const galatBaru = {}
    const galat = []
    for (const b of BERKAS) {
      const file = pilihFile[b.kunci]
      if (!file) continue
      try {
        await api.unggahBerkas(target, b.kunci, file)
      } catch (err) {
        sisa[b.kunci] = file
        galatBaru[b.kunci] = err.message
        galat.push(`${b.label}: ${err.message}`)
      }
    }
    setPilihFile(sisa)
    setGalatFile(galatBaru)
    setBerkas(await api.berkasPengajuan(target))
    return galat
  }

  const kirim = async (e) => {
    e.preventDefault()
    setSimpan({ busy: true, teks: '', galat: false })
    try {
      const adaBerkas = Object.keys(pilihFile).length > 0
      let target = kode
      if (!kode) {
        const dibuat = await api.create('pengajuan', { ...values, dibuat_oleh: values.dibuat_oleh || user?.nama || user?.username || '' })
        setDaftar((d) => [...(d || []), dibuat])
        target = dibuat.kode
        setParams({ kode: target }, { replace: true })
      } else {
        const baru = await api.update('pengajuan', kode, values)
        setDaftar((d) => d.map((r) => (r.kode === kode ? { ...r, ...baru } : r)))
      }
      const galat = await unggahPilihan(target)
      const teks = `Form pengajuan ${target} tersimpan.${adaBerkas && galat.length === 0 ? ' Berkas ikut diunggah.' : ''}`
      if (galat.length === 0) {
        // Berhasil disimpan: seluruh isian, berkas yang dipilih, dan hasil simulasi dikosongkan untuk pengisian berikutnya.
        setValues({ jenis_akad: 'Konven', jenis_margin: 'Anuitas' })
        setDariSimulasi(null)
        setPilihFile({})
        setGalatFile({})
        setBerkas({})
        setParams({}, { replace: true })
      }
      setSimpan(galat.length
        ? { busy: false, teks: `${teks} Berkas belum terunggah: ${galat.join('; ')}`, galat: true }
        : { busy: false, teks, galat: false })
    } catch (err) {
      setSimpan({ busy: false, teks: err.message, galat: true })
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
      {error && <div className="alert" role="alert">{error}</div>}

      {dariSimulasi && (
        <div className="card">
          <div className="hasil-judul">Hasil Simulasi (tidak dapat diubah)</div>
          <HasilTabel hasil={dariSimulasi.hasil} ringkas />
        </div>
      )}
      <form className="card form-grid sim-form" onSubmit={kirim}>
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
            <p className="muted">Berkas yang dipilih diunggah bersamaan saat form disimpan.</p>
            {BERKAS.map((b) => {
              const info = berkas[b.kunci]
              const dipilih = pilihFile[b.kunci]
              const galat = galatFile[b.kunci]
              return (
                <label key={b.kunci} htmlFor={`fp-berkas-${b.kunci}`}>
                  <span>{b.label} <span className="muted">({b.format}, maks {b.maks} MB)</span></span>
                  <input id={`fp-berkas-${b.kunci}`} type="file" accept={b.accept} disabled={simpan.busy}
                    onChange={(e) => { pilihBerkas(b.kunci, e.target.files?.[0]); e.target.value = '' }} />
                  <small className={galat ? 'error-text' : 'muted'} role={galat ? 'alert' : undefined}>
                    {galat || (dipilih
                      ? `Akan diunggah: ${dipilih.name} (${ukuranKb(dipilih.size)})`
                      : info?.ada ? `Sudah diunggah (${ukuranKb(info.ukuran)})` : 'Belum ada berkas')}
                    {!dipilih && !galat && info?.ada && (
                      <> · <a href={api.berkasUrl(kode, b.kunci)} target="_blank" rel="noreferrer">Lihat</a></>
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
    </section>
  )
}
