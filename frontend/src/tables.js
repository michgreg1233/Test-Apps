// Definisi kolom untuk halaman "Daftar ..." (lihat `table` di menu.js).
// Data diambil dari GET /api/master/{entity}.
const status = { key: 'status', label: 'Status', type: 'status' }

// Pilihan divisi karyawan dan jabatan per divisi. Sama dengan DivisiList di backend dan data karyawan awal
// (karyawan_data.go, 2026-12-22). Nilai lama (BISNIS, KEUANGAN, MCS, dst.) sudah tidak dipakai.
export const DIVISI_LIST = ['Bisnis', 'Collection & Banpot', 'Jaringan Pemasaran Area Bandung', 'Kepatuhan & Kelembagaan', 'Keuangan', 'Operasional', 'SDM', 'ASDIR']
export const JABATAN_PER_DIVISI = {
  ASDIR: ['Asisten Direktur'],
  Bisnis: ['Asman Admin Bisnis', 'Asman Pemasaran', 'Kadiv Bisnis', 'Staff Admin Bisnis', 'Staff Pemasaran'],
  'Collection & Banpot': ['Kadiv Collection & Banpot', 'Staff Admin Umum Direktur Banpot dan Collection', 'Staff Collection', 'Staff Flagging & Mutasi', 'Staff IT'],
  'Jaringan Pemasaran Area Bandung': ['Account Officer'],
  'Kepatuhan & Kelembagaan': ['Manager Audit & Remedial', 'Staff Admin Umum', 'Staff Audit & Remedial', 'Staff Kelembagaan'],
  Keuangan: ['Asman Keuangan', 'Manager Keuangan', 'Staff keuangan'],
  Operasional: ['Asman Administrasi Kredit', 'Asman Verifikasi', 'Kadiv Operasional', 'Staff Dafnom', 'Staff Pemberkasan', 'Staff Verifikasi'],
  SDM: ['Asman Sarana', 'Asman SDM', 'Driver', 'Manager SDM', 'Office Boy', 'Staff Sarana Kantor', 'Staff SDM & GA'],
}

