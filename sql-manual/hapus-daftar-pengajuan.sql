-- JANGAN DIJALANKAN OTOMATIS. Dijalankan manual oleh Mich setelah konfirmasi.
--
-- Menghapus SEMUA baris di tabel pengajuan (Daftar Pengajuan lama).
-- Tabel lain (bank, karyawan, dll) tidak disentuh.
-- Nomor kode (PGJ-xxxx) tidak dipakai ulang, sesuai aturan kode otomatis.
-- Berkas PDF/MP4 di folder berkas-pengajuan tidak ikut terhapus; hapus manual bila perlu.
--
-- Cara pakai di psql (PowerShell):
--   psql "postgres://USER:PASSWORD@localhost:5432/koperasi_cbd" -f sql-manual\hapus-daftar-pengajuan.sql

BEGIN;

SELECT count(*) AS jumlah_sebelum FROM pengajuan;

DELETE FROM pengajuan;

SELECT count(*) AS jumlah_sesudah FROM pengajuan;

-- Secara bawaan transaksi DIBATALKAN (aman). Ganti ROLLBACK menjadi COMMIT
-- hanya setelah hasil jumlah_sebelum sudah dicek dan Mich setuju.
ROLLBACK;
