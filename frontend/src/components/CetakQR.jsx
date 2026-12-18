import { useEffect, useRef } from 'react'
import { createPortal } from 'react-dom'
import { api } from '../api'

// Lembar cetak label QR: satu kotak per unit, siap ditempel di barang fisiknya.
// Komponen ini dipasang saat tombol Cetak ditekan; dialog cetak dibuka setelah semua QR termuat.
// Tampilannya hanya terlihat saat dicetak (lihat .cetak-qr-sheet di index.css).
export default function CetakQR({ barang, units, onSelesai }) {
  const termuat = useRef(0)
  const selesai = useRef(onSelesai)

  useEffect(() => {
    selesai.current = onSelesai
  }, [onSelesai])

  useEffect(() => {
    if (units.length === 0) {
      selesai.current()
      return
    }
    // Kalau gambar tidak selesai dalam 5 detik, dialog tetap dibuka.
    const batas = setTimeout(() => {
      window.print()
      selesai.current()
    }, 5000)
    return () => clearTimeout(batas)
  }, [units])

  const satuSelesai = () => {
    termuat.current += 1
    if (termuat.current === units.length) {
      setTimeout(() => {
        window.print()
        selesai.current()
      }, 50)
    }
  }

  return createPortal(
    <div className="cetak-qr-sheet" aria-hidden="true">
      {units.map((u) => (
        <div className="cetak-qr-label" key={u.kode}>
          <img src={api.saranaQrUrl(u.kode)} alt="" width="130" height="130" onLoad={satuSelesai} onError={satuSelesai} />
          <div className="cetak-qr-kode">{u.kode}</div>
          <div className="cetak-qr-nama">{barang.nama} ({barang.kode})</div>
          <div className="cetak-qr-lokasi">{u.lokasi}</div>
        </div>
      ))}
    </div>,
    document.body,
  )
}
