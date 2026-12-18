<<<<<<< HEAD
# Aplikasi Koperasi Cempaka Bahtera Digdaya (Tim Pusat)

Login wajib, sidebar 6 menu utama (Profile, Dashboard, SDM, Keuangan,
Pembiayaan, Operasional) yang disaring sesuai role, kelola user, dan tambah/hapus
data master Profile.

- `backend/` — Go (stdlib `net/http` + bcrypt). API login/sesi, menyajikan hasil build frontend.
- `frontend/` — React + Vite + React Router.

## Menjalankan (development)

Butuh Go 1.24+ dan Node.js 20+. PostgreSQL opsional (lihat bagian Database).

```bash
# Terminal 1: backend di :8080
cd backend
go run .   # membaca pengaturan dari backend/.env

# Terminal 2: frontend di :5173 (proxy /api ke :8080)
cd frontend
npm install
npm run dev
```

Buka http://localhost:5173 lalu login dengan `admin` / kata sandi dari `ADMIN_PASSWORD`.

## Menjalankan (satu server)

```bash
cd frontend && npm install && npm run build
cd ../backend && go build -o koperasi.exe && .\koperasi.exe   # pengaturan dari backend/.env
```

Buka http://localhost:8080.

## Pengaturan (.env)

Backend membaca `backend/.env` saat dijalankan dari folder `backend`. Contoh
lengkap dan penjelasannya ada di `backend/.env.example`. File `.env` tidak
ikut masuk git karena berisi kata sandi. Variabel yang sudah diset di
PowerShell tetap lebih diutamakan daripada isi `.env`.

## Database (PostgreSQL)

Bila `DATABASE_URL` diisi, user dan data master disimpan di PostgreSQL. Tabel
dibuat otomatis saat server mulai (skema: `backend/internal/db/schema.sql`).
Bila kosong, data disimpan di memori dan hilang saat server dimulai ulang.

### Memasang di Windows

1. Unduh installer PostgreSQL (versi 18) dari https://www.postgresql.org/download/windows/
   lalu jalankan. Catat **kata sandi user `postgres`** yang Anda buat; port biarkan `5432`.
   pgAdmin ikut terpasang bila dicentang.
2. Buat database `koperasi_cbd` di PowerShell (masukkan kata sandi `postgres` saat diminta):
   ```powershell
   & "C:\Program Files\PostgreSQL\18\bin\createdb.exe" -U postgres koperasi_cbd
   ```
   Atau lewat pgAdmin: klik kanan **Databases → Create → Database…**, nama `koperasi_cbd`.
3. Buka `backend\.env`, hapus tanda `#` di depan `DATABASE_URL`, dan ganti
   `PASSWORD_POSTGRES` dengan kata sandi dari langkah 1. Bila kata sandi memuat
   karakter `@ : / ? # %`, tulis dalam bentuk URL-encoded (mis. `@` → `%40`).
4. Jalankan backend:
   ```powershell
   cd backend
   go run .
   ```
   Log harus menampilkan `Penyimpanan: PostgreSQL`. Saat pertama kali, akun admin
   dibuat dari `ADMIN_USERNAME`/`ADMIN_PASSWORD`, dan data contoh dimasukkan bila
   `DB_ISI_CONTOH=true`.

Untuk database sungguhan, pakai `DB_ISI_CONTOH=false` dan kata sandi admin yang kuat.
Bila sudah terlanjur terisi data contoh, kosongkan dengan (di psql/pgAdmin):
`TRUNCATE account_officer, unit_pelayanan, area_pelayanan, mitra, bank_produk, bank;`

### Tes dengan database

```powershell
cd backend
$env:TEST_DATABASE_URL="postgres://postgres:PASSWORD@localhost:5432/koperasi_test?sslmode=disable"
go test -p 1 ./...
```
Pakai database khusus tes (mis. `koperasi_test`): isi tabelnya dihapus saat tes.

## Variabel lingkungan backend

