import { useState } from 'react'
import { api } from '../api'
import Modal from './Modal'

// Tambah atau ubah jenis barang. Kode barang tidak bisa diubah setelah dibuat.
export default function BarangModal({ barang, onClose, onSaved }) {
  const [kode, setKode] = useState(barang?.kode ?? '')
  const [nama, setNama] = useState(barang?.nama ?? '')
  const [departemen, setDepartemen] = useState(barang?.departemen ?? '')
  const [satuan, setSatuan] = useState(barang?.satuan ?? '')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  const ubah = Boolean(barang)

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSaving(true)
    try {
      const data = { kode, nama, departemen, satuan }
      await api.saranaSimpanBarang(ubah ? barang.kode : '', data)
      onSaved(ubah ? `Barang ${barang.kode} berhasil diubah.` : `Barang ${kode.toUpperCase()} berhasil ditambahkan.`)
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  return (
    <Modal
      title={ubah ? `Ubah Barang ${barang.kode}` : 'Tambah Barang'}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="barang-form" className="btn-primary" disabled={saving} aria-busy={saving}>
            {saving ? 'Menyimpan…' : 'Simpan'}
          </button>
        </>
      }
    >
      <form id="barang-form" className="form-grid" onSubmit={onSubmit}>
        {error && <div className="alert" role="alert">{error}</div>}
        <label htmlFor="barang-kode">
          <span>Kode Barang <span className="req">*</span></span>
          <input
            id="barang-kode"
            value={kode}
            onChange={(e) => setKode(e.target.value)}
            disabled={ubah}
            required
            maxLength={20}
            autoComplete="off"
            spellCheck={false}
          />
          <small className="muted">Huruf, angka, atau tanda hubung. Contoh: PRT untuk printer.</small>
        </label>
        <label htmlFor="barang-nama">
          <span>Nama Barang <span className="req">*</span></span>
          <input id="barang-nama" value={nama} onChange={(e) => setNama(e.target.value)} required maxLength={100} />
        </label>
        <label htmlFor="barang-departemen">
          <span>Departemen Terkait</span>
          <input id="barang-departemen" value={departemen} onChange={(e) => setDepartemen(e.target.value)} maxLength={100} />
        </label>
        <label htmlFor="barang-satuan">
          <span>Satuan</span>
          <input id="barang-satuan" value={satuan} onChange={(e) => setSatuan(e.target.value)} maxLength={30} placeholder="PCS" />
        </label>
      </form>
    </Modal>
  )
}
