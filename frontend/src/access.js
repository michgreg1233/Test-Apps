import { MENU, accessKey, pathOf } from './menu'

// Hak akses dikirim backend di /api/me (user.akses). Backend tetap memeriksa
// ulang setiap permintaan API; penyaringan di sini hanya untuk tampilan.
export function canView(user, menu, sub) {
  const key = accessKey(menu, sub)
  return (user?.akses || []).some(
    (a) => a === '*' || a === key || (a.endsWith('/*') && key.startsWith(a.slice(0, -1))),
  )
}

// Menu sidebar yang boleh dilihat user (menu tanpa submenu yang boleh dibuka disembunyikan).
export function visibleMenu(user) {
  // Submenu aksi (aksi: true) hanya dipakai di Akses menu, tidak tampil di sidebar.
  return MENU.map((m) => ({ ...m, submenus: m.submenus.filter((s) => !s.aksi && canView(user, m, s)) })).filter(
    (m) => m.submenus.length > 0,
  )
}

// Halaman awal setelah login: submenu Dashboard pertama yang boleh dibuka.
export function homePath(user) {
  const menus = visibleMenu(user)
  const m = menus.find((x) => x.key === 'dashboard') || menus[0]
  return m ? pathOf(m, m.submenus[0]) : '/tanpa-akses'
}

// Mengubah daftar akses (mis. ["keuangan/*"]) menjadi teks yang mudah dibaca.
export function describeAkses(akses) {
  // Role buatan tanpa akses dikirim sebagai null; anggap daftar kosong supaya pencarian tidak error.
  const daftar = Array.isArray(akses) ? akses : []
  if (daftar.includes('*')) return 'Semua menu'
  return daftar
    .map((a) => {
      const [mk, sk] = a.split('/')
      const m = MENU.find((x) => x.key === mk)
      if (!m) return a
      if (sk === '*') return `${m.label} (semua submenu)`
      const s = m.submenus.find((x) => x.key === sk)
      return `${m.label} › ${s ? s.label : sk}`
    })
    .join(', ')
}

// Apakah alamat (pathname) boleh dibuka user. Alamat di luar menu dianggap boleh.
export function canOpenPath(user, pathname) {
  for (const m of MENU) {
    for (const s of m.submenus) {
      if (pathOf(m, s) === pathname) return canView(user, m, s)
    }
  }
  return true
}
