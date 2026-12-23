// Isian Form Pengajuan Pinjaman (diisi tim cabang setelah hasil simulasi diajukan).
// `key` sama dengan nama kolom tabel pengajuan di backend (store.go, bagian "pengajuan").
// `pilihan`: pilihan tetap, atau sumbernya dari server ('simulasi.kelompok_pensiun', 'unit', 'ao', dll).

export const JENIS_AKAD = ['Konven', 'Syariah']
export const JENIS_MARGIN = ['Anuitas', 'Flat']
export const JENIS_KELAMIN = ['Laki-laki', 'Perempuan']
export const STATUS_PERKAWINAN = ['Belum Kawin', 'Kawin', 'Janda', 'Duda', 'Cerai Mati']
export const PENDIDIKAN = ['SD', 'SMP', 'SMA/SMK', 'D1/D2/D3', 'D4/S1', 'S2', 'S3']
export const AGAMA = ['Islam', 'Kristen Protestan', 'Katolik', 'Hindu', 'Buddha', 'Konghucu']
export const KANTOR_BAYAR = ['POS', 'MANTAP', 'BTN', 'BRI']
export const PROVINSI = [
  'Aceh', 'Sumatera Utara', 'Sumatera Barat', 'Riau', 'Jambi', 'Sumatera Selatan', 'Bengkulu', 'Lampung',
  'Kepulauan Bangka Belitung', 'Kepulauan Riau', 'DKI Jakarta', 'Jawa Barat', 'Jawa Tengah', 'DI Yogyakarta',
  'Jawa Timur', 'Banten', 'Bali', 'Nusa Tenggara Barat', 'Nusa Tenggara Timur', 'Kalimantan Barat',
  'Kalimantan Tengah', 'Kalimantan Selatan', 'Kalimantan Timur', 'Kalimantan Utara', 'Sulawesi Utara',
  'Sulawesi Tengah', 'Sulawesi Selatan', 'Sulawesi Tenggara', 'Gorontalo', 'Sulawesi Barat', 'Maluku',
  'Maluku Utara', 'Papua', 'Papua Barat', 'Papua Selatan', 'Papua Tengah', 'Papua Pegunungan', 'Papua Barat Daya',
]

