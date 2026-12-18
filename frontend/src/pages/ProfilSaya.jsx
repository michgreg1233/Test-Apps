import { useEffect, useRef, useState } from 'react'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import AksesTree from '../components/AksesTree'
import Modal from '../components/Modal'
import { PRESET_GRADASI, PRESET_WARNA, latarWarna, pecahWarna, terapkanWarna, teksUntuk } from '../tema'

const MAKS_SISI = 256 // foto diperkecil ke 256 px dan disimpan sebagai JPEG
const WARNA_BAWAAN = '#08285f'
const WARNA_BAWAAN_AKHIR = '#1f5fa8'

// Membaca file gambar, memotong bujur sangkar di tengah, lalu mengembalikan data URL JPEG kecil.
function kecilkanFoto(file) {
  return new Promise((resolve, reject) => {
    if (!file.type.startsWith('image/')) return reject(new Error('File harus berupa gambar (JPG, PNG, atau WebP)'))
    const img = new Image()
    img.onload = () => {
      const sisi = Math.min(img.width, img.height)
      const canvas = document.createElement('canvas')
      canvas.width = canvas.height = MAKS_SISI
      const ctx = canvas.getContext('2d')
      ctx.drawImage(img, (img.width - sisi) / 2, (img.height - sisi) / 2, sisi, sisi, 0, 0, MAKS_SISI, MAKS_SISI)
      resolve(canvas.toDataURL('image/jpeg', 0.85))
    }
    img.onerror = () => reject(new Error('Gambar tidak bisa dibaca'))
    img.src = URL.createObjectURL(file)
  })
}

export default function ProfilSaya({ menu, sub }) {
  const { user, setUser } = useAuth()
  const [aksesBuka, setAksesBuka] = useState(false)
  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      <div className="profil-grid">
        <div className="card profile-card">
          <dl>
            <dt>Kode</dt>
            <dd>{user.kode}</dd>
            <dt>Username</dt>
            <dd>{user.username}</dd>
            <dt>Nama</dt>
            <dd>{user.name}</dd>
            <dt>Role</dt>
            <dd>{user.role_nama || user.role} <span className="muted">({user.role})</span></dd>
          </dl>
          <button type="button" className="btn-outline" style={{ marginTop: 12 }} onClick={() => setAksesBuka(true)}>
            Akses menu
          </button>
        </div>
        <FormData user={user} onSaved={setUser} />
        <FormWarna user={user} onSaved={setUser} />
        <FotoProfil />
      </div>
      {aksesBuka && (
        <Modal title="Akses menu" onClose={() => setAksesBuka(false)} wide>
          <AksesTree user={user} />
        </Modal>
      )}
    </section>
  )
}

