import { useEffect, useState } from 'react'
import { api } from '../api'
import Modal from './Modal'

// Tambah Role (Daftar Role). Hak akses menu awal disalin dari role yang dipilih, lalu bisa diubah lewat Akses menu.
// Kode role dan awalan kode user dibuat otomatis dari nama.
export default function RoleBaruModal({ onClose, onSaved }) {
  const [nama, setNama] = useState('')
  const [salinDari, setSalinDari] = useState('')
  const [pilihan, setPilihan] = useState([])
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    api
      .master('roles')
      .then((d) => setPilihan(d.rows))
      .catch((e) => setErr(e.message))
  }, [])

  const simpan = async (e) => {
    e.preventDefault()
    if (!salinDari) {
      setErr('Pilih role yang hak aksesnya akan disalin.')
      return
    }
    setBusy(true)
    setErr('')
    try {
      const role = await api.buatRole({ nama, salin_dari: salinDari })
      onSaved(`Role ${role.nama} (${role.kode}) berhasil ditambahkan. Awalan kode user: ${role.prefix}. Hak akses bisa diubah lewat Akses menu.`)
    } catch (ex) {
      setErr(ex.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Tambah Role"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="form-role-baru" className="btn-primary" disabled={busy}>
            {busy ? 'Menyimpan…' : 'Tambah Role'}
          </button>
        </>
      }
    >
      <form id="form-role-baru" className="form-section cols" onSubmit={simpan}>
        {err && <div className="alert penuh" role="alert">{err}</div>}
        <p className="muted penuh">
          Hak akses menu disalin dari role yang dipilih. Setelah itu, hak aksesnya bisa diubah lewat Akses menu.
        </p>
        <label className="penuh">
          <span>Nama Role</span>
          <input type="text" value={nama} onChange={(e) => setNama(e.target.value)} required minLength={3} maxLength={60} />
        </label>
        <label className="penuh">
          <span>Salin hak akses dari</span>
          <select value={salinDari} onChange={(e) => setSalinDari(e.target.value)} required>
            <option value="">Pilih role</option>
            {pilihan.map((r) => (
              <option key={r.kode} value={r.kode}>{r.nama}</option>
            ))}
          </select>
        </label>
      </form>
    </Modal>
  )
}
