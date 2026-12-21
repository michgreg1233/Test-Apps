// Koordinat pengajuan: satu isian "lat, lng" (contoh "-6.9175, 107.6191"), disimpan sebagai
// latitude dan longitude terpisah di database. Validasi juga dilakukan di backend (koordinat.go).

const POLA = /^\s*(-?\d+(?:\.\d+)?)\s*,\s*(-?\d+(?:\.\d+)?)\s*$/
const CONTOH = 'Contoh: -6.9175, 107.6191'

// parseKoordinat membaca isian "lat, lng". Melempar Error bila format atau rentang salah.
export function parseKoordinat(teks) {
  const m = POLA.exec(teks ?? '')
  if (!m) throw new Error(`Koordinat harus dua angka desimal dipisah koma. ${CONTOH}`)
  const lat = Number(m[1])
  const lng = Number(m[2])
  if (!(lat >= -90 && lat <= 90)) throw new Error('Latitude harus antara -90 dan 90.')
  if (!(lng >= -180 && lng <= 180)) throw new Error('Longitude harus antara -180 dan 180.')
  return { latitude: m[1], longitude: m[2] }
}

// formatKoordinat menggabung latitude dan longitude yang sudah tersimpan. Kosong bila keduanya kosong.
export function formatKoordinat(latitude, longitude) {
  const lat = latitude == null ? '' : String(latitude)
  const lng = longitude == null ? '' : String(longitude)
  if (!lat && !lng) return ''
  return `${lat}, ${lng}`
}

// payloadPengajuan mengubah isian form (dengan koordinat) menjadi data yang dikirim ke server.
// Melempar Error bila koordinat salah, sehingga data tidak disimpan.
export function payloadPengajuan(values) {
  const { koordinat, ...sisa } = values
  if (!(koordinat ?? '').trim()) return { ...sisa, latitude: '', longitude: '' }
  return { ...sisa, ...parseKoordinat(koordinat) }
}

// petaUrl: alamat Google Maps (embed) untuk koordinat, atau '' bila koordinat kosong atau tidak valid.
export function petaUrl(teks) {
  try {
    const { latitude, longitude } = parseKoordinat(teks)
    return `https://www.google.com/maps?q=${latitude},${longitude}&output=embed`
  } catch {
    return ''
  }
}