| Variabel | Bawaan | Keterangan |
|---|---|---|
| `ADDR` | `:8080` | Alamat server |
| `ADMIN_USERNAME` | `admin` | Username akun awal |
| `ADMIN_PASSWORD` | `admin123` | **Wajib diganti** |
| `SESSION_SECRET` | acak | Kunci tanda tangan sesi; isi agar sesi tetap berlaku setelah restart |
| `COOKIE_SECURE` | `false` | Isi `true` bila memakai HTTPS |
| `STATIC_DIR` | `../frontend/dist` | Folder hasil build frontend |
| `DATABASE_URL` | kosong | Koneksi PostgreSQL; kosong = simpan di memori |
| `DB_ISI_CONTOH` | `false` | `true` = isi data contoh bila tabel masih kosong |

## API

- `POST /api/login` `{username, password}` → set cookie sesi HttpOnly (8 jam)
- `POST /api/logout`
- `GET /api/me` → data pengguna (401 bila belum login)
- `GET /api/me` juga mengirim `role_nama`, `akses` (daftar menu yang boleh dibuka), dan `kelola`.
- `GET /api/master/{entity}` → `{rows, contoh, bisa_kelola}` untuk tabel Profile. Entity: `users`, `roles`, `bank`, `area-pelayanan`, `unit-pelayanan`, `mitra`, `account-officer`. Ditolak 403 bila role tidak boleh membuka halamannya.
- `POST /api/users` `{username, nama, role, password}`, `PUT /api/users/{username}` `{nama, role, password?}`, `DELETE /api/users/{username}` — khusus Administrator.
- `PUT /api/master/bank/{kode}` — ubah bank (khusus Administrator).
- `GET /api/simulasi/bank`, `POST /api/simulasi/hitung` — Simulasi Pinjaman (role dengan akses Pelayanan).
- `POST /api/master/{entity}` dan `DELETE /api/master/{entity}/{kode}` untuk `bank`, `area-pelayanan`, `unit-pelayanan`, `mitra`, `account-officer` — khusus Administrator. Data yang masih dipakai (mis. bank yang dipakai area) tidak bisa dihapus.

## Kode otomatis

Kode tidak diisi manual; server membuatnya saat data ditambah (auto increment,
nomor yang sudah dihapus tidak dipakai ulang):

- User: awalan sesuai role, mis. `ADM-001` (Administrator), `KEU-001` (Keuangan), `AO-001` (Account Officer), `MGR-`, `SDM-`, `OPS-`. Ganti role = kode baru.
- Bank `BNK-004`, Area `AR-05`, Unit `UP-0402`, Mitra `MT-005`, Account Officer `AO-010` (melanjutkan nomor terbesar data contoh).

## Daftar Bank

Satu baris = satu bank (kode `BNK-001`, dst.). Tiap bank memilih produk yang
tersedia (checklist Reguler, Platinum, Plus, Yatim) dan mengatur sendiri batas
usia serta maksimum tenor per produk (tabel `bank_produk`). Batas awal saat
produk dicentang:

| Produk | Usia masuk minimal | Usia lunas maksimal |
|---|---|---|
| Reguler | 40 | 75 |
| Platinum | 70 | 85 |
| Plus | 80 | 85 |
| Yatim | 10 | 17 |

Pengajuan termasuk produk bila usia masuk ≥ batas usia masuk dan usia lunas ≤
batas usia lunas produk itu (`master.CocokProduk`, untuk fitur pengajuan nanti).
Persentase ditulis dalam % (mis. `2,5`), nominal dalam rupiah tanpa desimal.
BOP bank **tidak boleh lebih dari 7%**. Deviasi BOP, Extra BOP, dan Total BOP tidak ada di data bank; semuanya diisi per pengajuan di Simulasi Pinjaman (kolom lama di database dibiarkan, tidak dipakai).
Kantor bayar dipilih lewat checklist (POS, MANTAP, BTN, BRI; boleh lebih dari satu).
Kolom Limit (rupiah) tampil di Simulasi Pinjaman sebagai "Nama Bank | Limit".
Admin bisa menambah, **mengubah**, dan menghapus bank. Area Pelayanan terhubung ke Bank.

## Profil Saya

Setiap user bisa mengubah nama dan kata sandinya sendiri (username dan role hanya
bisa diubah Administrator). Foto profil diunggah di menu Profil Saya lalu tampil di
samping "Koperasi Cempaka" di sidebar. Foto dipotong persegi dan diperkecil di
browser (256 px, JPEG), dan server menolak data di atas 300 KB.

API: `PUT /api/profile` (nama, password), `GET|PUT|DELETE /api/profile/foto`.

