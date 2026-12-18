import { useEffect, useState } from 'react'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import Modal from './Modal'

// Membuat akun login untuk karyawan Pusat. Role Asisten Direktur hanya bisa diberikan oleh Asisten Direktur.
export default function AkunModal({ karyawan, onClose, onSaved }) {
  const { user } = useAuth()
  const [roles, setRoles] = useState([])
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState('KARYAWAN')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    let alive = true
    api
      .master('roles')
      .then((d) => {
        if (!alive) return
        const list = d.rows.filter((r) => r.kode !== 'ASDIR' || user.kelola)
        setRoles(list)
      })
      .catch((e) => alive && setError(e.message))
    return () => {
      alive = false
    }
  }, [user.kelola])

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSaving(true)
    try {
      await api.buatAkun(karyawan.kode, { username, password, role })
      onSaved(`Akun ${username} berhasil dibuat untuk ${karyawan.nama}.`)
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  return (
    <Modal
      title={`Buat Akun Login: ${karyawan.nama}`}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="akun-form" className="btn-primary" disabled={saving} aria-busy={saving}>
            {saving ? 'Menyimpan…' : 'Buat Akun'}
          </button>
        </>
      }
    >
      <form id="akun-form" className="form-grid" onSubmit={onSubmit}>
        {error && <div className="alert" role="alert">{error}</div>}
        <div className="kode-info">Karyawan: <b>{karyawan.kode}</b>. Akun ini dipakai untuk login dan absensi.</div>
        <label htmlFor="akun-username">
          <span>Username <span className="req">*</span></span>
          <input
            id="akun-username"
            name="username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
            autoComplete="off"
            spellCheck={false}
          />
          <small className="muted">3–32 karakter: huruf kecil, angka, titik, _ atau -</small>
        </label>
        <label htmlFor="akun-password">
          <span>Kata sandi awal <span className="req">*</span></span>
          <input
            id="akun-password"
            name="password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            minLength={8}
            autoComplete="new-password"
          />
          <small className="muted">Minimal 8 karakter. Karyawan bisa mengubahnya di Profil Saya.</small>
        </label>
        <label htmlFor="akun-role">
          <span>Role <span className="req">*</span></span>
          <select id="akun-role" name="role" value={role} onChange={(e) => setRole(e.target.value)} required>
            {roles.map((r) => (
              <option key={r.kode} value={r.kode}>{r.nama}</option>
            ))}
          </select>
        </label>
      </form>
    </Modal>
  )
}
