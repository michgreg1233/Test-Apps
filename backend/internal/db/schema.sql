-- Skema database Aplikasi Koperasi Cempaka (PostgreSQL).
-- Dijalankan otomatis saat server mulai; aman dijalankan berulang kali.

-- Nomor urut terakhir untuk kode otomatis (mis. user:KEU → 3 berarti KEU-003).
CREATE TABLE IF NOT EXISTS kode_urut (
    nama      TEXT PRIMARY KEY,
    terakhir  INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
    username       TEXT PRIMARY KEY,
    kode           TEXT NOT NULL UNIQUE,
    nama           TEXT NOT NULL,
    role           TEXT NOT NULL,
    password_hash  TEXT NOT NULL,
    dibuat         TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Foto profil (data URL kecil, ditampilkan di sidebar). Kolom ditambah untuk database lama.
ALTER TABLE users ADD COLUMN IF NOT EXISTS foto TEXT;
-- Warna sidebar pilihan tiap user (kode heks #rrggbb; kosong = warna bawaan). Database lama: kolom tema (versi awal) dihapus.
ALTER TABLE users ADD COLUMN IF NOT EXISTS warna_sidebar TEXT NOT NULL DEFAULT '';
ALTER TABLE users DROP COLUMN IF EXISTS tema;
-- Sub-role (mis. KARYAWAN): tambahan di samping role utama. Role Karyawan dulu dijadikan sub-role,
-- jadi akun yang masih berrole KARYAWAN dipindah ke Staf SDM (role SDM).
ALTER TABLE users ADD COLUMN IF NOT EXISTS subrole TEXT NOT NULL DEFAULT '';
UPDATE users SET role = 'SDM' WHERE role = 'KARYAWAN';
-- Role Administrator diganti kode ASDIR dan namanya Asisten Direktur (2026-12-18). Aman dijalankan berulang.
UPDATE users SET role = 'ASDIR' WHERE role = 'ADMIN';

-- Daftar Bank: satu baris = satu bank. Persentase dalam %, nominal dalam rupiah.
CREATE TABLE IF NOT EXISTS bank (
    kode                  TEXT PRIMARY KEY,
    nama_bank             TEXT NOT NULL,
    usia_lunas_bank       INTEGER,
    rate_bank_reguler     NUMERIC(7,4),
    rate_bank_platinum    NUMERIC(7,4),
    rate_cbd_0            NUMERIC(7,4),
    maks_plafon           BIGINT,
    simpanan_koperasi     BIGINT,
    admin                 NUMERIC(7,4),
    provisi               NUMERIC(7,4),
    provisi_asabri        NUMERIC(7,4),
    keanggotaan_koperasi  BIGINT,
    pembukaan_rekening    BIGINT,
    tatalaksana           BIGINT,
    asuransi              NUMERIC(7,4),
    flagging              BIGINT,
    admin_flagging        BIGINT,
    mutasi                BIGINT,
    bop                   NUMERIC(7,4),
    deviasi_bop           NUMERIC(7,4),     -- tidak dipakai lagi (pindah ke Simulasi Pinjaman)
    total_bop             NUMERIC(7,4),     -- tidak dipakai lagi (pindah ke Simulasi Pinjaman)
    extra_bop             BIGINT,           -- tidak dipakai lagi (pindah ke Simulasi Pinjaman)
    fee_pencairan         NUMERIC(7,4),
    fee_korwil            BIGINT,
    fee                   NUMERIC(7,4),
    display               BIGINT,
    kantor_bayar          TEXT[],           -- satu bank bisa beberapa: POS, MANTAP, BTN, BRI
    limit_bank            BIGINT,
    pemasaran             TEXT
);

-- Database lama: kantor_bayar dulu satu pilihan (TEXT), sekarang daftar (TEXT[]); tambah kolom limit.
ALTER TABLE bank ADD COLUMN IF NOT EXISTS limit_bank BIGINT;
ALTER TABLE bank ADD COLUMN IF NOT EXISTS admin_flagging BIGINT;
ALTER TABLE bank DROP CONSTRAINT IF EXISTS bank_kantor_bayar_check;
DO $$
BEGIN
    IF (SELECT data_type FROM information_schema.columns
        WHERE table_name = 'bank' AND column_name = 'kantor_bayar') = 'text' THEN
        ALTER TABLE bank ALTER COLUMN kantor_bayar TYPE TEXT[]
            USING CASE WHEN kantor_bayar IS NULL THEN NULL ELSE ARRAY[kantor_bayar] END;
    END IF;
END $$;

-- Produk yang tersedia di tiap bank, dengan batas usia dan tenor yang diatur admin.
-- Pengajuan dengan usia masuk >= usia_masuk dan usia lunas <= usia_lunas termasuk produk ini.
CREATE TABLE IF NOT EXISTS bank_produk (
    bank        TEXT NOT NULL REFERENCES bank(kode) ON DELETE CASCADE,
    produk      TEXT NOT NULL CHECK (produk IN ('Reguler', 'Platinum', 'Plus', 'Yatim')),
    usia_masuk  INTEGER NOT NULL,   -- usia masuk minimal (tahun)
    usia_lunas  INTEGER NOT NULL,   -- usia lunas maksimal (tahun)
    maks_tenor  INTEGER,            -- bulan
    rate_cbd    NUMERIC(7,4) NOT NULL DEFAULT 0,  -- rate CBD (%/tahun) untuk Total Angsuran
    rate_bank   NUMERIC(7,4) NOT NULL DEFAULT 0,  -- rate bank (%/tahun) untuk Angsuran Eff
    asuransi    NUMERIC(7,4) NOT NULL DEFAULT 0,  -- persen asuransi bank untuk produk ini
    PRIMARY KEY (bank, produk)
);
-- Database lama: rate dan asuransi dulu ada di tabel bank (satu nilai untuk semua produk).
-- Salin ke tiap produk yang belum punya nilai, lalu kolom lama tidak dipakai lagi.
ALTER TABLE bank_produk ADD COLUMN IF NOT EXISTS rate_cbd  NUMERIC(7,4) NOT NULL DEFAULT 0;
ALTER TABLE bank_produk ADD COLUMN IF NOT EXISTS rate_bank NUMERIC(7,4) NOT NULL DEFAULT 0;
ALTER TABLE bank_produk ADD COLUMN IF NOT EXISTS asuransi  NUMERIC(7,4) NOT NULL DEFAULT 0;
ALTER TABLE bank_produk ADD COLUMN IF NOT EXISTS maks_plafon BIGINT; -- 0/kosong = ikut maks plafon bank
UPDATE bank_produk p SET
    rate_cbd  = COALESCE(b.rate_cbd_0, 0),
    rate_bank = COALESCE(CASE p.produk WHEN 'Reguler' THEN b.rate_bank_reguler
                                       WHEN 'Platinum' THEN b.rate_bank_platinum END, 0),
    asuransi  = COALESCE(b.asuransi, 0)
FROM bank b
WHERE b.kode = p.bank AND p.rate_cbd = 0 AND p.rate_bank = 0 AND p.asuransi = 0;

-- Database lama: dulu satu baris bank = satu produk. Pindahkan produknya ke bank_produk,
-- lalu hapus kolom produk lama dari tabel bank (jenis pensiun tidak dipakai lagi).
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'bank' AND column_name = 'nama_produk') THEN
        INSERT INTO bank_produk (bank, produk, usia_masuk, usia_lunas, maks_tenor)
            SELECT kode, nama_produk, usia_masuk, usia_lunas, maks_tenor FROM bank
            ON CONFLICT DO NOTHING;
        ALTER TABLE bank DROP COLUMN nama_produk, DROP COLUMN usia_masuk,
            DROP COLUMN usia_lunas, DROP COLUMN maks_tenor, DROP COLUMN IF EXISTS jenis_pensiun;
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS area_pelayanan (
    kode      TEXT PRIMARY KEY,
    nama      TEXT NOT NULL,
    bank      TEXT REFERENCES bank(kode),
    provinsi  TEXT
);

-- Perubahan untuk database lama: area dulu terhubung ke koperasi, sekarang ke bank.
-- Kolom koperasi lama dibiarkan (tidak dihapus) agar tidak ada data yang hilang.
ALTER TABLE area_pelayanan ADD COLUMN IF NOT EXISTS bank TEXT REFERENCES bank(kode);
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'area_pelayanan' AND column_name = 'koperasi') THEN
        ALTER TABLE area_pelayanan ALTER COLUMN koperasi DROP NOT NULL;
    END IF;