// Warna sidebar: satu warna atau gradasi dua warna. Langsung terlihat, lalu disimpan ke akun user.
function FormWarna({ user, onSaved }) {
  const [error, setError] = useState('')
  const [ok, setOk] = useState('')
  const [busy, setBusy] = useState(false)
  const aktif = user.warna_sidebar || ''
  const [pratinjau, setPratinjau] = useState(aktif) // warna yang sedang ditunjuk di pemilih warna
  const [mode, setMode] = useState(aktif.includes(',') ? 'gradasi' : 'tunggal')

  // Menyimpan warna ke akun. Bila gagal, warna kembali ke pilihan sebelumnya.
  const simpan = async (warna) => {
    if (warna === aktif || busy) return
    setError('')
    setOk('')
    terapkanWarna(warna)
    setPratinjau(warna)
    setBusy(true)
    try {
      await api.setWarnaSidebar(warna)
      onSaved({ ...user, warna_sidebar: warna })
      setOk('Warna sidebar tersimpan')
    } catch (err) {
      terapkanWarna(aktif)
      setPratinjau(aktif)
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  // Dua warna gradasi: warna yang belum dipilih memakai nilai bawaan.
  const [warnaA = WARNA_BAWAAN, warnaB = WARNA_BAWAAN_AKHIR] = pecahWarna(pratinjau)
  const gabung = (a, b) => `${a},${b}`
  const daftar = mode === 'gradasi' ? PRESET_GRADASI : PRESET_WARNA
  const warnaChip = (w) => (w.nilai.includes(',') ? latarWarna(w.nilai) : w.warna)

  return (
    <div className="card profil-form">
      <h3>Warna Sidebar</h3>
      <p className="muted">Warna ini hanya untuk akun Anda dan tetap dipakai saat login lagi.</p>
      <div className="warna-panel">
        <div className="multi-options" role="group" aria-label="Jenis warna">
          <button type="button" className={`chip${mode === 'tunggal' ? ' on' : ''}`} aria-pressed={mode === 'tunggal'} onClick={() => setMode('tunggal')}>
            Warna tunggal
          </button>
          <button type="button" className={`chip${mode === 'gradasi' ? ' on' : ''}`} aria-pressed={mode === 'gradasi'} onClick={() => setMode('gradasi')}>
            Gradasi
          </button>
        </div>
        <div className="warna-chips" role="radiogroup" aria-label={mode === 'gradasi' ? 'Gradasi siap pakai' : 'Warna sidebar'}>
          {daftar.map((w) => (
            <button
              key={w.nama}
              type="button"
              role="radio"
              aria-checked={aktif === w.nilai}
              aria-label={w.nama}
              title={w.nama}
              className={`warna-chip${aktif === w.nilai ? ' aktif' : ''}`}
              style={{ '--chip': warnaChip(w) }}
              disabled={busy}
              onClick={() => simpan(w.nilai)}
            />
          ))}
        </div>
        <div className="warna-atur">
          {mode === 'tunggal' ? (
            <label>
              <span>Warna lain</span>
              <input
                type="color"
                value={warnaA}
                disabled={busy}
                onInput={(e) => { setPratinjau(e.target.value); terapkanWarna(e.target.value) }}
                onChange={(e) => simpan(e.target.value)}
                aria-label="Pilih warna sidebar"
              />
            </label>
          ) : (
            <>
              <label>
                <span>Warna awal</span>
                <input
                  type="color"
                  value={warnaA}
                  disabled={busy}
                  onInput={(e) => { const v = gabung(e.target.value, warnaB); setPratinjau(v); terapkanWarna(v) }}
                  onChange={(e) => simpan(gabung(e.target.value, warnaB))}
                  aria-label="Pilih warna awal gradasi"
                />
              </label>
              <label>
                <span>Warna akhir</span>
                <input
                  type="color"
                  value={warnaB}
                  disabled={busy}
                  onInput={(e) => { const v = gabung(warnaA, e.target.value); setPratinjau(v); terapkanWarna(v) }}
                  onChange={(e) => simpan(gabung(warnaA, e.target.value))}
                  aria-label="Pilih warna akhir gradasi"
                />
              </label>
            </>
          )}
          <button type="button" className="btn-outline" disabled={busy || !aktif} onClick={() => simpan('')}>
            Kembali ke bawaan
          </button>
        </div>
        <div className="warna-contoh" style={{ '--sidebar-bg': latarWarna(pratinjau) || WARNA_BAWAAN, '--sidebar-text': teksUntuk(pratinjau) }} aria-hidden="true">
          <span className="brand-logo">KC</span> Contoh tampilan sidebar
        </div>
      </div>
      {error && <div className="alert" role="alert">{error}</div>}
      {ok && <div className="success" role="status">{ok}</div>}
    </div>
  )
}

// Kartu Data Pribadi: isinya diubah lewat pop-up, supaya halaman profil tetap ringkas.
function FormData({ user, onSaved }) {
  const [buka, setBuka] = useState(false)
  const [ok, setOk] = useState('')

  const selesai = (u) => {
    onSaved(u)
    setBuka(false)
    setOk('Data pribadi tersimpan')
  }

  return (
    <div className="card profil-form">
      <h3>Data Pribadi</h3>
      <p className="muted">Nama dan kata sandi akun Anda. Username dan role hanya bisa diubah oleh Asisten Direktur.</p>
      {ok && <div className="success" role="status">{ok}</div>}
      <div>
        <button type="button" className="btn-primary" onClick={() => { setOk(''); setBuka(true) }}>
          Ubah Data Diri
        </button>
      </div>
      {buka && <FormDataModal user={user} onSaved={selesai} onClose={() => setBuka(false)} />}
    </div>
  )
}

// Pop-up Ubah Data Diri: nama, lalu kata sandi baru (opsional) dengan konfirmasinya.
function FormDataModal({ user, onSaved, onClose }) {
  const [nama, setNama] = useState(user.name)
  const [sandi, setSandi] = useState('')
  const [ulang, setUlang] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (e) => {
    e.preventDefault()
    setError('')
    if (sandi && sandi !== ulang) return setError('Ulangi kata sandi baru dengan benar')
    setBusy(true)
    try {
      const u = await api.updateProfil({ nama, password: sandi })
      onSaved({ ...user, ...u })
    } catch (err) {
      setError(err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Ubah Data Diri"
      kelas="modal-data"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose} disabled={busy}>Batal</button>
          <button type="submit" form="form-data-diri" className="btn-primary" disabled={busy}>
            {busy ? 'Menyimpan…' : 'Simpan'}
          </button>
        </>
      }
    >
      <form id="form-data-diri" className="form-grid form-data" onSubmit={submit}>
        <p className="data-ringkas">
          <span>Username <strong>{user.username}</strong></span>
          <span>Role <strong>{user.role_nama || user.role}</strong></span>
        </p>
        {error && <div className="alert" role="alert">{error}</div>}
        <fieldset className="kartu-bagian">
          <legend>Identitas</legend>
          <label>
            <span>Nama <span className="req">*</span></span>
            <input value={nama} onChange={(e) => setNama(e.target.value)} required maxLength={100} />
          </label>
        </fieldset>
        <fieldset className="kartu-bagian">
          <legend>Kata sandi</legend>
          <div className="form-dua-kolom">
            <label>
              <span>Kata sandi baru</span>
              <input type="password" autoComplete="new-password" value={sandi} onChange={(e) => setSandi(e.target.value)} minLength={8} />
            </label>
            <label>
              <span>Ulangi kata sandi baru</span>
              <input type="password" autoComplete="new-password" value={ulang} onChange={(e) => setUlang(e.target.value)} disabled={!sandi} />
            </label>
          </div>
          <small className="muted">Kosongkan bila tidak ingin mengganti. Minimal 8 karakter.</small>
        </fieldset>
      </form>
    </Modal>
  )
}

function FotoProfil() {
  const [foto, setFoto] = useState(null) // undefined = belum dimuat, '' = belum ada
  const [error, setError] = useState('')
  const [ok, setOk] = useState('')
  const [busy, setBusy] = useState(false)
  const input = useRef(null)

  useEffect(() => {
    let aktif = true
    api.getFoto().then((d) => aktif && setFoto(d.foto || '')).catch(() => aktif && setFoto(''))
    return () => { aktif = false }
  }, [])

  const kirim = async (data) => {
    setError('')
    setOk('')
    setBusy(true)
    try {
      await (data ? api.setFoto(data) : api.hapusFoto())
      setFoto(data)
      setOk(data ? 'Foto profil diganti' : 'Foto profil dihapus')
      window.dispatchEvent(new Event('profil-diubah'))
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  const pilih = async (e) => {
    const file = e.target.files?.[0]
    e.target.value = ''
    if (!file) return
    try {
      await kirim(await kecilkanFoto(file))
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="card profil-form">
      <h3>Foto Profil</h3>
      <p className="muted">Foto ini tampil di samping nama Koperasi Cempaka pada menu.</p>
      <div className="foto-row">
        <img className="foto-preview" src={foto || "/logo-koperasi.jpg"} alt={foto ? "Foto profil" : "Foto bawaan: logo perusahaan"} />
        <div className="foto-aksi">
          <input ref={input} type="file" accept="image/jpeg,image/png,image/webp" onChange={pilih} hidden id="foto-input" />
          <button type="button" className="btn-outline" disabled={busy} onClick={() => input.current?.click()}>
            {foto ? 'Ganti foto' : 'Pilih foto'}
          </button>
          {foto && (
            <button type="button" className="btn-outline" disabled={busy} onClick={() => kirim('')}>Hapus foto</button>
          )}
          <small className="muted">JPG, PNG, atau WebP. Foto dipotong persegi dan diperkecil otomatis.</small>
        </div>
      </div>
      {error && <div className="alert" role="alert">{error}</div>}
      {ok && <div className="success" role="status">{ok}</div>}
    </div>
  )
}