// Bagian form yang bisa diubah. Data simulasi (nama, plafon, tenor, dll) dibaca di bagian "Hasil Simulasi".
export const SECTIONS = [
  {
    judul: 'Data Pinjaman',
    fields: [
      { key: 'tujuan_penggunaan', label: 'Tujuan Penggunaan' },
      { key: 'jenis_akad', label: 'Jenis Akad', type: 'select', pilihan: JENIS_AKAD },
      { key: 'kantor_bayar', label: 'Kantor Bayar', type: 'select', pilihan: KANTOR_BAYAR },
      { key: 'pembiayaan_sebelumnya', label: 'Pembiayaan Sebelumnya', readonly: 'sim_in_pembiayaan_sebelumnya' },
      { key: 'juru_bayar_awal', label: 'Juru Bayar Awal' },
      { key: 'juru_bayar_tujuan', label: 'Juru Bayar Tujuan' },
      { key: 'nomor_rekening_juru_bayar_tujuan', label: 'Nomor Rekening Juru Bayar Tujuan' },
      { key: 'status_pembiayaan', label: 'Status Pembiayaan', readonly: 'sim_in_status_pembiayaan' },
      { key: 'tanggal_pelunasan', label: 'Tanggal Pelunasan', type: 'date' },
      { key: 'jenis_margin', label: 'Jenis Margin', type: 'select', pilihan: JENIS_MARGIN },
      { key: 'koordinat', label: 'Koordinat', placeholder: '-6.9175, 107.6191', ambilGps: true },
    ],
  },
  {
    judul: 'Data Diri Pensiun',
    fields: [
      { key: 'nik_ktp', label: 'NIK KTP' },
      { key: 'nama_ktp', label: 'Nama Sesuai KTP' },
      { key: 'tempat_lahir_ktp', label: 'Tempat Lahir KTP' },
      { key: 'tanggal_lahir_ktp', label: 'Tanggal Lahir KTP', type: 'date' },
      { key: 'masa_berlaku_ktp', label: 'Masa Berlaku KTP' },
      { key: 'no_tlp', label: 'No. TLP' },
      { key: 'npwp', label: 'NPWP' },
      { key: 'pendidikan', label: 'Pendidikan', type: 'select', pilihan: PENDIDIKAN },
      { key: 'jenis_kelamin', label: 'Jenis Kelamin', type: 'select', pilihan: JENIS_KELAMIN },
      { key: 'agama', label: 'Agama', type: 'select', pilihan: AGAMA },
      { key: 'alamat_ktp', label: 'Alamat KTP', type: 'textarea', lebar: 'penuh' },
      { key: 'rt_ktp', label: 'RT KTP' },
      { key: 'rw_ktp', label: 'RW KTP' },
      { key: 'kelurahan_ktp', label: 'Kelurahan KTP' },
      { key: 'kecamatan_ktp', label: 'Kecamatan KTP' },
      { key: 'provinsi_ktp', label: 'Provinsi', type: 'select', pilihan: PROVINSI },
      { key: 'kabupaten_kota_ktp', label: 'Kabupaten/Kota' },
      { key: 'kode_pos_ktp', label: 'Kode Pos KTP' },
      { key: 'nama_ibu_kandung', label: 'Nama Ibu Kandung' },
    ],
  },
  {
    judul: 'Data Pasangan Pensiun',
    fields: [
      { key: 'status_perkawinan', label: 'Status Perkawinan', type: 'select', pilihan: STATUS_PERKAWINAN },
      { key: 'nik_pasangan', label: 'NIK KTP Pasangan' },
      { key: 'nama_pasangan', label: 'Nama Pasangan' },
      { key: 'tempat_lahir_pasangan', label: 'Tempat Lahir Pasangan' },
      { key: 'tanggal_lahir_pasangan', label: 'Tanggal Lahir Pasangan', type: 'date' },
    ],
  },
  {
    judul: 'Data Keluarga',
    fields: [
      { key: 'hubungan_keluarga', label: 'Hubungan' },
      { key: 'nama_keluarga_tidak_serumah', label: 'Nama Keluarga Tidak Serumah' },
      { key: 'no_tlp_keluarga', label: 'No. TLP Keluarga' },
      { key: 'alamat_keluarga', label: 'Alamat Keluarga', type: 'textarea', lebar: 'penuh' },
    ],
  },
  {
    judul: 'Data Pensiun',
    fields: [
      { key: 'nopen', label: 'Nopen' },
      { key: 'kelompok_pensiun', label: 'Kelompok Pensiun', type: 'select', pilihan: 'simulasi.kelompok_pensiun' },
      { key: 'jenis_pensiunan', label: 'Jenis Pensiun', type: 'select', pilihan: 'simulasi.jenis_pensiunan' },
      { key: 'kode_jiwa', label: 'Kode Jiwa' },
      { key: 'nama_sesuai_skep', label: 'Nama Sesuai SKEP' },
      { key: 'nomor_skep', label: 'Nomor SKEP' },
      { key: 'tanggal_skep', label: 'Tanggal SKEP', type: 'date' },
      { key: 'tmt_pensiun', label: 'TMT Pensiun', type: 'date' },
      { key: 'penerbit_skep', label: 'Penerbit SKEP' },
      { key: 'pangkat_golongan', label: 'Pangkat / Golongan' },
    ],
  },
  {
    judul: 'Data Pelayanan',
    fields: [
      { key: 'area', label: 'Area', type: 'select', pilihan: 'area' },
      { key: 'unit_pelayanan', label: 'Cabang', type: 'select', pilihan: 'unit' },
      { key: 'ao', label: 'Nama AO', type: 'select', pilihan: 'ao' },
    ],
  },
]

// Berkas yang diunggah tim cabang. Batas ukuran dalam MB, sama dengan backend (berkas.go).
export const BERKAS = [
  { kunci: 'slik', label: 'Berkas Slik', accept: '.pdf,application/pdf', format: 'PDF', maks: 10 },
  { kunci: 'pengajuan', label: 'Berkas Pengajuan', accept: '.pdf,application/pdf', format: 'PDF', maks: 10 },
  { kunci: 'wawancara', label: 'Video Wawancara', accept: '.mp4,video/mp4', format: 'MP4', maks: 300 },
  { kunci: 'asuransi', label: 'Video Asuransi', accept: '.mp4,video/mp4', format: 'MP4', maks: 300 },
]

// Ringkasan hasil simulasi yang sudah tersimpan di pengajuan (hanya dibaca).
export const HASIL_SIMULASI = [
  { key: 'nama_pensiunan', label: 'Nama Pensiunan' },
  { key: 'jenis_pinjaman', label: 'Jenis Pinjaman' },
  { key: 'tanggal_input', label: 'Tanggal Input', type: 'date' },
  { key: 'tanggal_lahir', label: 'Tanggal Lahir', type: 'date' },
  { key: 'status_pembiayaan', label: 'Status Pembiayaan' },
  { key: 'bank', label: 'Sumber Dana' },
  { key: 'produk_dipakai', label: 'Produk' },
  { key: 'tenor', label: 'Tenor (bulan)' },
  { key: 'plafon', label: 'Plafon', type: 'rupiah' },
  { key: 'angsuran', label: 'Angsuran', type: 'rupiah' },
  { key: 'total_potongan', label: 'Total Biaya Potongan', type: 'rupiah' },
  { key: 'terima_bersih', label: 'Total Pencairan', type: 'rupiah' },
]
