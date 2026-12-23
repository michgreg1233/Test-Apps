import { Fragment, useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { useAuth } from '../AuthContext'
import { api } from '../api'
import InputTanggal from './InputTanggal'
import HasilTabel from './HasilTabel'
import ConfirmDelete from './ConfirmDelete'
import { hasilDariPengajuan } from '../simSnapshot'
import { formatKoordinat, payloadPengajuan, petaUrl } from '../koordinat'
import { gayaTab, gayaTombolSekunder } from '../gayaUi'
import { BERKAS, HASIL_SIMULASI, SECTIONS } from '../formPengajuan'

// Isi Form Pengajuan Pinjaman. Dipakai di halaman Form Pengajuan Pinjaman dan di popup Lengkapi (Daftar Pengajuan).
// Halaman (popup=false): form normal satu kolom, tanpa tab dan tanpa pratinjau berkas. Hasil simulasi di bagian atas,
//   lalu semua bagian isian berurutan, dan bagian File di paling bawah.
// Popup (popup=true): dua kolom. Kiri berisi tiga tab (Data Pensiun, Data Pinjaman, Data File), kanan pratinjau berkas.
// Data disimpan ke pengajuan yang sama (kode PGJ-xxxx). Berkas langsung terunggah saat file dipilih (butuh kode, jadi simpan form dulu).
//
// Props:
//   kode        kode pengajuan yang diisi; kosong untuk pengajuan baru
//   dariSimulasi snapshot hasil simulasi dari halaman Simulasi (opsional)
//   onKodeBaru  dipanggil dengan kode saat pengajuan baru dibuat
//   onSelesai   dipanggil setelah simpan berhasil tanpa galat berkas
//   popup       true bila ditampilkan di dalam popup (dua kolom, dengan pratinjau berkas)

// Semua berkas pengajuan yang ditampilkan di tab Berkas. Hasil SLIK hanya diunggah dari Daftar SLIK, jadi tanpa tombol hapus.
const BERKAS_SEMUA = [...BERKAS, { kunci: 'hasil_slik', label: 'Berkas Hasil SLIK', format: 'PDF', readonly: true }]

// Layar HP (lebar sampai 768px). Dipakai untuk memilih tombol Buka berkas, bukan iframe pratinjau.
const pratinjauHp = () => typeof window !== 'undefined' && window.matchMedia('(max-width: 768px)').matches

const ukuranKb = (n) => (n >= 1 << 20 ? `${(n / (1 << 20)).toFixed(1)} MB` : `${Math.max(1, Math.round(n / 1024))} KB`)

// Ekstensi tetap mengikuti format berkas (PDF atau MP4). Petugas hanya mengetik bagian nama, ekstensinya tidak bisa diubah.
const ekstensiBerkas = (format) => (format === 'MP4' ? '.mp4' : '.pdf')
// Buang ekstensi dari nama (tanpa memperhatikan huruf besar/kecil) agar tidak dobel saat disimpan.
const tanpaEkstensi = (nama, ext) => (nama.toLowerCase().endsWith(ext) ? nama.slice(0, -ext.length) : nama)

// Tab dan section yang tampil di tiap tab (hanya dipakai di popup). Section Data Pinjaman dan Data Pelayanan ada di tab Data Pinjaman.
const TAB = [
  { key: 'pensiun', label: 'Data Pensiun', judul: ['Data Pensiun', 'Data Diri Pensiun', 'Data Pasangan Pensiun', 'Data Keluarga'] },
  { key: 'pinjaman', label: 'Data Pinjaman', judul: ['Data Pinjaman', 'Data Pelayanan'] },
  { key: 'berkas', label: 'Berkas' },
]

// Nilai dari server ke isian form: kosong jadi '', tanggal dipotong ke YYYY-MM-DD.
function dariServer(row, tanggalKeys) {
  const out = {}
  for (const [k, v] of Object.entries(row)) {
    if (v == null) out[k] = ''
    else if (tanggalKeys.has(k)) out[k] = String(v).slice(0, 10)
    else out[k] = String(v)
  }
  out.koordinat = formatKoordinat(row.latitude, row.longitude) // tampilan gabungan, bukan kolom database
  return out
}

export default function FormPengajuanIsi({ kode, dariSimulasi: awal = null, onKodeBaru, onSelesai, popup = false }) {
  const { user } = useAuth()
  // Hasil simulasi dibawa lewat memori halaman (location.state), tidak disimpan di server.
  const [dariSimulasi, setDariSimulasi] = useState(() => awal)
  const [daftar, setDaftar] = useState(null)
  const [opsi, setOpsi] = useState({ simulasi: null, pelayanan: null })
  const [values, setValues] = useState(() => awal?.prefill ?? { jenis_akad: 'Konven', jenis_margin: 'Anuitas' })
  const [berkas, setBerkas] = useState({})
  const [unggahJenis, setUnggahJenis] = useState('') // jenis berkas yang sedang diunggah (langsung saat file dipilih)
  const fileRef = useRef({}) // input file tersembunyi per jenis berkas (form pengajuan: tombol Unggah per berkas)
  // Kode pengajuan yang aktif di form. Diisi dari prop, dan langsung diisi begitu pengajuan baru tersimpan,
  // supaya tombol Unggah tidak menunggu prop kode dari halaman.
  const [kodeAktif, setKodeAktif] = useState(kode)
  useEffect(() => {
    if (kode) setKodeAktif(kode)
  }, [kode])
  const [galatFile, setGalatFile] = useState({}) // kunci berkas → pesan galat unggah
  const [simpan, setSimpan] = useState({ busy: false, teks: '', galat: false })
  const [error, setError] = useState('')
  // Popup dibuka di Data Pinjaman, tempat peta koordinat, supaya peta langsung terlihat.
  const [tab, setTab] = useState(popup ? 'pinjaman' : 'pensiun')
  const [pilihJenis, setPilihJenis] = useState(BERKAS[0].kunci) // jenis berkas yang dipilih di dropdown unggah
  const [previewJenis, setPreviewJenis] = useState('') // berkas yang sedang dilihat di pratinjau kanan (popup)
  const [previewServer, setPreviewServer] = useState({ jenis: '', url: '', galat: '' }) // berkas tersimpan yang diunduh untuk pratinjau
  const [hapusJenis, setHapusJenis] = useState('') // berkas yang akan dihapus (menunggu konfirmasi)
  const [gantiNama, setGantiNama] = useState({ kunci: '', teks: '', galat: '', busy: false }) // ganti nama tampilan berkas
  const [gps, setGps] = useState({ busy: false, pesan: '' }) // status tombol Ambil Koordinat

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

  // Pratinjau berkas tersimpan hanya ada di popup: diunduh sebagai blob (sesi ikut), lalu ditampilkan lewat object URL.
  // Berkas yang dipratinjau: hanya yang sudah diunggah. Pilihan pengguna; bila tidak ada, berkas pertama yang sudah diunggah.
  // Berkas tambahan (Tambah Berkas Baru, Mich 2026-12-21) ikut daftar sesuai isi folder pengajuan (kunci tambahan-...).
  const tambahanList = Object.keys(berkas)
    .filter((k) => k.startsWith('tambahan-'))
    .map((k) => ({ kunci: k, label: 'Berkas Tambahan', format: berkas[k].format || 'PDF', maks: berkas[k].maks || 10, tambahan: true }))
  const semuaBerkas = [...BERKAS_SEMUA, ...tambahanList]
  const adaList = semuaBerkas.filter((b) => berkas[b.kunci]?.ada)
  const jenisPreview = adaList.some((b) => b.kunci === previewJenis) ? previewJenis : adaList[0]?.kunci || ''
  useEffect(() => {
    if (!popup || !kode || !jenisPreview) return
    let batal = false
    let url = ''
    const jenis = jenisPreview
    api.unduhBerkas(kode, jenis)
      .then((blob) => {
        if (batal) return
        url = URL.createObjectURL(blob)
        setPreviewServer({ jenis, url, galat: '' })
      })
      .catch((e) => {
        if (!batal) setPreviewServer({ jenis, url: '', galat: e.message })
      })
    return () => {
      batal = true
      if (url) URL.revokeObjectURL(url)
    }
  }, [popup, jenisPreview, kode, berkas])


  // Mengganti area mengosongkan cabang dan AO; mengganti cabang mengosongkan AO (pilihannya ikut berubah).
  const set = (key) => (e) => setValues((s) => ({
    ...s,
    [key]: e.target.value,
    ...(key === 'area' ? { unit_pelayanan: '', ao: '' } : key === 'unit_pelayanan' ? { ao: '' } : {}),
  }))
  const setTanggal = (key) => (v) => setValues((s) => ({ ...s, [key]: v }))

  const pilihanFor = (f) => {
    if (Array.isArray(f.pilihan)) return f.pilihan.map((v) => ({ value: v, label: v }))
    if (f.pilihan === 'area') return (opsi.pelayanan?.area_pelayanan || []).map((a) => ({ value: a.kode, label: a.nama }))
    // Cabang difilter menurut area yang dipilih. Cabang yang belum dipetakan ke area tidak ikut tersaring.
    if (f.pilihan === 'unit') return (opsi.pelayanan?.unit_pelayanan || [])
      .filter((u) => !values.area || !u.area || u.area === values.area)
      .map((u) => ({ value: u.kode, label: u.nama })) // tampil nama cabang; yang disimpan tetap kode
    // AO difilter menurut cabang yang dipilih. AO tanpa daftar cabang tidak ikut tersaring.
    if (f.pilihan === 'ao') return (opsi.pelayanan?.account_officer || [])
      .filter((a) => !values.unit_pelayanan || !a.cabang?.length || a.cabang.includes(values.unit_pelayanan))
      .map((a) => ({ value: a.kode, label: a.nama })) // tampil nama AO; yang disimpan tetap kode
    if (f.pilihan === 'simulasi.kelompok_pensiun') return (opsi.simulasi?.kelompok_pensiun || []).map((v) => ({ value: v, label: v }))
    if (f.pilihan === 'simulasi.jenis_pensiunan') return (opsi.simulasi?.jenis_pensiunan || []).map((v) => ({ value: v, label: v }))
    return []
  }

  const control = (f) => {
    const id = `fp-${f.key}`
    // Isian baca-saja: nilainya diambil dari data simulasi (kolom sim_), tidak bisa diubah di form.
    if (f.readonly) {
      return <input id={id} name={f.key} type="text" readOnly value={values[f.readonly] || ''} placeholder="Diambil dari data simulasi" />
    }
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
    return <input id={id} name={f.key} type="text" autoComplete="off" placeholder={f.placeholder} value={values[f.key] || ''} onChange={set(f.key)} />
  }

  // Pilih berkas: format dan ukuran dicek dulu, lalu langsung diunggah (satu berkas per pilihan, tanpa tombol Simpan).
  // Berkas hanya bisa diunggah setelah pengajuan punya kode (sudah disimpan).
  // Tambah Berkas Baru: setiap unggahan jadi entri baru di pengajuan ini. Berkas yang sudah ada tidak ditimpa.
  const pilihBerkasTambahan = async (file) => {
    if (!file) return
    const namaFile = file.name.toLowerCase()
    const adalahPdf = namaFile.endsWith('.pdf')
    const adalahMp4 = namaFile.endsWith('.mp4')
    const maksMb = adalahPdf ? 10 : 300
    let galat = ''
    if (!adalahPdf && !adalahMp4) galat = 'Berkas tambahan harus berformat PDF atau MP4'
    else if (file.size > maksMb * 1024 * 1024) galat = `Berkas melebihi batas ${maksMb} MB`
    if (galat) {
      setGalatFile((s) => ({ ...s, tambahan: galat }))
      return
    }
    if (!kodeAktif) {
      setGalatFile((s) => ({ ...s, tambahan: 'Simpan Form Pengajuan dulu, lalu berkas bisa diunggah.' }))
      return
    }
    setGalatFile((s) => ({ ...s, tambahan: '' }))
    setUnggahJenis('tambahan')
    try {
      await api.unggahBerkasTambahan(kodeAktif, file)
      setBerkas(await api.berkasPengajuan(kodeAktif))
    } catch (err) {
      setGalatFile((s) => ({ ...s, tambahan: `Berkas tambahan: ${err.message}` }))
    } finally {
      setUnggahJenis('')
    }
  }

  const pilihBerkas = async (jenis, file) => {
    if (jenis === 'tambahan') return pilihBerkasTambahan(file)
    if (!file) return
    const b = BERKAS.find((x) => x.kunci === jenis)
    let galat = ''
    if (!file.name.toLowerCase().endsWith(`.${b.format.toLowerCase()}`)) galat = `${b.label} harus berformat ${b.format}`
    else if (file.size > b.maks * 1024 * 1024) galat = `${b.label} melebihi batas ${b.maks} MB`
    if (galat) {
      setGalatFile((s) => ({ ...s, [jenis]: galat }))
      return
    }
    if (!kodeAktif) {
      setGalatFile((s) => ({ ...s, [jenis]: 'Simpan Form Pengajuan dulu, lalu berkas bisa diunggah.' }))
      return
    }
    setGalatFile((s) => ({ ...s, [jenis]: '' }))
    setUnggahJenis(jenis)
    try {
      await api.unggahBerkas(kodeAktif, jenis, file)
      setBerkas(await api.berkasPengajuan(kodeAktif))
    } catch (err) {
      setGalatFile((s) => ({ ...s, [jenis]: `${b.label}: ${err.message}` }))
    } finally {
      setUnggahJenis('')
    }
  }

  const kirim = async (e) => {
    e.preventDefault()
    let payload
    try {
      payload = payloadPengajuan(values) // koordinat dipisah menjadi latitude dan longitude
    } catch (err) {
      setSimpan({ busy: false, teks: err.message, galat: true })
      return
    }
    setSimpan({ busy: true, teks: '', galat: false })
    try {
      let target = kode
      if (!kode) {
        const dibuat = await api.create('pengajuan', { ...payload, dibuat_oleh: payload.dibuat_oleh || user?.nama || user?.username || '' })
        setDaftar((d) => [...(d || []), dibuat])
        target = dibuat.kode
        setKodeAktif(target) // tombol Unggah langsung aktif
        if (popup) onKodeBaru?.(target) // popup: kode baru dikabarkan ke pemanggil (halaman form dikosongkan setelah simpan)
      } else {
        const baru = await api.update('pengajuan', kode, payload)
        setDaftar((d) => d.map((r) => (r.kode === kode ? { ...r, ...baru } : r)))
      }
      if (popup) {
        onSelesai?.() // popup Lengkapi ditutup setelah simpan
      } else {
        // Halaman: setelah tersimpan, semua isian dikosongkan (termasuk hasil simulasi) dan halaman kembali ke form kosong.
        setValues({ jenis_akad: 'Konven', jenis_margin: 'Anuitas' })
        setDariSimulasi(null)
        setBerkas({})
        setKodeAktif('')
        onSelesai?.()
      }
      setSimpan({ busy: false, teks: `Form pengajuan ${target} tersimpan.`, galat: false })
    } catch (err) {
      setSimpan({ busy: false, teks: err.message, galat: true })
    }
  }

  // Snapshot dari Simulasi diutamakan; bila tidak ada, pakai data simulasi yang tersimpan di pengajuan ini.
  const hasilTampil = dariSimulasi?.hasil ?? hasilDariPengajuan(daftar?.find((r) => r.kode === kode))

  if (error && !daftar) return <div className="alert" role="alert">{error}</div>
  if (!daftar || !opsi.simulasi || !opsi.pelayanan) {
    return <div className="card empty" role="status">Memuat…</div>
  }

  const labelBerkas = (kunci) => semuaBerkas.find((b) => b.kunci === kunci)?.label || kunci
  const bagian = (judul) => SECTIONS.filter((s) => judul.includes(s.judul))

  // Isi pratinjau kanan (popup): berkas tersimpan yang dipilih.
  const previewAda = previewServer.jenis === jenisPreview ? previewServer.url : ''
  const previewGalat = previewServer.jenis === jenisPreview ? previewServer.galat : ''
  // Berkas belum diunggah: pesan galat dari server (404) yang ditampilkan.
  const infoPreview = !kode
    ? 'Simpan pengajuan terlebih dahulu untuk melihat berkas.'
    : !jenisPreview ? 'Belum ada berkas yang diunggah' : previewGalat || 'Memuat…'
  const videoPreview = semuaBerkas.find((b) => b.kunci === jenisPreview)?.format === 'MP4'

  // Ambil Koordinat: membaca GPS perangkat dan mengisi koordinat "lat, lng". Bila gagal, koordinat tidak berubah.
  const ambilKoordinat = () => {
    if (!navigator.geolocation) {
      setGps({ busy: false, pesan: 'GPS tidak tersedia. Isi koordinat secara manual.' })
      return
    }
    setGps({ busy: true, pesan: '' })
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        const teks = `${pos.coords.latitude.toFixed(6)}, ${pos.coords.longitude.toFixed(6)}`
        setValues((s) => ({ ...s, koordinat: teks }))
        setGps({ busy: false, pesan: '' })
      },
      (err) => {
        setGps({
          busy: false,
          pesan: err.code === 1 ? 'Izin lokasi ditolak. Isi koordinat secara manual.' : 'GPS tidak tersedia. Isi koordinat secara manual.',
        })
      },
      { enableHighAccuracy: true, timeout: 15000 },
    )
  }

  // Peta Google Maps di bawah isian Koordinat, hanya bila koordinatnya valid.
  const petaKoord = petaUrl(values.koordinat)
  const sectionMarkup = (s) => (
    <fieldset key={s.judul} className="form-section cols">
      <legend>{s.judul}</legend>
      {s.fields.map((f) => (
        <Fragment key={f.key}>
          <label htmlFor={`fp-${f.key}`} className={f.lebar === 'penuh' ? 'penuh' : undefined}>
            <span>{f.label}</span>
            {control(f)}
          </label>
          {f.ambilGps && (
            <div style={{ gridColumn: '1 / -1', display: 'flex', alignItems: 'center', gap: '8px', flexWrap: 'wrap' }}>
              <button type="button" className="btn-outline" onClick={ambilKoordinat} disabled={gps.busy || simpan.busy}>
                {gps.busy ? 'Mengambil…' : 'Ambil Koordinat'}
              </button>
              {gps.pesan && <small className="error-text" role="alert">{gps.pesan}</small>}
            </div>
          )}
          {f.key === 'koordinat' && !petaKoord && (
            <small className="muted" style={{ gridColumn: '1 / -1' }}>Koordinat belum diisi</small>
          )}
          {f.key === 'koordinat' && petaKoord && (
            <iframe
              title="Peta koordinat"
              src={petaKoord}
              style={{ gridColumn: '1 / -1', width: '100%', height: '240px', border: 0, borderRadius: 'var(--radius)' }}
            />
          )}
        </Fragment>
      ))}
    </fieldset>
  )

  // Kartu hasil simulasi (hanya dibaca), dipakai di halaman dan popup.
  const hasilMarkup = hasilTampil ? (
    <div className="card">
      <div className="hasil-judul">Hasil Simulasi (tidak dapat diubah)</div>
      <HasilTabel hasil={hasilTampil} ringkas />
    </div>
  ) : kode ? (
    <div className="card muted">Tidak ada data simulasi</div>
  ) : null

  // Simpan nama tampilan baru. Nama file di disk tidak berubah; hanya nama yang tampil di website.
  const simpanNama = async (kunci, ext) => {
    setGantiNama((s) => ({ ...s, busy: true, galat: '' }))
    try {
      const nama = tanpaEkstensi(gantiNama.teks.trim(), ext).trim()
      await api.gantiNamaBerkas(kodeAktif, kunci, nama + ext)
      setBerkas(await api.berkasPengajuan(kodeAktif))
      setGantiNama({ kunci: '', teks: '', galat: '', busy: false })
    } catch (err) {
      setGantiNama((s) => ({ ...s, busy: false, galat: err.message }))
    }
  }

  // Pilihan jenis berkas di popup: format dan accept untuk input file.
  const unggahPilihan = pilihJenis === 'tambahan'
    ? { format: 'PDF atau MP4', accept: '.pdf,.mp4,application/pdf,video/mp4' }
    : BERKAS.find((b) => b.kunci === pilihJenis)

  // Daftar berkas dan form unggah. Pratinjau dipilih dari panel kanan (tab berkas), tanpa tombol Lihat di tiap baris.
  const berkasMarkup = (
    <div>
      {!kodeAktif && <p className="muted">Simpan Form Pengajuan terlebih dahulu. Setelah tersimpan, berkas bisa diunggah satu per satu.</p>}
      {semuaBerkas.filter((b) => !b.readonly || berkas[b.kunci] !== undefined).map((b) => {
        const info = berkas[b.kunci]
        const galat = galatFile[b.kunci]
        const status = galat || (unggahJenis === b.kunci
          ? 'Mengunggah…'
          : info?.ada ? `Sudah diunggah (${ukuranKb(info.ukuran)})` : 'Belum ada berkas')
        return (
          <Fragment key={b.kunci}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: '8px', padding: '8px 0', borderBottom: '1px solid var(--border)' }}>
            <div style={{ minWidth: 0, overflowWrap: 'anywhere' }}>
              {/* Nama yang tampil = nama file asli saat diunggah (Mich, 2026-12-21). */}
              <div>{info?.ada && info.nama ? info.nama : b.label} <span className="muted">({b.format}, maks {b.maks} MB)</span></div>
              <small className={galat ? 'error-text' : 'muted'} role={galat ? 'alert' : undefined}>{status}</small>
            </div>
            <div style={{ display: 'flex', gap: '6px', flexShrink: 0 }}>
              {!popup && !b.readonly && (
                <>
                  <button type="button" style={gayaTombolSekunder} onClick={() => fileRef.current[b.kunci]?.click()} disabled={!kodeAktif || unggahJenis !== ''} aria-label={`Unggah ${b.label}`}>
                    {unggahJenis === b.kunci ? 'Mengunggah…' : 'Unggah'}
                  </button>
                  <input
                    ref={(el) => { fileRef.current[b.kunci] = el }}
                    type="file"
                    accept={b.accept}
                    hidden
                    onChange={(e) => {
                      const file = e.target.files?.[0]
                      pilihBerkas(b.kunci, file)
                      e.target.value = ''
                    }}
                  />
                </>
              )}
              {!b.readonly && info?.ada && (
                <button type="button" style={gayaTombolSekunder} onClick={() => setGantiNama({ kunci: b.kunci, teks: tanpaEkstensi(info.nama || '', ekstensiBerkas(b.format)), galat: '', busy: false })} disabled={simpan.busy || unggahJenis !== ''} aria-label={`Ganti nama ${b.label}`}>
                  Ganti Nama
                </button>
              )}
              {!b.readonly && (
              <button type="button" style={gayaTombolSekunder} onClick={() => setHapusJenis(b.kunci)} disabled={!info?.ada || simpan.busy || unggahJenis !== ''} aria-label={`Hapus ${b.label}`}>
                Hapus
              </button>
              )}
            </div>
          </div>
          {gantiNama.kunci === b.kunci && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', padding: '8px 0', borderBottom: '1px solid var(--border)' }}>
              <label>
                Nama file
                <span style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
                  <input type="text" value={gantiNama.teks} onChange={(e) => setGantiNama((s) => ({ ...s, teks: e.target.value }))} maxLength={150} style={{ flex: 1 }} />
                  <span className="muted" aria-label="Ekstensi tetap">{ekstensiBerkas(b.format)}</span>
                </span>
              </label>
              {gantiNama.galat && <small className="error-text" role="alert">{gantiNama.galat}</small>}
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '6px' }}>
                <button type="button" style={gayaTombolSekunder} onClick={() => setGantiNama({ kunci: '', teks: '', galat: '', busy: false })} disabled={gantiNama.busy}>Batal</button>
                <button type="button" className="btn-primary" onClick={() => simpanNama(b.kunci, ekstensiBerkas(b.format))} disabled={gantiNama.busy || !gantiNama.teks.trim()}>
                  {gantiNama.busy ? 'Menyimpan…' : 'Simpan Nama'}
                </button>
              </div>
            </div>
          )}
          </Fragment>
        )
      })}

      {popup && (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '10px', marginTop: '14px' }}>
        <label>
          Jenis berkas
          <select value={pilihJenis} onChange={(e) => setPilihJenis(e.target.value)} disabled={!kode || unggahJenis !== ''}>
            {BERKAS.map((b) => <option key={b.kunci} value={b.kunci}>{b.label}</option>)}
            <option value="tambahan">Tambah Berkas Baru</option>
          </select>
        </label>
        <label>
          File ({unggahPilihan?.format})
          <input
            type="file"
            accept={unggahPilihan?.accept}
            disabled={!kode || unggahJenis !== ''}
            onChange={(e) => {
              const file = e.target.files?.[0]
              pilihBerkas(pilihJenis, file)
              e.target.value = ''
            }}
          />
        </label>
        <p className="muted" style={{ margin: 0 }}>Pilih satu berkas, lalu langsung terunggah. Tidak perlu menekan Simpan.</p>
        {galatFile.tambahan && <small className="error-text" role="alert">{galatFile.tambahan}</small>}
      </div>
      )}
    </div>
  )

  const pesanSimpan = simpan.teks && (
    <div className={simpan.galat ? 'alert' : 'success'} role={simpan.galat ? 'alert' : 'status'}>{simpan.teks}</div>
  )
  const tombolSimpan = (
    <button type="submit" className="btn-primary" disabled={simpan.busy}>{simpan.busy ? 'Menyimpan…' : 'Simpan Form Pengajuan'}</button>
  )
  const dialogHapus = hapusJenis && createPortal(
    <ConfirmDelete
      title="Berkas"
      label={labelBerkas(hapusJenis)}
      onClose={() => setHapusJenis('')}
      onConfirm={async () => {
        await api.hapusBerkas(kode, hapusJenis)
        setBerkas(await api.berkasPengajuan(kode))
        if (previewJenis === hapusJenis) setPreviewJenis('')
        setHapusJenis('')
      }}
    />,
    document.body,
  )

  // Halaman Form Pengajuan: form normal satu kolom, tanpa tab dan tanpa pratinjau.
  if (!popup) {
    return (
      <>
        {error && <div className="alert" role="alert">{error}</div>}
        <form className="card form-normal" onSubmit={kirim}>
          {hasilMarkup}
          {SECTIONS.map(sectionMarkup)}
          <fieldset className="form-section">
            <legend>Berkas</legend>
            {berkasMarkup}
          </fieldset>
          {pesanSimpan}
          <div className="sim-actions">{tombolSimpan}</div>
        </form>
        {dialogHapus}
      </>
    )
  }

  // Popup Lengkapi: dua kolom dengan tab dan pratinjau berkas di kanan.
  return (
    <>
      {error && <div className="alert" role="alert">{error}</div>}

      <form className="form-dua-kolom" onSubmit={kirim}>
        <div className="form-grid kolom-kiri">
          <div role="tablist" aria-label="Bagian form pengajuan" style={{ display: 'flex', gap: '6px', flexWrap: 'wrap', paddingBottom: '12px', borderBottom: '1px solid var(--border)' }}>
            {TAB.map((t) => (
              <button key={t.key} type="button" role="tab" aria-selected={tab === t.key} onClick={() => setTab(t.key)} style={gayaTab(tab === t.key)}>
                {t.label}
              </button>
            ))}
          </div>

          {tab === 'pensiun' && bagian(TAB[0].judul).map(sectionMarkup)}

          {tab === 'pinjaman' && (
            <>
              {/* Hasil simulasi hanya dibaca: dari snapshot Simulasi, atau dari kolom sim_ pengajuan yang tersimpan. */}
              {hasilMarkup}
              {bagian(TAB[1].judul).map(sectionMarkup)}
            </>
          )}

          {tab === 'berkas' && berkasMarkup}

          {pesanSimpan}
          <div className="sim-actions">{tombolSimpan}</div>
        </div>

        {/* HP: area pratinjau dibuat ringkas (sekitar 120 px): tab berkas dan tombol Buka berkas. */}
        <div className="pratinjau-berkas" style={pratinjauHp() ? { maxHeight: '120px', overflowY: 'auto' } : undefined}>
          <div className="muted" style={{ padding: '8px 12px', borderBottom: '1px solid var(--border)', fontSize: '.85rem' }}>
            <div role="group" aria-label="Pilih berkas untuk pratinjau" style={{ display: 'flex', gap: '6px', flexWrap: 'wrap' }}>
              {adaList.length === 0 && <span className="muted">Belum ada berkas yang diunggah</span>}
              {adaList.map((b) => (
                <button key={b.kunci} type="button" aria-pressed={jenisPreview === b.kunci} onClick={() => setPreviewJenis(b.kunci)} style={gayaTab(jenisPreview === b.kunci)}>
                  {berkas[b.kunci]?.nama || b.label}
                </button>
              ))}
            </div>
          </div>
          {previewAda ? (
            pratinjauHp()
              // HP: iframe PDF sering diunduh, jadi tombol membuka berkas di tab baru yang memakai penampil bawaan.
              ? <div className="pratinjau-kosong"><button type="button" className="btn-primary" onClick={() => window.open(previewAda, '_blank', 'noopener')}>Buka berkas</button></div>
              : videoPreview
                ? <video controls src={previewAda} title="Pratinjau video" />
                : <iframe title="Pratinjau berkas" src={previewAda} />
          ) : (
            <div className="pratinjau-kosong"><span className="muted">{infoPreview}</span></div>
          )}
        </div>
      </form>

      {dialogHapus}
    </>
  )
}
