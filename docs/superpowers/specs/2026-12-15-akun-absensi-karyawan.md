# Rancangan: akun login dan absensi karyawan

Status: **DRAF**, menunggu keputusan Mich (lihat bagian "Pertanyaan terbuka").
Belum ada kode yang diubah.

## Tujuan

- Karyawan tetap tercatat di **SDM › Data Karyawan**.
- Karyawan bisa dibuatkan **akun login** (opsional) dan bisa **absen** sendiri.
- Ada penanda **Karyawan Koperasi CBD Pusat**.
- Akun karyawan tetap punya **role** (Administrator, Manajer, Keuangan, dsb.).
- Ada karyawan yang **hanya boleh membuka bagian SDM** (administrasi SDM).

## Keadaan sekarang

- Tabel `users` (akun: username, kode role mis. KEU-001, nama, role) dan tabel
  `karyawan` (KRY-xxx: nama, nip, jabatan, unit, tanggal masuk, telepon, status)
  **tidak terhubung**.
- Role `ADMIN_SDM` (ASD) sudah ada: Profil Saya + seluruh menu SDM + kelola
  data karyawan.
- Submenu SDM › Absensi masih placeholder.

## Usulan

### 1. Hubungan karyawan ↔ akun (satu karyawan, paling banyak satu akun)

- Kolom baru `karyawan.username` (boleh kosong, unik, merujuk `users.username`).
- Kosong = karyawan tanpa akun. Akun tanpa karyawan tetap boleh (mis. akun admin sistem).
- Di form karyawan ada bagian **"Akun login"**: centang "Buat akun", isi username,
  kata sandi awal, dan pilih role. Nama akun mengikuti nama karyawan.
- Di Daftar User muncul kolom "Karyawan" (KRY-xxx) bila akun terhubung.
- Karyawan dinonaktifkan → akunnya tidak bisa login. Karyawan dihapus → akunnya
  ikut dihapus (perlu konfirmasi; aturan "minimal satu Administrator" tetap berlaku).

### 2. Penanda Karyawan Pusat

- Kolom baru `karyawan.penempatan`: `Pusat` atau `Unit`.
  - `Pusat` → label "Koperasi CBD Pusat", isian Unit Pelayanan tidak wajib.
  - `Unit` → wajib memilih Unit Pelayanan.
- Tabel Data Karyawan menampilkan penanda ini dan bisa difilter.

### 3. Role

- Role akun tetap dipakai seperti sekarang untuk menentukan menu.
- Role baru **Karyawan** (awalan `KRW`, lihat pertanyaan 6): hanya Profil Saya + Absensi Saya.
- **Semua akun yang terhubung ke karyawan** otomatis mendapat menu **Absensi Saya**,
  apa pun role-nya (Manajer, Keuangan, dst.).
- Karyawan yang hanya mengurus SDM memakai role **Admin SDM** yang sudah ada.

### 4. Absensi

- Menu **Profile › Absensi Saya** (atau SDM › Absensi Saya): tombol **Absen Masuk** dan
  **Absen Pulang**; jam diambil dari server, bukan dari komputer karyawan.
- Satu baris per karyawan per hari: tanggal, jam masuk, jam pulang, keterangan
  (Hadir / Terlambat / Izin / Sakit / Cuti / Alpa).
- **SDM › Absensi** (Admin SDM, Manajer, Admin): rekap per tanggal/bulan per karyawan,
  koreksi manual oleh Admin SDM (dicatat siapa yang mengubah).
- Tabel baru:

```sql
CREATE TABLE IF NOT EXISTS absensi (
    karyawan    TEXT NOT NULL REFERENCES karyawan(kode) ON DELETE CASCADE,
    tanggal     DATE NOT NULL,
    jam_masuk   TIMESTAMPTZ,
    jam_pulang  TIMESTAMPTZ,
    keterangan  TEXT NOT NULL DEFAULT 'Hadir',
    diubah_oleh TEXT,          -- username bila dikoreksi Admin SDM
    PRIMARY KEY (karyawan, tanggal)
);
ALTER TABLE karyawan ADD COLUMN IF NOT EXISTS username TEXT UNIQUE REFERENCES users(username);
ALTER TABLE karyawan ADD COLUMN IF NOT EXISTS penempatan TEXT NOT NULL DEFAULT 'Pusat';
```

## Pertanyaan terbuka (perlu jawaban Mich)

1. **"Hanya bisa akses bagian SDM di administrasi"**: apakah cukup role Admin SDM
   yang sudah ada (seluruh menu SDM + kelola data karyawan), atau ada submenu
   "Administrasi" khusus di SDM yang belum dibuat?
2. **Karyawan non-pusat**: apakah ada karyawan unit/cabang di daftar ini? Kalau ada,
   apakah mereka juga boleh login dan absen, atau hanya karyawan pusat?
3. **Siapa yang membuat akun karyawan**: hanya Administrator, atau Admin SDM juga?
   Kalau Admin SDM boleh, role apa saja yang boleh ia berikan (usul: semua kecuali Administrator)?
4. **Cara absen**: cukup tombol masuk/pulang (jam server), atau perlu lokasi GPS / foto
   selfie / dibatasi jaringan kantor?
5. **Jam kerja**: jam masuk dan pulang standar berapa, dan berapa menit toleransi
   sebelum dihitung "Terlambat"? Hari kerja Senin–Jumat atau Senin–Sabtu?
6. **Role Karyawan biasa** (hanya absen + profil): perlu? Awalan kode usul `KRW`.
