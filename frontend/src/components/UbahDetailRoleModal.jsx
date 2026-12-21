import { useState } from 'react'
import { api } from '../api'
import Modal from './Modal'
import { gayaTombolSekunder } from '../gayaUi'

// Ubah detail role buatan (hanya Asisten Direktur; dicek juga di backend).
// Kode role dan awalan kode user tidak diubah di sini.
export default function UbahDetailRoleModal({ role, onClose, onSaved }) {
  const [nama, setNama] = useState(role.nama || '')
  const [deskripsi, setDeskripsi] = useState(role.deskripsi || '')
  const [galat, setGalat] = useState('')
  const [kirim, setKirim] = useState(false)

  const simpan = async (e) => {
    e.preventDefault()
    setGalat('')
    setKirim(true)
    try {
      await api.ubahDetailRole(role.kode, { nama, deskripsi })
      onSaved()
    } catch (err) {
      setGalat(err.message)
      setKirim(false)
    }
  }

  return (
    <Modal title={`Ubah Detail Role: ${role.kode}`} onClose={onClose}>
      <form onSubmit={simpan}>
        <p className="muted" style={{ margin: '0 0 12px' }}>
          Kode role <b>{role.kode}</b> dan awalan kode user <b>{role.prefix}</b> tidak bisa diubah.
        </p>
        <label style={{ display: 'block', marginBottom: '12px' }}>
          <span>Nama Role</span>
          <input
            type="text"
            value={nama}
            minLength={3}
            maxLength={60}
            required
            onChange={(e) => setNama(e.target.value)}
            style={{ display: 'block', width: '100%' }}
          />
        </label>
        <label style={{ display: 'block', marginBottom: '12px' }}>
          <span>Deskripsi</span>
          <textarea
            value={deskripsi}
            maxLength={300}
            rows={3}
            onChange={(e) => setDeskripsi(e.target.value)}
            style={{ display: 'block', width: '100%' }}
          />
        </label>
        {galat && <p className="error-text" role="alert" style={{ margin: '0 0 12px' }}>{galat}</p>}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '8px' }}>
          <button type="button" style={gayaTombolSekunder} onClick={onClose} disabled={kirim}>Batal</button>
          <button type="submit" className="btn-primary" disabled={kirim}>{kirim ? 'Menyimpan...' : 'Simpan'}</button>
        </div>
      </form>
    </Modal>
  )
}