END $$;

-- Status area pelayanan: ACTIVE atau INACTIVE.
ALTER TABLE area_pelayanan ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'ACTIVE';

-- Penanda import data sekali (mis. daftar area awal), supaya data yang sudah dihapus tidak ditambahkan lagi.
CREATE TABLE IF NOT EXISTS data_impor (
    kunci   TEXT PRIMARY KEY,
    dibuat  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS unit_pelayanan (
    kode         TEXT PRIMARY KEY,
    nama         TEXT NOT NULL,
    area         TEXT NOT NULL REFERENCES area_pelayanan(kode),
    alamat       TEXT,
    kepala_unit  TEXT,
    telepon      TEXT
);
-- Unit pelayanan hanya punya kode (UP-xxxx), nama, dan status (ACTIVE / INACTIVE).
-- Kolom area, alamat, kepala unit, dan telepon dibiarkan di database (tidak dipakai lagi).
ALTER TABLE unit_pelayanan ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'ACTIVE';
ALTER TABLE unit_pelayanan ALTER COLUMN area DROP NOT NULL;

-- Pengajuan dari hasil simulasi pinjaman (dibuat dari menu Simulasi Pinjaman).
CREATE TABLE IF NOT EXISTS pengajuan (
    kode             TEXT PRIMARY KEY,
    nopen            TEXT,
    nama_pensiunan   TEXT,
    tanggal_input    DATE,
    tanggal_lahir    DATE,
    jenis_pinjaman   TEXT,
    jenis_pensiunan  TEXT,
    kelompok_pensiun TEXT,
    status_pembiayaan TEXT,
    bank             TEXT,
    produk_dipakai   TEXT,
    tenor            INTEGER,
    plafon           BIGINT,
    angsuran         BIGINT,
    total_potongan   BIGINT,
    terima_bersih    BIGINT,
    status           TEXT NOT NULL DEFAULT 'Diajukan',
    dibuat_oleh      TEXT
);

-- Form Pengajuan Pinjaman (diisi tim cabang setelah hasil simulasi diajukan). Berkas (PDF/MP4) disimpan sebagai file, bukan di kolom ini.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS jenis_akad TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS jenis_margin TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS juru_bayar_awal TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS kantor_bayar TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS juru_bayar_tujuan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS nomor_rekening_juru_bayar_tujuan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS pembiayaan_sebelumnya TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS nik_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS nama_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tempat_lahir_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS masa_berlaku_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS no_tlp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS npwp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS pendidikan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS jenis_kelamin TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS agama TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS alamat_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS rt_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS rw_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS kelurahan_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS kecamatan_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS provinsi_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS kabupaten_kota_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS kode_pos_ktp TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS latitude TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS longitude TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS nama_ibu_kandung TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS status_perkawinan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS nik_pasangan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS nama_pasangan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tempat_lahir_pasangan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS hubungan_keluarga TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS nama_keluarga_tidak_serumah TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS no_tlp_keluarga TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS alamat_keluarga TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS kode_jiwa TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS nama_sesuai_skep TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS nomor_skep TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS penerbit_skep TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS pangkat_golongan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS unit_pelayanan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS ao TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tanggal_pelunasan DATE;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tanggal_lahir_ktp DATE;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tanggal_lahir_pasangan DATE;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tanggal_skep DATE;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tmt_pensiun DATE;

-- Tahap 1: Pengecekan SLIK (Daftar Slik) dan riwayat task pinjaman (Mich, 2026-12-19).
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tanggal_akad DATE;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tujuan_penggunaan TEXT;
-- Waktu pembuatan pengajuan (dengan jam). Baris lama diisi waktu migrasi ini dijalankan.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS task_aktif TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS status_task TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS tanggal_task_masuk TIMESTAMPTZ;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS status_slik TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS file_hasil_slik TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS keterangan_slik TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS slik_diperiksa_oleh TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS slik_diperiksa_pada TIMESTAMPTZ;
-- Hasil simulasi disimpan di pengajuan sebagai kolom sim_ (Mich, 2026-12-19); daftar kolom sama dengan kolomSimulasi di internal/master/simulasi_pengajuan.go.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_gaji_bersih TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_deviasi TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_extra_bop TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_pelunasan_take_over TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_potongan_dimuka TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_kantor_bayar_sebelum TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_sumber_dana TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_tenor TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_plafon TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_status_pembiayaan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_in_pembiayaan_sebelumnya TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_bop_bank TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_deviasi TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_extra_bop TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_extra_bop_persen TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_total_bop TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_suku_bunga TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_rate_bank TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_angsuran TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_simpanan_koperasi TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_angsuran_net TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_baa TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_angsuran_eff TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_gaji_bersih TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_sisa_gaji TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_asuransi_persen TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_total_potongan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_potongan_dimuka TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_angsuran_dimuka TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_pelunasan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_terima_bersih TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_pencairan_tahap1 TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_pencairan_tahap2 TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_usia_tahun TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_usia_bulan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_usia_hari TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_usia_masuk_tahun TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_usia_masuk_bulan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_usia_masuk_hari TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_usia_lunas_tahun TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_usia_lunas_bulan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_usia_lunas_hari TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_produk_dipakai_produk TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_produk_dipakai_usia_masuk TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_produk_dipakai_usia_lunas TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_produk_dipakai_maks_tenor TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_produk_dipakai_rate_cbd TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_produk_dipakai_rate_bank TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_produk_dipakai_asuransi TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_produk_dipakai_maks_plafon TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_produk_tersedia TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_potongan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_peringatan TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_rekomendasi TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_bank_kode TEXT;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS sim_bank_nama TEXT;

-- Daftar Verifikasi (Mich, 2026-12-19): '' = belum diambil verifikator; '1', '2', '3' = masuk tabel Verifikator N.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS verifikator TEXT NOT NULL DEFAULT '';
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS verifikator_diambil_pada TIMESTAMPTZ;
-- Nama verifikator yang Periksa pengajuan ini, disimpan saat Periksa (Mich, 2026-12-21). Kosong = data lama.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS verifikator_nama TEXT NOT NULL DEFAULT '';
-- Setujui di Verifikator memasukkan pengajuan ke Daftar Komite (Mich, 2026-12-19). NULL = belum masuk Komite.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS komite_masuk_pada TIMESTAMPTZ;
-- Status di Daftar Komite: '' atau 'Ditolak' (Tolak, Mich 2026-12-19). Pengajuan tetap tampil di Komite.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS komite_status TEXT NOT NULL DEFAULT '';
-- Keputusan bank di Daftar Approval (Mich, 2026-12-21): Disetujui (ke Checker Akad) atau Ditolak (ke Approval Ditolak).
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS approval_status TEXT NOT NULL DEFAULT '';
-- Ditolak (Mich, 2026-12-21): '' atau 'verifikasi' (ditolak di tabel Verifikator) atau 'komite' (ditolak di Daftar Komite).
-- Pengajuan yang ditolak tampil di Pending Verifikasi.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS ditolak_tahap TEXT NOT NULL DEFAULT '';
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS ditolak_pada TIMESTAMPTZ;
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS ditolak_oleh TEXT NOT NULL DEFAULT '';
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS ditolak_catatan TEXT NOT NULL DEFAULT '';
-- Riwayat tahap (Mich, 2026-12-21): satu tabel untuk semua tahap. Riwayat SLIK lama tetap di pengajuan.
CREATE TABLE IF NOT EXISTS riwayat_tahap (
    id             BIGSERIAL PRIMARY KEY,
    pengajuan_kode TEXT NOT NULL,
    tahap          TEXT NOT NULL,
    aksi           TEXT NOT NULL,
    pelaku         TEXT NOT NULL DEFAULT '',
    catatan        TEXT NOT NULL DEFAULT '',
    pada           TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS riwayat_tahap_pengajuan ON riwayat_tahap (pengajuan_kode, pada);
-- Pelengkapan Data / Berkas (Mich, 2026-12-19): pengajuan parkir di sini sampai di-Approve.
-- Approve mengirim pengajuan ke Daftar SLIK dan Daftar Verifikasi sekaligus. NULL = belum di-Approve.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS lengkap_pada TIMESTAMPTZ;
-- Pengajuan lama (sebelum Pelengkapan ada) dianggap sudah lengkap, supaya tetap tampil. Hanya sekali.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM data_impor WHERE kunci = 'lengkap_pada_awal') THEN
        UPDATE pengajuan SET lengkap_pada = created_at WHERE lengkap_pada IS NULL;
        INSERT INTO data_impor (kunci) VALUES ('lengkap_pada_awal');
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS pengajuan_task (
    id            BIGSERIAL PRIMARY KEY,
    pengajuan_kode TEXT NOT NULL REFERENCES pengajuan(kode) ON DELETE CASCADE,
    task_action   TEXT NOT NULL,
    task_name     TEXT NOT NULL,
    entered_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at  TIMESTAMPTZ,
    status        TEXT,
    note          TEXT,
    pemeriksa     TEXT
);

CREATE TABLE IF NOT EXISTS mitra (
    kode     TEXT PRIMARY KEY,
    nama     TEXT NOT NULL,
    jenis    TEXT,
    kontak   TEXT,
    telepon  TEXT,
    status   TEXT NOT NULL DEFAULT 'Aktif'
);

CREATE TABLE IF NOT EXISTS account_officer (
    kode            TEXT PRIMARY KEY,
    nama            TEXT NOT NULL,
    unit            TEXT NOT NULL REFERENCES unit_pelayanan(kode),
    telepon         TEXT,
    jumlah_nasabah  INTEGER NOT NULL DEFAULT 0,
    status          TEXT NOT NULL DEFAULT 'Aktif'
);

-- Cabang yang bisa dilayani AO (satu AO bisa banyak cabang, satu cabang bisa banyak AO).
-- Kolom account_officer.unit tetap ada (wajib, berisi cabang pertama) dan tidak dihapus.
CREATE TABLE IF NOT EXISTS account_officer_cabang (
    ao    TEXT NOT NULL REFERENCES account_officer(kode) ON DELETE CASCADE,
    unit  TEXT NOT NULL REFERENCES unit_pelayanan(kode) ON DELETE CASCADE,
    PRIMARY KEY (ao, unit)
);
-- Isi awal dari kolom unit yang lama (aman dijalankan berulang).
INSERT INTO account_officer_cabang (ao, unit)
    SELECT kode, unit FROM account_officer WHERE unit IS NOT NULL
    ON CONFLICT DO NOTHING;

-- Area pengajuan (pilihan tunggal di Data Pelayanan). Cabang difilter menurut area ini.
ALTER TABLE pengajuan ADD COLUMN IF NOT EXISTS area TEXT;

-- Data karyawan (menu SDM › Data Karyawan).
CREATE TABLE IF NOT EXISTS karyawan (
    kode           TEXT PRIMARY KEY,
    nama           TEXT NOT NULL,
    nip            TEXT,
    jabatan        TEXT,
    unit           TEXT REFERENCES unit_pelayanan(kode),
    tanggal_masuk  DATE,
    telepon        TEXT,
    status         TEXT NOT NULL DEFAULT 'Aktif'
);

-- Karyawan Pusat atau Cabang. Hanya karyawan Pusat yang boleh punya akun login dan absen.
ALTER TABLE karyawan ADD COLUMN IF NOT EXISTS penempatan TEXT NOT NULL DEFAULT 'Pusat';
-- Status kerja karyawan: PKWT (kontrak) atau Tetap.
ALTER TABLE karyawan ADD COLUMN IF NOT EXISTS status_kerja TEXT NOT NULL DEFAULT 'PKWT';
-- Rekening dan metode bayar gaji (default TRANSFER).
ALTER TABLE karyawan ADD COLUMN IF NOT EXISTS no_rekening TEXT NOT NULL DEFAULT '';
ALTER TABLE karyawan ADD COLUMN IF NOT EXISTS metode_bayar TEXT NOT NULL DEFAULT 'TRANSFER';
-- Divisi karyawan (teks bebas, boleh kosong).
ALTER TABLE karyawan ADD COLUMN IF NOT EXISTS divisi TEXT NOT NULL DEFAULT '';
-- Akun login karyawan (boleh kosong; satu akun hanya untuk satu karyawan).
-- Akun dihapus dari Daftar User → karyawan otomatis tidak punya akun lagi.
ALTER TABLE karyawan ADD COLUMN IF NOT EXISTS username TEXT UNIQUE REFERENCES users(username) ON DELETE SET NULL;

-- Absensi karyawan pusat: satu baris per karyawan per hari (tanggal WIB).
-- Lokasi GPS dan jarak (meter) ke kantor dicatat saat masuk dan pulang; foto berupa data URL.
CREATE TABLE IF NOT EXISTS absensi (
    karyawan      TEXT NOT NULL REFERENCES karyawan(kode),
    tanggal       DATE NOT NULL,
    jam_masuk     TIMESTAMPTZ NOT NULL,
    lat_masuk     DOUBLE PRECISION NOT NULL,
    lng_masuk     DOUBLE PRECISION NOT NULL,
    jarak_masuk   DOUBLE PRECISION NOT NULL,
    terlambat     BOOLEAN NOT NULL DEFAULT false,
    foto_masuk    TEXT NOT NULL,
    jam_pulang    TIMESTAMPTZ,
    lat_pulang    DOUBLE PRECISION,
    lng_pulang    DOUBLE PRECISION,
    jarak_pulang  DOUBLE PRECISION,
    pulang_cepat  BOOLEAN NOT NULL DEFAULT false,
    foto_pulang   TEXT,
    PRIMARY KEY (karyawan, tanggal)
);

-- Lokasi kantor yang valid untuk absen (kantor pusat dan cabang tempat AO bekerja).
CREATE TABLE IF NOT EXISTS lokasi_absensi (
    kode  TEXT PRIMARY KEY,
    nama  TEXT NOT NULL,
    lat   DOUBLE PRECISION NOT NULL,
    lng   DOUBLE PRECISION NOT NULL
);
ALTER TABLE absensi ADD COLUMN IF NOT EXISTS lokasi_masuk TEXT NOT NULL DEFAULT '';
ALTER TABLE absensi ADD COLUMN IF NOT EXISTS lokasi_pulang TEXT;

-- Kode IMS/IPC dari Admin SDM per sel absen: Cek In (masuk) = IMS, Cek Out (pulang) = IPC.
CREATE TABLE IF NOT EXISTS absensi_kode (
    karyawan TEXT NOT NULL REFERENCES karyawan(kode),
    tanggal  DATE NOT NULL,
    slot     TEXT NOT NULL CHECK (slot IN ('masuk', 'pulang')),
    kode     TEXT NOT NULL,
    PRIMARY KEY (karyawan, tanggal, slot)
);

-- Sarana prasarana (menu SDM › Sarana Prasarana): jenis barang, dan unit fisik tiap jenis.
-- unit_terakhir: nomor unit terakhir (tidak pernah dipakai ulang), kode unit = KODE-001.
CREATE TABLE IF NOT EXISTS sarana_barang (
    kode           TEXT PRIMARY KEY,
    nama           TEXT NOT NULL,
    departemen     TEXT NOT NULL DEFAULT '',
    satuan         TEXT NOT NULL DEFAULT '',
    unit_terakhir  INTEGER NOT NULL DEFAULT 0
);

-- Unit fisik dengan lokasi sendiri; kode unit dipakai di QR code (satu QR per unit).
CREATE TABLE IF NOT EXISTS sarana_unit (
    kode    TEXT PRIMARY KEY,
    barang  TEXT NOT NULL REFERENCES sarana_barang(kode),
    lokasi  TEXT NOT NULL DEFAULT '',
    dibuat  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS sarana_unit_barang ON sarana_unit (barang);
-- Foto bukti bahwa unit benar ada (data URL, boleh kosong).
ALTER TABLE sarana_unit ADD COLUMN IF NOT EXISTS foto TEXT;

-- SDM: gaji pokok, tunjangan, dan masa PKWT tiap karyawan (satu baris per karyawan).
-- Hak akses role yang diubah Administrator (menu/submenu); tanpa baris = pakai bawaan kode.
CREATE TABLE IF NOT EXISTS role_akses (
    kode    TEXT PRIMARY KEY,
    akses   TEXT[] NOT NULL,
    diubah  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Hak akses khusus per user (Daftar User › Hak akses). Bila ada, menggantikan hak akses role user itu (2026-12-18).
CREATE TABLE IF NOT EXISTS user_akses (
    username TEXT PRIMARY KEY REFERENCES users(username) ON DELETE CASCADE,
    akses    TEXT[] NOT NULL,
    diubah   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Izin kelola per user (Daftar User › Izin), menggantikan izin kelola bawaan role (2026-12-18).
CREATE TABLE IF NOT EXISTS user_izin (
    username TEXT PRIMARY KEY REFERENCES users(username) ON DELETE CASCADE,
    izin     TEXT[] NOT NULL,
    diubah   TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Role buatan (Daftar Role › Tambah Role, 2026-12-19). Hak akses awal disalin dari role lain; perubahannya di role_akses.
CREATE TABLE IF NOT EXISTS role_kustom (
    kode       TEXT PRIMARY KEY,
    nama       TEXT NOT NULL,
    prefix     TEXT NOT NULL UNIQUE,
    deskripsi  TEXT NOT NULL DEFAULT '',
    akses      TEXT[] NOT NULL,
    dibuat     TIMESTAMPTZ NOT NULL DEFAULT now()
);
UPDATE role_akses SET kode = 'ASDIR' WHERE kode = 'ADMIN' AND NOT EXISTS (SELECT 1 FROM role_akses WHERE kode = 'ASDIR');

CREATE TABLE IF NOT EXISTS gaji_karyawan (
    karyawan    TEXT PRIMARY KEY REFERENCES karyawan(kode),
    gaji_pokok  BIGINT NOT NULL DEFAULT 0,
    tunjangan   BIGINT NOT NULL DEFAULT 0,
    pkwt_awal   DATE,
    pkwt_akhir  DATE
);
-- Gaji diinput sebagai total; rincian (pokok 65%, tunjangan jabatan 20%, makan 8%, transport 7%) dihitung dari total.
ALTER TABLE gaji_karyawan ADD COLUMN IF NOT EXISTS total BIGINT NOT NULL DEFAULT 0;
UPDATE gaji_karyawan SET total = gaji_pokok + tunjangan WHERE total = 0 AND gaji_pokok + tunjangan <> 0;
UPDATE gaji_karyawan SET gaji_pokok = ROUND(total * 0.65)::BIGINT, tunjangan = total - ROUND(total * 0.65)::BIGINT
    WHERE gaji_pokok + tunjangan <> total;

-- SDM: bonus, lembur, dan potongan tiap karyawan pada satu periode gaji (periode = YYYY-MM).
CREATE TABLE IF NOT EXISTS gaji_periode (
    periode   TEXT NOT NULL,
    karyawan  TEXT NOT NULL REFERENCES karyawan(kode),
    bonus     BIGINT NOT NULL DEFAULT 0,
    lembur    BIGINT NOT NULL DEFAULT 0,
    potongan  BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (periode, karyawan)
);
ALTER TABLE gaji_periode ADD COLUMN IF NOT EXISTS tunj_komunikasi BIGINT NOT NULL DEFAULT 0;
ALTER TABLE gaji_periode ADD COLUMN IF NOT EXISTS bpjs_kesehatan BIGINT NOT NULL DEFAULT 0;
ALTER TABLE gaji_periode ADD COLUMN IF NOT EXISTS bpjs_ketenagakerjaan BIGINT NOT NULL DEFAULT 0;
ALTER TABLE gaji_periode ADD COLUMN IF NOT EXISTS pph BIGINT NOT NULL DEFAULT 0;
ALTER TABLE gaji_periode ADD COLUMN IF NOT EXISTS iuran BIGINT NOT NULL DEFAULT 0;
ALTER TABLE gaji_periode ADD COLUMN IF NOT EXISTS potongan_pinjaman BIGINT NOT NULL DEFAULT 0;

-- SDM: daftar periode gaji. Periode draf bisa diisi; setelah disubmit terkunci dan slipnya dibuat.
CREATE TABLE IF NOT EXISTS gaji_periode_master (
    periode        TEXT PRIMARY KEY,
    status         TEXT NOT NULL DEFAULT 'draf',
    dibuat         TIMESTAMPTZ NOT NULL DEFAULT now(),
    tanggal_submit DATE
);

-- SDM: salinan slip gaji per karyawan untuk satu periode yang sudah disubmit (tidak berubah setelahnya).
CREATE TABLE IF NOT EXISTS slip_gaji (
    periode          TEXT NOT NULL,
    karyawan         TEXT NOT NULL,
    nip              TEXT NOT NULL DEFAULT '',
    nama             TEXT NOT NULL DEFAULT '',
    jabatan          TEXT NOT NULL DEFAULT '',
    departemen       TEXT NOT NULL DEFAULT '',
    gaji_pokok       BIGINT NOT NULL DEFAULT 0,
    tunj_jabatan     BIGINT NOT NULL DEFAULT 0,
    tunj_makan       BIGINT NOT NULL DEFAULT 0,
    tunj_transport   BIGINT NOT NULL DEFAULT 0,
    bonus            BIGINT NOT NULL DEFAULT 0,
    lembur           BIGINT NOT NULL DEFAULT 0,
    terlambat        INT NOT NULL DEFAULT 0,
    potongan_absensi BIGINT NOT NULL DEFAULT 0,
    potongan_lainnya BIGINT NOT NULL DEFAULT 0,
    gaji_bersih      BIGINT NOT NULL DEFAULT 0,
    no_rekening      TEXT NOT NULL DEFAULT '',
    metode_bayar     TEXT NOT NULL DEFAULT 'TRANSFER',
    PRIMARY KEY (periode, karyawan)
);
ALTER TABLE slip_gaji ADD COLUMN IF NOT EXISTS no_rekening TEXT NOT NULL DEFAULT '';
ALTER TABLE slip_gaji ADD COLUMN IF NOT EXISTS metode_bayar TEXT NOT NULL DEFAULT 'TRANSFER';

-- SDM: pengajuan cuti, izin, dan sakit.
CREATE TABLE IF NOT EXISTS pengajuan_izin (
    kode         TEXT PRIMARY KEY,
    karyawan     TEXT NOT NULL REFERENCES karyawan(kode),
    jenis        TEXT NOT NULL,
    mulai        DATE NOT NULL,
    selesai      DATE NOT NULL,
    alasan       TEXT NOT NULL DEFAULT '',
    status       TEXT NOT NULL DEFAULT 'Diajukan',
    catatan      TEXT NOT NULL DEFAULT '',
    diputus_oleh TEXT NOT NULL DEFAULT '',
    dibuat       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS pengajuan_izin_karyawan ON pengajuan_izin (karyawan);

-- SDM: pengajuan perjalanan dinas beserta nominal biayanya.
CREATE TABLE IF NOT EXISTS perjalanan_dinas (
    kode         TEXT PRIMARY KEY,
    karyawan     TEXT NOT NULL REFERENCES karyawan(kode),
    tujuan       TEXT NOT NULL,
    berangkat    DATE NOT NULL,
    kembali      DATE NOT NULL,
    keperluan    TEXT NOT NULL DEFAULT '',
    nominal      BIGINT NOT NULL DEFAULT 0,
    status       TEXT NOT NULL DEFAULT 'Diajukan',
    catatan      TEXT NOT NULL DEFAULT '',
    diputus_oleh TEXT NOT NULL DEFAULT '',
    dibuat       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS perjalanan_dinas_karyawan ON perjalanan_dinas (karyawan);

-- Bukti penggunaan dana perjalanan dinas (data URL gambar atau PDF).
CREATE TABLE IF NOT EXISTS perjalanan_dinas_bukti (
    id        BIGSERIAL PRIMARY KEY,
    perjadin  TEXT NOT NULL REFERENCES perjalanan_dinas(kode) ON DELETE CASCADE,
    nama      TEXT NOT NULL,
    jenis     TEXT NOT NULL,
    data      TEXT NOT NULL,
    dibuat    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS perjalanan_dinas_bukti_perjadin ON perjalanan_dinas_bukti (perjadin);

-- Hari libur tambahan dari menu Absensi › Hari Libur (tanggal merah dan libur lain).
CREATE TABLE IF NOT EXISTS hari_libur (
    tanggal    DATE PRIMARY KEY,
    keterangan TEXT NOT NULL DEFAULT ''
);
-- Hari kerja tambahan: tanggal yang biasanya libur (mis. Sabtu) tetapi dianggap hari kerja.
ALTER TABLE hari_libur ADD COLUMN IF NOT EXISTS kerja_tambahan BOOLEAN NOT NULL DEFAULT FALSE;

-- Pengajuan lembur (total jam, tanpa nilai rupiah). Status: Diajukan, Disetujui, Ditolak.
CREATE TABLE IF NOT EXISTS pengajuan_lembur (
    id            BIGSERIAL PRIMARY KEY,
    kode          TEXT GENERATED ALWAYS AS ('LBR-' || lpad(id::text, 6, '0')) STORED UNIQUE,
    karyawan      TEXT NOT NULL REFERENCES karyawan(kode),
    tanggal       DATE NOT NULL,
    jam           NUMERIC(5,2) NOT NULL,
    hari_libur    BOOLEAN NOT NULL DEFAULT FALSE,
    status        TEXT NOT NULL DEFAULT 'Diajukan',
    diajukan_oleh TEXT NOT NULL DEFAULT '',
    diputus_oleh  TEXT NOT NULL DEFAULT '',
    dibuat        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS pengajuan_lembur_karyawan ON pengajuan_lembur (karyawan);
-- Pengajuan batch dari Manajer SDM: satu batch berisi beberapa karyawan dengan tanggal dan jam yang sama.
ALTER TABLE pengajuan_lembur ADD COLUMN IF NOT EXISTS batch TEXT NOT NULL DEFAULT '';
ALTER TABLE pengajuan_lembur ADD COLUMN IF NOT EXISTS konteks TEXT NOT NULL DEFAULT '';
