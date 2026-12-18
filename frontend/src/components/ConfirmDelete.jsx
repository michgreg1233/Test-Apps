import { useState } from 'react'
import Modal from './Modal'

export default function ConfirmDelete({ title, label, onConfirm, onClose }) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const confirm = async () => {
    setBusy(true)
    setError('')
    try {
      await onConfirm()
    } catch (err) {
      setError(err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title={`Hapus ${title}`}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="button" className="btn-danger" onClick={confirm} disabled={busy} aria-busy={busy}>
            {busy ? 'Menghapus…' : 'Hapus'}
          </button>
        </>
      }
    >
      {error && <div className="alert" role="alert">{error}</div>}
      <p>
        Yakin ingin menghapus <b>{label}</b>? Tindakan ini tidak bisa dibatalkan.
      </p>
    </Modal>
  )
}
