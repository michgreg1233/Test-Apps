// Konfigurasi menu sidebar.
// `tebakan: true` artinya submenu ini belum dikonfirmasi oleh tim pusat
// dan hanya usulan awal. Ubah/hapus sesuai kebutuhan.
// `icon` adalah nama ikon di components/Icon.jsx.
// `table` menunjuk ke definisi kolom di tables.js; halaman tersebut menampilkan tabel.
// Siapa boleh membuka submenu mana diatur per role di backend/internal/auth/roles.go
// dengan kunci "menu/submenu" (mis. "keuangan/jurnal-umum" atau "keuangan/*").
export const MENU = [
  {
    key: 'profile',
    label: 'Profile',
    icon: 'profile',
    submenus: [
      { key: 'profil-saya', label: 'Profil Saya', page: 'profil-saya' },
      { key: 'daftar-user', label: 'Daftar User', table: 'users' },
      { key: 'daftar-role', label: 'Daftar Role', table: 'roles' },
      { key: 'daftar-sub-role', label: 'Daftar Sub-Role', table: 'sub-roles' },
      { key: 'daftar-bank', label: 'Daftar Bank', table: 'bank' },
      { key: 'daftar-area-pelayanan', label: 'Daftar Area Pelayanan', table: 'area-pelayanan' },
      { key: 'daftar-unit-pelayanan', label: 'Daftar Unit Pelayanan', table: 'unit-pelayanan' },
      { key: 'daftar-mitra', label: 'Daftar Mitra', table: 'mitra' },
      { key: 'daftar-account-officer', label: 'Daftar Account Officer', table: 'account-officer' },
    ],
  },
  {
    key: 'dashboard',
    label: 'Dashboard',
    icon: 'dashboard',
    submenus: [
      { key: 'ringkasan', label: 'Ringkasan', tebakan: true },
      { key: 'kinerja-cabang', label: 'Kinerja Cabang', tebakan: true },
      { key: 'dashboard-keuangan', label: 'Dashboard Keuangan' },
      { key: 'dashboard-sdm', label: 'Dashboard SDM', page: 'dashboard-sdm' },
      { key: 'dashboard-pembiayaan', label: 'Dashboard Pembiayaan', tebakan: true },
      { key: 'dashboard-operasional', label: 'Dashboard Operasional', page: 'dashboard-operasional' },
    ],
  },
  {
    key: 'sdm',
    label: 'SDM',
    icon: 'sdm',
    submenus: [
      { key: 'data-karyawan', label: 'Data Karyawan', table: 'karyawan' },
      { key: 'absensi', label: 'Absensi', page: 'absensi' },
      { key: 'sarana-prasarana', label: 'Sarana Prasarana', page: 'sarana' },
      { key: 'pengajuan-cuti-izin-sakit', label: 'Pengajuan Cuti-Izin-Sakit', page: 'sdm-izin' },
      { key: 'perjalanan-dinas', label: 'Pengajuan Perjalanan Dinas', page: 'sdm-perjadin' },
      { key: 'pengajuan-lembur', label: 'Pengajuan Lembur', page: 'sdm-lembur' },
      { key: 'gaji', label: 'Gaji Karyawan', page: 'sdm-gaji' },
      { key: 'periode-gaji', label: 'Periode Gaji', page: 'sdm-periode-gaji' },
      { key: 'slip-saya', label: 'Slip Gaji Saya', page: 'slip-saya' },
    ],
  },
  {
    key: 'keuangan',
    label: 'Keuangan',
    icon: 'keuangan',
    submenus: [
      { key: 'jurnal-umum', label: 'Jurnal Umum', tebakan: true },
      { key: 'kas-bank', label: 'Kas & Bank', tebakan: true },
      { key: 'anggaran', label: 'Anggaran', tebakan: true },
      { key: 'laporan-keuangan', label: 'Laporan Keuangan', tebakan: true },
    ],
  },
  {
    key: 'pembiayaan',
    label: 'Bank',
    icon: 'pembiayaan',
    submenus: [
      { key: 'pengajuan', label: 'Pengajuan Pembiayaan', tebakan: true },
      { key: 'daftar-slik', label: 'Daftar SLIK', page: 'daftar-slik' },
      { key: 'slik-ditolak', label: 'Daftar SLIK Ditolak', page: 'slik-ditolak' },
      { key: 'daftar-approval', label: 'Daftar Approval', page: 'daftar-approval' },
      { key: 'approval-ditolak', label: 'Approval Ditolak', page: 'approval-ditolak' },
      { key: 'daftar', label: 'Daftar Pembiayaan', tebakan: true },
      { key: 'angsuran', label: 'Angsuran', tebakan: true },
      { key: 'kolektibilitas', label: 'Kolektibilitas', tebakan: true },
    ],
  },
  {
    key: 'pelayanan',
    label: 'Pelayanan',
    icon: 'pelayanan',
    submenus: [
      { key: 'simulasi-pinjaman', label: 'Simulasi Pinjaman', page: 'simulasi' },
      { key: 'form-pengajuan', label: 'Form Pengajuan Pinjaman', page: 'form-pengajuan' },
      { key: 'daftar-pengajuan', label: 'Daftar Pengajuan', table: 'pengajuan' },
      { key: 'pelengkapan-data-berkas', label: 'Pelengkapan Data / Berkas', page: 'pelengkapan' },
      { key: 'pending-verifikasi', label: 'Pending Verifikasi', page: 'pending-verifikasi' },
    ],
  },
  {
    key: 'operasional',
    label: 'Operasional',
    icon: 'operasional',
    submenus: [
      { key: 'daftar-verifikasi', label: 'Daftar Verifikasi', page: 'daftar-verifikasi' },
      { key: 'daftar-komite', label: 'Daftar Komite', page: 'daftar-komite' },
      { key: 'checker-akad', label: 'Checker Akad', page: 'checker-akad' },
    ],
  },
]

export const pathOf = (menu, sub) => `/${menu.key}/${sub.key}`
// Kunci akses yang dipakai backend: "menu/submenu".
export const accessKey = (menu, sub) => `${menu.key}/${sub.key}`
