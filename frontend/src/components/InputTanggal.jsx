import { useState } from 'react'
import { cekTanggal } from '../format.jsx'

// Isian tanggal (YYYY-MM-DD). Bila tanggal tidak valid, misalnya 31 November atau 30 Februari,
// notice kecil tampil di bawah isian. `onChange` menerima nilai tanggal (string).
export default function InputTanggal({ id, name, value, onChange, required, disabled, min, max, describedBy }) {
  // Browser memberi nilai kosong bila tanggal yang diketik belum lengkap atau tidak ada di kalender.
  const [tidakLengkap, setTidakLengkap] = useState(false)
  const pesan = tidakLengkap ? 'Tanggal belum lengkap atau tidak ada di kalender, misalnya 31 November atau 30 Februari.' : cekTanggal(value)
  const noticeId = `${id}-notice`

  return (
    <>
      <input
        id={id}
        name={name}
        type="date"
        value={value ?? ''}
        required={required}
        disabled={disabled}
        min={min}
        max={max}
        aria-invalid={pesan ? true : undefined}
        aria-describedby={pesan ? noticeId : describedBy}
        onChange={(e) => {
          setTidakLengkap(e.target.validity.badInput)
          onChange(e.target.value)
        }}
      />
      {pesan && (
        <small id={noticeId} className="error-text" role="alert">
          {pesan}
        </small>
      )}
    </>
  )
}
