import { useEffect, useRef, useState } from 'react'
import { api } from '../api'

const MAKS_SISI = 640 // foto bukti diperkecil ke 640 px sebelum dikirim

// Membaca file gambar, memperkecil sisi terpanjang, lalu mengembalikan data URL JPEG.
function kecilkanGambar(file) {
  return new Promise((resolve, reject) => {
    if (!file.type.startsWith('image/')) return reject(new Error('File harus berupa gambar (JPG, PNG, atau WebP)'))
    const img = new Image()
    img.onload = () => {
      const skala = Math.min(1, MAKS_SISI / Math.max(img.width, img.height))
      const canvas = document.createElement('canvas')
      canvas.width = Math.round(img.width * skala)
      canvas.height = Math.round(img.height * skala)
      canvas.getContext('2d').drawImage(img, 0, 0, canvas.width, canvas.height)
      resolve(canvas.toDataURL('image/jpeg', 0.8))
    }
    img.onerror = () => reject(new Error('Gambar tidak bisa dibaca'))
    img.src = URL.createObjectURL(file)
  })
}

// Foto bukti bahwa unit barang benar ada. Bisa diunggah dan dihapus bila bisaUbah.
export default function FotoBukti({ kode, bisaUbah }) {
  const [foto, setFoto] = useState(null) // null = memuat
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const input = useRef(null)

  useEffect(() => {
    let alive = true
    api
      .saranaFoto(kode)
      .then((d) => alive && setFoto(d.foto))
      .catch((e) => alive && setError(e.message))
    return () => {
      alive = false
    }
  }, [kode])

  const kirim = async (data) => {
    setError('')
    setBusy(true)
    try {
      if (data) await api.saranaSimpanFoto(kode, data)
      else await api.saranaHapusFoto(kode)
      setFoto(data || '')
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
      await kirim(await kecilkanGambar(file))
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="foto-bukti">
      <div className="foto-bukti-gambar">
        {foto ? (
          <img src={foto} alt={`Foto bukti unit ${kode}`} />
        ) : (
          <div className="foto-bukti-kosong" aria-hidden="true">{foto === null ? 'Memuat…' : 'Belum ada foto'}</div>
        )}
      </div>
      <div className="foto-bukti-aksi">
        {error && <div className="alert" role="alert">{error}</div>}
        {bisaUbah && (
          <>
            <input ref={input} type="file" accept="image/jpeg,image/png,image/webp" onChange={pilih} hidden id={`foto-bukti-${kode}`} />
            <button type="button" className="btn-outline" disabled={busy} onClick={() => input.current?.click()}>
              {foto ? 'Ganti foto' : 'Unggah foto bukti'}
            </button>
            {foto && (
              <button type="button" className="btn-outline" disabled={busy} onClick={() => kirim('')}>Hapus foto</button>
            )}
          </>
        )}
        <small className="muted">Foto barang di lokasinya sebagai bukti. JPG, PNG, atau WebP, diperkecil otomatis.</small>
      </div>
    </div>
  )
}