export const TABLES = {
  users: [
    { key: 'kode', label: 'Kode' },
    { key: 'username', label: 'Username' },
    { key: 'nama', label: 'Nama' },
    { key: 'role_nama', label: 'Role' },
    { key: 'subrole_nama', label: 'Sub-role' },
    status,
  ],
  roles: [
    { key: 'kode', label: 'Kode' },
    { key: 'nama', label: 'Nama Role' },
    { key: 'prefix', label: 'Awalan Kode User' },
    { key: 'deskripsi', label: 'Deskripsi', wrap: true },
    { key: 'tebakan', label: 'Keterangan', type: 'usulan' },
  ],
  'sub-roles': [
    { key: 'kode', label: 'Kode' },
    { key: 'nama', label: 'Nama Sub-Role' },
    { key: 'deskripsi', label: 'Deskripsi', wrap: true },
  ],
  bank: [
    { key: 'kode', label: 'Kode' },
    { key: 'nama_bank', label: 'Nama Bank' },
    { key: 'produk', label: 'Produk (usia masuk–lunas, maks tenor)', type: 'produk', wrap: true },
    { key: 'maks_plafon', label: 'Maks Plafon', type: 'rupiah' },
    { key: 'limit_bank', label: 'Limit', type: 'rupiah' },
    { key: 'bop', label: 'BOP', type: 'pct' },
    { key: 'kantor_bayar', label: 'Kantor Bayar', type: 'list' },
  ],
  'area-pelayanan': [
    { key: 'kode', label: 'Kode' },
    { key: 'nama', label: 'Nama Area' },
    { key: 'provinsi', label: 'Provinsi' },
    { key: 'status', label: 'Status', type: 'status' },
  ],
  'unit-pelayanan': [
    { key: 'kode', label: 'Kode' },
    { key: 'nama', label: 'Nama Cabang' },
    { key: 'area_nama', label: 'Area Pelayanan' },
    { key: 'status', label: 'Status', type: 'status' },
  ],
  mitra: [
    { key: 'kode', label: 'Kode' },
    { key: 'nama', label: 'Nama Mitra' },
    { key: 'jenis', label: 'Jenis' },
    { key: 'kontak', label: 'Kontak' },
    { key: 'telepon', label: 'Telepon' },
    status,
  ],
  // Daftar Pengajuan: data dari Form Pengajuan Pinjaman (kolom lain bisa dilihat di Lengkapi).
  pengajuan: [
    { key: 'kode', label: 'Kode' },
    { key: 'nopen', label: 'Nopen' },
    { key: 'nama_ktp', label: 'Nama Debitur' }, // sama dengan Nama Sesuai KTP di form pengajuan
    { key: 'nik_ktp', label: 'NIK KTP' },
    { key: 'jenis_akad', label: 'Jenis Akad' },
    { key: 'jenis_margin', label: 'Jenis Margin' },
    { key: 'bank', label: 'Bank' },
    { key: 'kantor_bayar', label: 'Kantor Bayar' },
    { key: 'produk_dipakai', label: 'Produk' },
    { key: 'tenor', label: 'Tenor (bulan)' },
    { key: 'plafon', label: 'Plafon', type: 'rupiah' },
    { key: 'angsuran', label: 'Angsuran', type: 'rupiah' },
    { key: 'terima_bersih', label: 'Total Pencairan', type: 'rupiah' },
    { key: 'unit_pelayanan_nama', label: 'Cabang' },
    { key: 'ao', label: 'Nama AO' },
    { key: 'status', label: 'Status' },
    { key: 'dibuat_oleh', label: 'Dibuat Oleh' },
  ],
  karyawan: [
    { key: 'kode', label: 'Kode' },
    { key: 'nama', label: 'Nama' },
    { key: 'nip', label: 'NIP' },
    { key: 'jabatan', label: 'Jabatan' },
    { key: 'divisi', label: 'Divisi' },
    { key: 'penempatan', label: 'Penempatan' },
    { key: 'status_kerja', label: 'Status Kerja' },
    { key: 'unit_nama', label: 'Cabang' },
    { key: 'akun', label: 'Akun Login' },
    { key: 'tanggal_masuk', label: 'Tanggal Masuk', type: 'date' },
    { key: 'telepon', label: 'Telepon' },
    { key: 'status', label: 'Status', type: 'status' },
  ],
  'account-officer': [
    { key: 'kode', label: 'Kode AO' },
    { key: 'nama', label: 'Nama' },
    { key: 'cabang_nama', label: 'Cabang', type: 'list' }, // daftar dipisah koma, tidak menempel
    { key: 'telepon', label: 'Telepon' },
    { key: 'jumlah_nasabah', label: 'Jumlah Nasabah', type: 'number' },
    status,
  ],
}

// Produk bank dan batas usia awal (usia masuk minimal, usia lunas maksimal).
// Saat produk dicentang, batas ini diisi otomatis lalu bisa diubah admin per bank.
// BOP bank dan Total BOP simulasi tidak boleh lebih dari 7% (dicek juga di server).
export const MAKS_TOTAL_BOP = 7

export const PRODUK_USIA = { Reguler: [40, 75], Platinum: [70, 85], Plus: [80, 85], Yatim: [10, 17] }

// Isian form "Tambah" untuk tiap tabel. Hanya tampil bila user boleh mengelola
// (role Administrator). `ref` = pilihan diambil dari tabel lain (dropdown).
// Kode tidak diisi: dibuat otomatis oleh server (auto increment), mis. KOP-005.
// Kode user mengikuti role: ADM-001, KEU-001, AO-001, dst.
const statusField = { key: 'status', label: 'Status', type: 'select', options: ['Aktif', 'Nonaktif'], required: true, initial: 'Aktif' }

