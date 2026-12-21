import { useState } from 'react'
import Modal from './Modal'
import { gayaTombolSekunder } from '../gayaUi'

// Popup catatan wajib untuk aksi yang mengubah tahap: Setujui, Tolak, Revisi, Approve (Mich, 2026-12-21).
// Catatan dari user yang melakukan aksi dikirim bersama aksi itu.
//   judul    judul popup, mis. "Tolak pengajuan PGJ-0001"
//   aksi     nama aksi untuk label, mis. "Tolak"
//   tombol   teks tombol kirim, mis. "Tolak pengajuan"
//   onKirim  async (catatan) → true bila berhasil. Bila tidak true, popup tetap terbuka.
//   onClose  menutup popup
const MAKS = 500

export default function CatatanModal({ judul, aksi, tombol, onKirim, onClose }) {
  const [teks, setTeks] = useState('')
  const [kirim, setKirim] = useState(false)
  const [galat, setGalat] = useState('')
  const kosong = !teks.trim()

  const submit = async (e) => {
    e.preventDefault()
    if (kosong) return
    setKirim(true)
    setGalat('')
    try {
      const hasil = await onKirim(teks.trim())
      if (hasil !== true) setKirim(false)
    } catch (err) {
      setGalat(err.message)
      setKirim(false)
    }
  }

  return (
    <Modal title={judul} onClose={onClose}>
      <form onSubmit={submit} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
        <label>
          Catatan {aksi} (wajib)
          <textarea
            rows={4}
            maxLength={MAKS}
            value={teks}
            onChange={(e) => setTeks(e.target.value)}
            autoFocus
            style={{ padding: '8px 12px', border: '1px solid var(--border-strong)', borderRadius: 'var(--radius)', font: 'inherit', resize: 'vertical', minHeight: '84px', width: '100%', boxSizing: 'border-box', background: 'var(--surface)' }}
          />
        </label>
        <small className="muted">{teks.length}/{MAKS}</small>
        {galat && <p className="error-text" role="alert" style={{ margin: 0 }}>{galat}</p>}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '8px' }}>
          <button type="button" style={gayaTombolSekunder} onClick={onClose} disabled={kirim}>Batal</button>
          <button type="submit" className="btn-primary" disabled={kosong || kirim}>
            {kirim ? 'Menyimpan…' : tombol}
          </button>
        </div>
      </form>
    </Modal>
  )
}
