# Catatan migrasi: kunci akses "pembiayaan" menjadi "bank"

Status: **belum dijalankan**. Tidak ada perubahan di database. File SQL: `migrasi\migrasi-pembiayaan-ke-bank.sql`.

## 1. Tabel yang menyimpan kunci akses

| Tabel | Isi | Kolom kunci |
|---|---|---|
| `role_akses` | Hak akses role yang diubah Administrator. Role bawaan tanpa baris memakai daftar di `roles.go`. | `akses TEXT[]` |
| `user_akses` | Hak akses khusus per user (Daftar User > Hak akses). | `akses TEXT[]` |
| `role_kustom` | Role buatan. Kolom `akses` berisi salinan awal. | `akses TEXT[]` |

`user_izin` hanya berisi kunci izin (mis. `verifikasi-setujui`, `komite-setujui`), tidak ada kunci `pembiayaan`, jadi tidak diubah.

Aturan UPDATE di SQL:
- `pembiayaan` menjadi `bank`.
- `pembiayaan/xxx` menjadi `bank/xxx`, termasuk `pembiayaan/*`.
- `dashboard/dashboard-pembiayaan` tidak diubah. Itu kunci dashboard, bukan menu Bank.

## 2. Jumlah baris yang terdampak

Saya tidak bisa menjalankan SELECT ke database dari thread ini. Bagian (1) di file SQL menghitung jumlahnya, dan hasilnya perlu dicatat di sini setelah dicek:
- role_akses: ___ baris
- user_akses: ___ baris
- role_kustom: ___ baris

## 3. Perubahan kode yang harus ikut

| File | Yang berubah |
|---|---|
| `backend/internal/auth/roles.go` | baris 79 (MANAJER), 94 (AO; hanya `pembiayaan/*`, `dashboard/dashboard-pembiayaan` tetap), 132 dan 137 (USER_BANK dan ADMIN_BANK, `pembiayaan/daftar-slik`) |
| `backend/internal/master/approval.go` | baris 14, `halamanDaftarApproval` |
| `backend/internal/master/berkas.go` | baris 140, `halamanDaftarSlik` |
| `frontend/src/menu.js` | baris 66, `key: 'pembiayaan'` menjadi `'bank'`. `icon: 'pembiayaan'` boleh tetap, label tetap "Bank". |

Tidak ada kunci `pembiayaan` di `izin_user.go`, `akses_user.go`, `akses_ubah.go`, `role_kustom.go`, atau di file test. Halaman frontend memakai `menu.key` untuk alamat, jadi alamat berubah dari `/pembiayaan/...` menjadi `/bank/...`.

## 4. Urutan pemasangan (sekali waktu)

Kode dan database harus berganti bersamaan. Kalau database diubah lebih dulu, akses lama di kode belum mengenali `bank`. Kalau kode diganti lebih dulu, akses yang tersimpan di database masih memakai `pembiayaan` dan tidak cocok.

1. Cadangkan tabel: `pg_dump -t role_akses -t user_akses -t role_kustom koperasi_cbd > cadangan-akses.sql`.
2. Jalankan bagian (1) SELECT dan catat jumlah baris.
3. Jalankan bagian (2) di psql. Cek hasil "sisa" harus 0, lalu `COMMIT`. Untuk uji coba, ganti dengan `ROLLBACK`.
4. Push kode, lalu restart backend.
   **Restart backend diperlukan** (setelah database diubah).
5. Build dan deploy frontend (menu.js berubah).

## 5. Verifikasi setelah pemasangan

1. Restart backend, lalu buka Daftar User. Hak akses untuk role MANAJER, AO, USER_BANK, dan ADMIN_BANK harus tampil dengan submenu Bank (berkas `bank/*`).
2. Login dengan satu akun dari tiap role: ADM, MGR, AO, USER_BANK, ADMIN_BANK, dan role buatan bila ada. Sidebar harus menampilkan menu Bank hanya untuk role yang berhak.
3. Buka `/bank/daftar-slik` dan `/bank/daftar-approval`. Alamat lama `/pembiayaan/...` akan menampilkan halaman tidak ditemukan.
4. Cek satu user yang punya hak khusus (user_akses): aksesnya harus tetap sama setelah migrasi.

## 6. Risiko

- Bookmark ke alamat `/pembiayaan/...` berhenti bekerja.
- Bila kode dipasang tanpa migrasi, user dengan hak khusus kehilangan menu Bank sampai migrasi dijalankan.
- Bila migrasi dijalankan tanpa kode baru, menu Bank tidak tampil untuk siapa pun kecuali ADM.
