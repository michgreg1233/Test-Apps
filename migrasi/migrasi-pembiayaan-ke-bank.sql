-- Migrasi kunci akses: "pembiayaan" menjadi "bank" (menu Bank).
-- Database: koperasi_cbd (PostgreSQL).
--
-- JANGAN dijalankan sebelum kode baru siap dipasang (roles.go, menu.js, approval.go, berkas.go).
-- Jalankan dalam satu waktu dengan pemasangan kode baru. Lihat catatan-pembiayaan-ke-bank.md.
-- Untuk uji coba tanpa mengubah data: ganti COMMIT di akhir dengan ROLLBACK.
--
-- Hanya tiga tabel yang menyimpan kunci menu/submenu (kolom TEXT[]):
--   role_akses   : hak akses role yang diubah Administrator (kode role bawaan, mis. MANAJER, AO)
--   user_akses   : hak akses khusus per user (Daftar User > Hak akses)
--   role_kustom  : role buatan (kolom akses, salinan awal)
-- user_izin hanya berisi kunci izin (mis. verifikasi-setujui), tidak ada kunci pembiayaan, jadi tidak diubah.

-- ==========================================================
-- (1) LIHAT DULU baris yang terdampak. Tidak mengubah apa pun.
-- ==========================================================

SELECT 'role_akses' AS tabel, kode AS pemilik, akses
FROM role_akses
WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%');

SELECT 'user_akses' AS tabel, username AS pemilik, akses
FROM user_akses
WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%');

SELECT 'role_kustom' AS tabel, kode AS pemilik, akses
FROM role_kustom
WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%');

-- Jumlah baris per tabel (dipakai untuk mencocokkan setelah migrasi).
SELECT
  (SELECT count(*) FROM role_akses  WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%')) AS role_akses,
  (SELECT count(*) FROM user_akses  WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%')) AS user_akses,
  (SELECT count(*) FROM role_kustom WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%')) AS role_kustom;

-- ==========================================================
-- (2) MIGRASI. Satu transaksi.
--     "pembiayaan"        -> "bank"
--     "pembiayaan/xxx"    -> "bank/xxx"  (termasuk "pembiayaan/*" -> "bank/*")
--     kunci lain (mis. "dashboard/dashboard-pembiayaan") tidak diubah.
-- ==========================================================

BEGIN;

UPDATE role_akses SET akses = ARRAY(
    SELECT CASE
             WHEN a = 'pembiayaan' THEN 'bank'
             WHEN a LIKE 'pembiayaan/%' THEN 'bank/' || substr(a, 12)
             ELSE a
           END
    FROM unnest(akses) WITH ORDINALITY AS t(a, n)
    ORDER BY n
)
WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%');

UPDATE user_akses SET akses = ARRAY(
    SELECT CASE
             WHEN a = 'pembiayaan' THEN 'bank'
             WHEN a LIKE 'pembiayaan/%' THEN 'bank/' || substr(a, 12)
             ELSE a
           END
    FROM unnest(akses) WITH ORDINALITY AS t(a, n)
    ORDER BY n
)
WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%');

UPDATE role_kustom SET akses = ARRAY(
    SELECT CASE
             WHEN a = 'pembiayaan' THEN 'bank'
             WHEN a LIKE 'pembiayaan/%' THEN 'bank/' || substr(a, 12)
             ELSE a
           END
    FROM unnest(akses) WITH ORDINALITY AS t(a, n)
    ORDER BY n
)
WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%');

-- Cek: harus 0 baris untuk semua tabel sebelum COMMIT.
SELECT
  (SELECT count(*) FROM role_akses  WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%')) AS sisa_role_akses,
  (SELECT count(*) FROM user_akses  WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%')) AS sisa_user_akses,
  (SELECT count(*) FROM role_kustom WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'pembiayaan' OR x LIKE 'pembiayaan/%')) AS sisa_role_kustom;

COMMIT;
-- Bila ada yang tidak sesuai, jalankan ROLLBACK; sebagai pengganti COMMIT.

-- ==========================================================
-- (3) BALIK (ROLLBACK) setelah COMMIT, bila perlu.
--     Tidak ada menu lama yang berawalan "bank/" sebelum migrasi, jadi pembalikan ini aman.
--     Jalankan dalam satu transaksi, lalu pasang lagi kode lama.
-- ==========================================================
-- BEGIN;
-- UPDATE role_akses  SET akses = ARRAY(SELECT CASE WHEN a = 'bank' THEN 'pembiayaan' WHEN a LIKE 'bank/%' THEN 'pembiayaan/' || substr(a, 6) ELSE a END FROM unnest(akses) WITH ORDINALITY AS t(a, n) ORDER BY n) WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'bank' OR x LIKE 'bank/%');
-- UPDATE user_akses  SET akses = ARRAY(SELECT CASE WHEN a = 'bank' THEN 'pembiayaan' WHEN a LIKE 'bank/%' THEN 'pembiayaan/' || substr(a, 6) ELSE a END FROM unnest(akses) WITH ORDINALITY AS t(a, n) ORDER BY n) WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'bank' OR x LIKE 'bank/%');
-- UPDATE role_kustom SET akses = ARRAY(SELECT CASE WHEN a = 'bank' THEN 'pembiayaan' WHEN a LIKE 'bank/%' THEN 'pembiayaan/' || substr(a, 6) ELSE a END FROM unnest(akses) WITH ORDINALITY AS t(a, n) ORDER BY n) WHERE EXISTS (SELECT 1 FROM unnest(akses) x WHERE x = 'bank' OR x LIKE 'bank/%');
-- COMMIT;
