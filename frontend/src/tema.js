// Warna sidebar pilihan user. Formatnya:
//   ''                  → warna bawaan dari index.css
//   '#rrggbb'           → satu warna
//   '#rrggbb,#rrggbb'   → gradasi dari warna pertama (atas) ke warna kedua (bawah)
// Warna ini juga dipakai untuk tombol dan aksen (memakai warna pertama), supaya seluruh aplikasi satu warna.
// Batas format sama dengan backend/internal/auth/tema.go.

// Pilihan satu warna siap pakai. Warna kosong ('') berarti kembali ke warna bawaan.
export const PRESET_WARNA = [
  { nilai: '', nama: 'Bawaan (biru logo)', warna: '#08285f' },
  { nilai: '#113664', nama: 'Biru tua', warna: '#113664' },
  { nilai: '#3f2360', nama: 'Ungu tua', warna: '#3f2360' },
  { nilai: '#523318', nama: 'Cokelat', warna: '#523318' },
  { nilai: '#0f4c5c', nama: 'Teal', warna: '#0f4c5c' },
  { nilai: '#7a1f2b', nama: 'Marun', warna: '#7a1f2b' },
  { nilai: '#3d4a5c', nama: 'Abu-abu baja', warna: '#3d4a5c' },
  { nilai: '#1f2933', nama: 'Arang', warna: '#1f2933' },
]

// Gradasi dua warna siap pakai.
export const PRESET_GRADASI = [
  { nilai: '#0c3d9a,#7a5a12', nama: 'Navy emas (logo)' },
  { nilai: '#0c3d9a,#08285f', nama: 'Biru logo' },
  { nilai: '#0f4c5c,#113664', nama: 'Teal ke biru' },
  { nilai: '#3f2360,#113664', nama: 'Ungu ke biru' },
  { nilai: '#523318,#7a1f2b', nama: 'Cokelat ke marun' },
  { nilai: '#1f2933,#3d4a5c', nama: 'Arang ke abu-abu' },
]

const HEKS = /^#[0-9a-f]{6}$/

// Variabel yang diatur dari warna pilihan. Saat kosong, semuanya dihapus sehingga kembali ke :root.
const VARIABEL = ['--sidebar-bg', '--sidebar-text', '--green', '--green-dark', '--green-darker',
  '--green-light', '--green-soft', '--focus', '--on-green']

// Memecah nilai warna menjadi daftar heks. Kosong atau tidak valid → daftar kosong.
export function pecahWarna(warna) {
  if (!warna) return []
  const bagian = warna.split(',')
  if (bagian.length > 2 || !bagian.every((h) => HEKS.test(h))) return []
  return bagian
}

// Nilai CSS untuk latar sidebar: satu warna, atau gradasi dari warna pertama ke kedua.
export function latarWarna(warna) {
  const [a, b] = pecahWarna(warna)
  if (!a) return ''
  return b ? `linear-gradient(160deg, ${a}, ${b})` : a
}

function rgb(hex) {
  return [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16))
}

function kehex(c) {
  return '#' + c.map((v) => Math.round(v).toString(16).padStart(2, '0')).join('')
}

// Mencampur warna dengan warna lain. t = 0 berarti hex, t = 1 berarti target.
function campur(hex, target, t) {
  const a = rgb(hex)
  const b = rgb(target)
  return kehex(a.map((v, i) => v + (b[i] - v) * t))
}

// Rata-rata warna (satu warna, atau dua warna gradasi). Kosong bila tidak ada warna.
function warnaRata(warna) {
  const daftar = pecahWarna(warna).map(rgb)
  if (daftar.length === 0) return ''
  return kehex([0, 1, 2].map((i) => daftar.reduce((s, c) => s + c[i], 0) / daftar.length))
}

// Teks gelap bila warnanya terang, putih bila gelap (agar tetap terbaca).
export function teksKontras(hex) {
  const [r, g, b] = rgb(hex)
  return 0.299 * r + 0.587 * g + 0.114 * b > 160 ? '#1f2933' : '#ffffff'
}

// Warna teks di atas sidebar (untuk gradasi, dihitung dari rata-rata kedua warna).
export function teksUntuk(warna) {
  const rata = warnaRata(warna)
  return rata ? teksKontras(rata) : '#ffffff'
}

// Memasang warna pilihan pada <html>: sidebar, tombol, dan aksen memakai satu warna (warna pertama).
export function terapkanWarna(warna) {
  const root = document.documentElement.style
  const [a] = pecahWarna(warna)
  if (!a) {
    VARIABEL.forEach((v) => root.removeProperty(v))
    return
  }
  root.setProperty('--sidebar-bg', latarWarna(warna))
  root.setProperty('--sidebar-text', teksUntuk(warna))
  root.setProperty('--green', a)
  root.setProperty('--green-dark', campur(a, '#000000', 0.15))
  root.setProperty('--green-darker', campur(a, '#000000', 0.35))
  root.setProperty('--green-light', campur(a, '#ffffff', 0.88))
  root.setProperty('--green-soft', campur(a, '#ffffff', 0.95))
  root.setProperty('--focus', a)
  root.setProperty('--on-green', teksUntuk(warna))
}