## SDM › Data Karyawan

Tabel karyawan (kode KRY-001, dst., tidak dipakai ulang): nama, NIP, jabatan, unit
pelayanan (pilihan dari Daftar Unit Pelayanan), tanggal masuk, telepon, status
(Aktif, Nonaktif, Cuti). Isian ini adalah usulan awal dan bisa diubah tim pusat.

## Pelayanan › Simulasi Pinjaman

Untuk role Admin Bisnis (dan Administrator). Form berisi data pensiunan dan
pembiayaan; sumber dana diambil dari Daftar Bank, kantor bayar mengikuti pilihan
bank tersebut. Hasil: usia masuk/lunas, produk yang cocok, peringatan (tenor >
maks tenor produk, plafon > maks plafon/limit), dan rincian
tampilan "Informasi Pembiayaan". Jenis pinjaman: SK, Non SK, Non SK FAS 2.

- Angsuran = `-PMT(21%/12; Tenor; Plafon)`, Sisa gaji = gaji bersih − angsuran.
- Biaya potongan: Administrasi, Provisi (+ Provisi ASABRI untuk Asabri), Biaya
  Asuransi, Kop + Tab (simpanan + keanggotaan),
  serta pembukaan rekening/tatalaksana/flagging/mutasi bila diisi di bank.
- Terima bersih = plafon − jumlah biaya potongan − (potongan di muka × angsuran) − Extra BOP − pelunasan take over.
- Biaya asuransi = (asuransi bank + 3% bila pensiunan Janda/Yatim/Duda + 2% bila
  usia lunas di atas 85 tahun) × plafon.
- Deviasi BOP dipilih dari 0%, 1%, atau 2%.
- Hasil tampil di samping form (di bawah form pada layar sempit) dan tidak hilang
  saat form diubah; muncul catatan untuk menghitung ulang.
- Total BOP = BOP bank − Deviasi BOP (isian) + (Extra BOP ÷ plafon × 100%), **ditolak bila lebih dari 7%** atau kurang dari 0.
- Extra BOP dan pelunasan take over memotong terima bersih. Hasil belum disimpan.

Semua nominal rupiah tampil dengan format akuntansi (`Rp 1.500.000`, nol `Rp -`,
minus `(Rp 1.500.000)`) dan input rupiah otomatis diberi titik ribuan saat diketik.

## Role dan hak akses

Role dan menu yang boleh dibuka diatur di `backend/internal/auth/roles.go`
(kunci `menu/submenu` sesuai `frontend/src/menu.js`, mis. `keuangan/*`).
Sidebar hanya menampilkan menu yang boleh dibuka, dan backend menolak API di luar haknya.

| Role | Akses |
|---|---|
| ADMIN | Semua menu + tambah/ubah/hapus user dan data master |
| KEUANGAN | Profil Saya, Dashboard Keuangan, semua submenu Keuangan |
| ADMIN_BISNIS | Profil Saya, semua submenu Pelayanan (Simulasi Pinjaman) |
| ADMIN_SDM | Profil Saya, Daftar Unit Pelayanan (hanya baca, untuk memilih unit), semua submenu SDM; boleh menambah/mengubah/menghapus data karyawan |
| MANAJER (usulan) | Profil Saya, semua dashboard, Keuangan, SDM, Pembiayaan, Operasional (hanya lihat) |
| SDM / AO / OPERASIONAL (usulan) | Profil Saya, dashboard bidangnya, semua submenu bidangnya |

**Penting:** tanpa `DATABASE_URL`, user dan data master disimpan di memori dan
hilang saat server dimulai ulang. Isi `DATABASE_URL` agar tersimpan permanen.

## Mengubah menu

Semua menu dan submenu ada di `frontend/src/menu.js`. Submenu bertanda
`tebakan: true` masih usulan (tampil dengan label "usulan") dan perlu dikonfirmasi.
Submenu dengan `table` menampilkan tabel; kolomnya diatur di `frontend/src/tables.js`.

## Belum ada (langkah berikutnya)

- Ubah data master (sekarang baru tambah/hapus).
- Isi halaman tiap submenu.

## Tes

```bash
cd backend && go test -p 1 ./...
```
=======
# Test-Apps
>>>>>>> de670432e986e8b90d50e38abc1d8b23c222da62
