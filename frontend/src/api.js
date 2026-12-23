// Aksi POST dengan catatan wajib di body (JSON { catatan }).
function kirimCatatan(path, catatan) {
  return request(path, { method: 'POST', body: JSON.stringify({ catatan }) })
}

// Alamat backend. Kosong = same-origin (pengembangan lokal dan build di PC). Untuk GitHub Pages diisi URL tunnel.
const BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '')

async function request(path, options = {}) {
  const res = await fetch(BASE + path, {
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  if (res.status === 204) return null
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    const err = new Error(data.error || `Terjadi kesalahan (${res.status})`)
    err.status = res.status
    throw err
  }
  return data
}

const enc = encodeURIComponent

export const api = {
  login: (username, password) =>
    request('/api/login', { method: 'POST', body: JSON.stringify({ username, password }) }),
  logout: () => request('/api/logout', { method: 'POST' }),
  me: () => request('/api/me'),
  master: (entity) => request(`/api/master/${enc(entity)}`),

  // Tambah / ubah / hapus. Entity "users" memakai /api/users, lainnya /api/master/{entity}.
  create: (entity, data) =>
    request(entity === 'users' ? '/api/users' : `/api/master/${enc(entity)}`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  // Daftar Role: tambah role buatan (hak akses disalin dari role lain) dan hapus role buatan.
  buatRole: (data) => request('/api/roles', { method: 'POST', body: JSON.stringify(data) }),
  hapusRole: (kode) => request(`/api/roles/${enc(kode)}`, { method: 'DELETE' }),
  setRoleAkses: (kode, akses) =>
    request(`/api/roles/${enc(kode)}/akses`, { method: 'PUT', body: JSON.stringify({ akses }) }),
  ubahDetailRole: (kode, data) => request(`/api/roles/${enc(kode)}/detail`, { method: 'PUT', body: JSON.stringify(data) }),
  getUserAkses: (username) => request(`/api/users/${enc(username)}/akses`),
  setUserAkses: (username, akses) =>
    request(`/api/users/${enc(username)}/akses`, { method: 'PUT', body: JSON.stringify({ akses }) }),
  resetUserAkses: (username) => request(`/api/users/${enc(username)}/akses`, { method: 'DELETE' }),
  getUserIzin: (username) => request(`/api/users/${enc(username)}/izin`),
  setUserIzin: (username, izin) =>
    request(`/api/users/${enc(username)}/izin`, { method: 'PUT', body: JSON.stringify({ izin }) }),
  resetUserIzin: (username) => request(`/api/users/${enc(username)}/izin`, { method: 'DELETE' }),
  updateUser: (username, data) =>
    request(`/api/users/${enc(username)}`, { method: 'PUT', body: JSON.stringify(data) }),
  update: (entity, id, data) =>
    request(`/api/master/${enc(entity)}/${enc(id)}`, { method: 'PUT', body: JSON.stringify(data) }),
  simulasiBank: () => request('/api/simulasi/bank'),
  // Form Pengajuan Pinjaman: opsi unit/AO aktif, dan berkas PDF/MP4 per pengajuan.
  pengajuanOpsi: () => request('/api/pengajuan/opsi'),
  // Daftar SLIK Ditolak (tahap slik) dan Approval Ditolak (tahap approval), dicek per submenu di backend.
  pengajuanDitolak: (tahap) => request(`/api/pengajuan/ditolak?tahap=${enc(tahap)}`),
  berkasPengajuan: (kode) => request(`/api/master/pengajuan/${enc(kode)}/berkas`),
  unggahBerkas: (kode, jenis, file) => {
    const fd = new FormData()
    fd.append('file', file)
    // headers kosong: biar browser mengisi Content-Type multipart beserta batasnya.
    return request(`/api/master/pengajuan/${enc(kode)}/berkas/${enc(jenis)}`, { method: 'PUT', body: fd, headers: {} })
  },
  // Tambah Berkas Baru: selalu membuat entri baru (tidak menimpa berkas yang ada). Nama = nama file asli.
  unggahBerkasTambahan: (kode, file) => {
    const fd = new FormData()
    fd.append('file', file)
    return request(`/api/master/pengajuan/${enc(kode)}/berkas-tambahan`, { method: 'POST', body: fd, headers: {} })
  },
  berkasUrl: (kode, jenis) => `${BASE}/api/master/pengajuan/${enc(kode)}/berkas/${enc(jenis)}`,
  // Daftar SLIK: pengajuan yang belum punya hasil SLIK, dan simpan hasil Pass atau Reject.
  // Unduh berkas sebagai blob lewat fetch (sesi ikut terkirim), lalu ditampilkan lewat object URL.
  // Tidak bergantung pada header framing di browser, dan galat server tetap terbaca.
  unduhBerkas: async (kode, jenis) => {
    const res = await fetch(`${BASE}/api/master/pengajuan/${enc(kode)}/berkas/${enc(jenis)}`, { credentials: 'include' })
    if (!res.ok) {
      const data = await res.json().catch(() => ({}))
      const err = new Error(data.error || `Terjadi kesalahan (${res.status})`)
      err.status = res.status
      throw err
    }
    return res.blob()
  },
  // Hapus berkas pengajuan (mis. salah unggah). Berkas yang belum ada → galat 404.
  hapusBerkas: (kode, jenis) => request(`/api/master/pengajuan/${enc(kode)}/berkas/${enc(jenis)}`, { method: 'DELETE' }),
  // Ganti nama tampilan berkas (nama file di disk tidak berubah). Ekstensi harus sama.
  gantiNamaBerkas: (kode, jenis, nama) =>
    request(`/api/master/pengajuan/${enc(kode)}/berkas/${enc(jenis)}/nama`, { method: 'PUT', body: JSON.stringify({ nama }) }),
  daftarSlik: () => request('/api/slik/pengajuan'),
  simpanSlik: (kode, data) => request(`/api/slik/pengajuan/${enc(kode)}`, { method: 'PUT', body: JSON.stringify(data) }),
  // Daftar Verifikasi: antrian dan tabel Verifikator 1-3; Periksa memindahkan pengajuan ke Verifikator N.
  verifikasi: () => request('/api/verifikasi'),
  // Bank > Daftar Approval: pengajuan ber-SLIK yang sudah disetujui Komite (hanya baca).
  approval: () => request('/api/approval'),
  // Keputusan bank di Daftar Approval: Setujui pindah ke Checker Akad, Tolak pindah ke Approval Ditolak (catatan wajib).
  setujuiApproval: (kode, catatan) => kirimCatatan(`/api/approval/${enc(kode)}/setujui`, catatan),
  tolakApproval: (kode, catatan) => kirimCatatan(`/api/approval/${enc(kode)}/tolak`, catatan),
  // Operasional > Checker Akad: pengajuan yang sudah disetujui bank (hanya baca).
  checkerAkad: () => request('/api/checker-akad'),
  periksaVerifikasi: (kode) => request(`/api/verifikasi/${enc(kode)}/periksa`, { method: 'POST' }),
  // Setujui, Tolak, Revisi, dan Approve wajib membawa catatan dari user yang melakukan aksi (Mich, 2026-12-21).
  setujuiVerifikasi: (kode, catatan) => kirimCatatan(`/api/verifikasi/${enc(kode)}/setujui`, catatan),
  tolakVerifikasi: (kode, catatan) => kirimCatatan(`/api/verifikasi/${enc(kode)}/tolak`, catatan),
  // Daftar Komite: Revisi mengembalikan pengajuan ke verifikator; Tolak memindahkan pengajuan ke Pending Verifikasi.
  revisiKomite: (kode, catatan) => kirimCatatan(`/api/komite/${enc(kode)}/revisi`, catatan),
  setujuiKomite: (kode, catatan) => kirimCatatan(`/api/komite/${enc(kode)}/setujui`, catatan),
  tolakKomite: (kode, catatan) => kirimCatatan(`/api/komite/${enc(kode)}/tolak`, catatan),
  pelengkapan: () => request('/api/pelengkapan'),
  dashboardOperasional: () => request('/api/dashboard/operasional'),
  approvePelengkapan: (kode, catatan) => kirimCatatan(`/api/pelengkapan/${enc(kode)}/approve`, catatan),
  // Pending Verifikasi: Kembalikan membawa pengajuan ke tabel verifikator yang mengambilnya (catatan wajib).
  kembalikanPending: (kode, catatan) => kirimCatatan(`/api/pending/${enc(kode)}/kembalikan`, catatan),
  // Riwayat tahap satu pengajuan (tombol Riwayat).
  riwayat: (kode) => request(`/api/riwayat/${enc(kode)}`),
  // Profil saya (nama, kata sandi, foto).
  updateProfil: (data) => request('/api/profile', { method: 'PUT', body: JSON.stringify(data) }),
  setWarnaSidebar: (warna) =>
    request('/api/profile/warna-sidebar', { method: 'PUT', body: JSON.stringify({ warna }) }),
  getFoto: () => request('/api/profile/foto'),
  setFoto: (foto) => request('/api/profile/foto', { method: 'PUT', body: JSON.stringify({ foto }) }),
  hapusFoto: () => request('/api/profile/foto', { method: 'DELETE' }),
  simulasiHitung: (data) => request('/api/simulasi/hitung', { method: 'POST', body: JSON.stringify(data) }),
  // Akun login karyawan (Admin SDM / Manajer SDM).
  buatAkun: (kode, data) =>
    request(`/api/master/karyawan/${enc(kode)}/akun`, { method: 'POST', body: JSON.stringify(data) }),
  // SDM › Absensi.
  absensiHari: () => request('/api/absensi/hari-ini'),
  absenKirim: (jenis, data) => request(`/api/absensi/${jenis}`, { method: 'POST', body: JSON.stringify(data) }),
  absensiRekap: (dari, sampai) => request(`/api/absensi/rekap?dari=${enc(dari)}&sampai=${enc(sampai)}`),
  lemburDisetujui: (dari, sampai) => request(`/api/lembur/disetujui?dari=${enc(dari)}&sampai=${enc(sampai)}`),
  absensiFoto: (karyawan, tanggal, jenis) =>
    request(`/api/absensi/foto?karyawan=${enc(karyawan)}&tanggal=${enc(tanggal)}&jenis=${enc(jenis)}`),
  absensiLokasi: () => request('/api/absensi/lokasi'),
  tambahLokasi: (nama, lokasi) =>
    request('/api/absensi/lokasi', { method: 'POST', body: JSON.stringify({ nama, lokasi }) }),
  hapusLokasi: (kode) => request(`/api/absensi/lokasi/${enc(kode)}`, { method: 'DELETE' }),
  // Kode IMS (Cek In) dan IPC (Cek Out) dari Admin SDM, disimpan per karyawan, tanggal, dan slot.
  absensiKode: (dari, sampai) => request(`/api/absensi/kode?dari=${enc(dari)}&sampai=${enc(sampai)}`),
  simpanKode: (data) => request('/api/absensi/kode', { method: 'POST', body: JSON.stringify(data) }),
  hapusKode: (karyawan, tanggal, slot) =>
    request(`/api/absensi/kode?karyawan=${enc(karyawan)}&tanggal=${enc(tanggal)}&slot=${enc(slot)}`, { method: 'DELETE' }),
  // SDM › Sarana Prasarana: jenis barang, unit fisik, dan QR tiap unit.
  saranaBarang: () => request('/api/sarana/barang'),
  saranaSimpanBarang: (kode, data) =>
    kode
      ? request(`/api/sarana/barang/${enc(kode)}`, { method: 'PUT', body: JSON.stringify(data) })
      : request('/api/sarana/barang', { method: 'POST', body: JSON.stringify(data) }),
  saranaHapusBarang: (kode) => request(`/api/sarana/barang/${enc(kode)}`, { method: 'DELETE' }),
  saranaUnit: (kode) => request(`/api/sarana/barang/${enc(kode)}/unit`),
  saranaTambahUnit: (kode, lokasi) =>
    request(`/api/sarana/barang/${enc(kode)}/unit`, { method: 'POST', body: JSON.stringify({ lokasi }) }),
  saranaDetailUnit: (kode) => request(`/api/sarana/unit/${enc(kode)}`),
  saranaUbahUnit: (kode, lokasi) =>
    request(`/api/sarana/unit/${enc(kode)}`, { method: 'PUT', body: JSON.stringify({ lokasi }) }),
  saranaHapusUnit: (kode) => request(`/api/sarana/unit/${enc(kode)}`, { method: 'DELETE' }),
  saranaQrUrl: (kode) => `${BASE}/api/sarana/unit/${enc(kode)}/qr`,
  saranaFoto: (kode) => request(`/api/sarana/unit/${enc(kode)}/foto`),
  saranaSimpanFoto: (kode, foto) =>
    request(`/api/sarana/unit/${enc(kode)}/foto`, { method: 'PUT', body: JSON.stringify({ foto }) }),
  saranaHapusFoto: (kode) => request(`/api/sarana/unit/${enc(kode)}/foto`, { method: 'DELETE' }),
  // SDM: gaji, pengajuan cuti-izin-sakit, dan perjalanan dinas.
  sdmGaji: () => request('/api/sdm/gaji'),
  ubahGaji: (kode, data) => request(`/api/sdm/gaji/${enc(kode)}`, { method: 'PUT', body: JSON.stringify(data) }),
  keterlambatanGaji: (kode, periode) => request(`/api/sdm/gaji/${enc(kode)}/keterlambatan?periode=${enc(periode)}`),
  // SDM › Periode Gaji: gaji, bonus, lembur, potongan, dan gaji bersih per karyawan pada satu bulan.
  periodeGaji: (periode) => request(`/api/sdm/periode-gaji?periode=${enc(periode)}`),
  periodeMaster: () => request('/api/sdm/periode'),
  buatPeriode: (bulan, tahun) => request('/api/sdm/periode', { method: 'POST', body: JSON.stringify({ bulan, tahun }) }),
  submitPeriode: (periode) => request(`/api/sdm/periode/${enc(periode)}/submit`, { method: 'POST' }),
  slipGaji: (periode) => request(`/api/sdm/slip?periode=${enc(periode)}`),
  slipSaya: () => request('/api/slip/saya'),
  ubahPeriodeGaji: (kode, periode, data) =>
    request(`/api/sdm/periode-gaji/${enc(kode)}?periode=${enc(periode)}`, { method: 'PUT', body: JSON.stringify(data) }),
  sdmIzin: () => request('/api/sdm/izin'),
  buatIzin: (data) => request('/api/sdm/izin', { method: 'POST', body: JSON.stringify(data) }),
  putusIzin: (kode, data) => request(`/api/sdm/izin/${enc(kode)}/keputusan`, { method: 'PUT', body: JSON.stringify(data) }),
  sdmPerjadin: () => request('/api/sdm/perjadin'),
  buatPerjadin: (data) => request('/api/sdm/perjadin', { method: 'POST', body: JSON.stringify(data) }),
  putusPerjadin: (kode, data) => request(`/api/sdm/perjadin/${enc(kode)}/keputusan`, { method: 'PUT', body: JSON.stringify(data) }),
  unggahBukti: (kode, data) => request(`/api/sdm/perjadin/${enc(kode)}/bukti`, { method: 'POST', body: JSON.stringify(data) }),
  bukti: (kode, id) => request(`/api/sdm/perjadin/${enc(kode)}/bukti/${enc(id)}`),
  // SDM › Absensi: hari libur tambahan (tanggal merah dan libur lain) untuk batas jam lembur.
  absensiLibur: () => request('/api/absensi/libur'),
  simpanLibur: (data) => request('/api/absensi/libur', { method: 'POST', body: JSON.stringify(data) }),
  hapusLibur: (tanggal) => request(`/api/absensi/libur/${enc(tanggal)}`, { method: 'DELETE' }),
  // SDM › Pengajuan Lembur: karyawan mengajukan sendiri; Manajer SDM menyetujui dan mencatat untuk banyak karyawan.
  lemburHari: (tanggal) => request(`/api/lembur/hari?tanggal=${enc(tanggal)}`),
  lemburSaya: () => request('/api/lembur/saya'),
  ajukanLembur: (data) => request('/api/lembur/saya', { method: 'POST', body: JSON.stringify(data) }),
  lemburPersetujuan: () => request('/api/lembur/persetujuan'),
  putusLembur: (kode, status) =>
    request(`/api/lembur/${enc(kode)}/keputusan`, { method: 'PUT', body: JSON.stringify({ status }) }),
  lemburManajer: (items, konteks) =>
    request('/api/lembur/manajer', { method: 'POST', body: JSON.stringify({ items, konteks }) }),
  lemburBatch: () => request('/api/lembur/batch'),
  remove: (entity, id) =>
    request(entity === 'users' ? `/api/users/${enc(id)}` : `/api/master/${enc(entity)}/${enc(id)}`, {
      method: 'DELETE',
    }),
}