export const FORMS = {
  users: {
    title: 'User',
    idKey: 'username',
    canEdit: true,
    fields: [
      { key: 'username', label: 'Username', required: true, lockOnEdit: true, autoComplete: 'off', hint: '3–32 karakter: huruf kecil, angka, titik, _ atau -' },
      { key: 'nama', label: 'Nama', required: true },
      { key: 'role', label: 'Role', type: 'select', ref: 'roles', required: true },
      { key: 'subrole', label: 'Sub-role (opsional)', type: 'select', ref: 'sub-roles' },
      { key: 'password', label: 'Kata sandi', type: 'password', required: true, optionalOnEdit: true, autoComplete: 'new-password', hint: 'Minimal 8 karakter' },
    ],
  },
  bank: {
    title: 'Bank',
    idKey: 'kode',
    labelKey: 'nama_bank',
    wide: true,
    canEdit: true,
    detail: true, // tombol Detail untuk melihat semua kolom
    fields: [
      { section: 'Bank', key: 'nama_bank', label: 'Nama Bank', required: true },
      { key: 'usia_lunas_bank', label: 'Usia Lunas Bank', type: 'int', unit: 'tahun' },
      { key: 'kantor_bayar', label: 'Kantor Bayar', type: 'multi', options: ['POS', 'MANTAP', 'BTN', 'BRI'] },
      { key: 'pemasaran', label: 'Pemasaran' },

      { section: 'Produk', key: 'produk', label: 'Produk yang tersedia', type: 'produk', required: true },

      { section: 'Plafon & Limit', key: 'maks_plafon', label: 'Maksimum Plafon', type: 'rupiah' },
      { key: 'limit_bank', label: 'Limit', type: 'rupiah' },

      { section: 'Biaya (persentase)', key: 'admin', label: 'Admin', type: 'pct' },
      { key: 'provisi', label: 'Provisi', type: 'pct' },
      { key: 'provisi_asabri', label: 'Provisi ASABRI', type: 'pct' },

      { section: 'Biaya (nominal)', key: 'simpanan_koperasi', label: 'Simpanan Koperasi', type: 'rupiah' },
      { key: 'keanggotaan_koperasi', label: 'Keanggotaan Koperasi', type: 'rupiah' },
      { key: 'pembukaan_rekening', label: 'Pembukaan Rekening', type: 'rupiah' },
      { key: 'tatalaksana', label: 'Tatalaksana', type: 'rupiah' },
      { key: 'flagging', label: 'Flagging', type: 'rupiah' },
      { key: 'admin_flagging', label: 'Admin Flagging', type: 'rupiah' },
      { key: 'mutasi', label: 'Mutasi', type: 'rupiah' },

      { section: 'BOP', key: 'bop', label: 'BOP', type: 'pct', max: MAKS_TOTAL_BOP, hint: `Maksimal ${MAKS_TOTAL_BOP}%. Deviasi dan Extra BOP diisi per pengajuan di Simulasi Pinjaman.` },

      { section: 'Fee & Display', key: 'fee_pencairan', label: 'Fee Pencairan', type: 'pct' },
      { key: 'fee_korwil', label: 'Fee Korwil', type: 'rupiah' },
      { key: 'fee', label: 'Fee', type: 'pct' },
      { key: 'display', label: 'Display', type: 'rupiah' },
    ],
  },
  'area-pelayanan': {
    title: 'Area Pelayanan',
    idKey: 'kode',
    canEdit: true,
    fields: [
      { key: 'nama', label: 'Nama Area', required: true },
      { key: 'provinsi', label: 'Provinsi' },
      { key: 'status', label: 'Status', type: 'select', options: ['ACTIVE', 'INACTIVE'], required: true, initial: 'ACTIVE' },
    ],
  },
  'unit-pelayanan': {
    title: 'Cabang',
    idKey: 'kode',
    canEdit: true,
    fields: [
      { key: 'nama', label: 'Nama Cabang', required: true },
      { key: 'area', label: 'Area Pelayanan', type: 'select', ref: 'area-pelayanan', hint: 'Menentukan area cabang. Boleh dikosongkan bila belum dipetakan.' },
      { key: 'status', label: 'Status', type: 'select', options: ['ACTIVE', 'INACTIVE'], required: true, initial: 'ACTIVE' },
    ],
  },
  mitra: {
    title: 'Mitra',
    idKey: 'kode',
    fields: [
      { key: 'nama', label: 'Nama Mitra', required: true },
      { key: 'jenis', label: 'Jenis', hint: 'mis. Perbankan, Asuransi, Pemasok' },
      { key: 'kontak', label: 'Kontak' },
      { key: 'telepon', label: 'Telepon' },
      statusField,
    ],
  },
  karyawan: {
    title: 'Karyawan',
    idKey: 'kode',
    canEdit: true,
    fields: [
      { key: 'nama', label: 'Nama', required: true },
      { key: 'nip', label: 'NIP' },
      {
        key: 'divisi', label: 'Divisi', type: 'select', options: DIVISI_LIST, hint: 'Boleh dikosongkan. Mengganti divisi mengosongkan jabatan.',
        fill: () => ({ jabatan: '' }),
      },
      {
        key: 'jabatan', label: 'Jabatan', type: 'select', optionsFor: (v) => JABATAN_PER_DIVISI[v.divisi] || [],
        hint: 'Pilihan mengikuti divisi yang dipilih.',
      },
      {
        key: 'penempatan', label: 'Penempatan', type: 'select', options: ['Pusat', 'Cabang'], required: true, initial: 'Pusat',
        hint: 'Karyawan Pusat bisa dibuatkan akun login dan absen. Karyawan Cabang hanya untuk pengajuan ke kantor pusat.',
        fill: (v) => (v === 'Pusat' ? { unit: '' } : {}), // Pusat tidak memakai unit: kosongkan pilihan unit
      },
      {
        key: 'status_kerja', label: 'Status Kerja', type: 'select', options: ['PKWT', 'Tetap'], required: true, initial: 'PKWT',
      },
      {
        key: 'unit', label: 'Cabang', type: 'select', ref: 'unit-pelayanan', hint: 'Wajib diisi untuk karyawan Cabang. Untuk Pusat dikunci.',
        lockIf: (values) => values.penempatan !== 'Cabang',
      },
      { key: 'tanggal_masuk', label: 'Tanggal Masuk', type: 'date' },
      { key: 'telepon', label: 'Telepon' },
      { key: 'no_rekening', label: 'No. Rekening', hint: 'Nomor rekening untuk transfer gaji.' },
      { ...statusField, options: ['Aktif', 'Nonaktif', 'Cuti'] },
    ],
  },
  'account-officer': {
    title: 'Account Officer',
    canEdit: true,
    idKey: 'kode',
    fields: [
      { key: 'nama', label: 'Nama', required: true },
      // Area hanya untuk menyaring pilihan Cabang (tidak disimpan di AO). Mengganti area mengosongkan cabang yang dipilih.
      {
        key: 'area', label: 'Area Pelayanan', type: 'select', ref: 'area-pelayanan', required: true,
        hint: 'Pilih area dulu, lalu cabangnya.', fill: () => ({ cabang: [] }),
      },
      {
        key: 'cabang', label: 'Cabang', type: 'multi', ref: 'unit-pelayanan', required: true,
        // Hanya cabang aktif dari area yang dipilih. Cabang nonaktif yang sudah terhubung tetap tersimpan di server.
        refFilter: (r, values) => r.status === 'ACTIVE' && (!values.area || r.area === values.area),
        // Daftar Cabang disembunyikan sampai Area dipilih.
        hideIf: (values) => !values.area,
        hint: 'Satu AO boleh melayani lebih dari satu cabang. Hanya cabang aktif dari area yang dipilih.',
      },
      { key: 'telepon', label: 'Telepon' },
      { ...statusField, options: ['Aktif', 'Nonaktif', 'Cuti'] },
    ],
  },
}
