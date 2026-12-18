# Aplikasi Koperasi Cempaka Bahtera Digdaya (Tim Pusat)

Aplikasi web internal untuk tim pusat koperasi: login wajib, sidebar menu
sesuai role, data master Profile, dan Pelayanan › Simulasi Pinjaman.
Detail menjalankan, API, role, dan aturan bisnis ada di `README.md`.

## Bahasa

- Jawab dan tulis dalam **bahasa Indonesia**: penjelasan, komentar kode,
  pesan commit, dokumentasi, dan semua teks UI.
- Istilah teknis, nama API, perintah, dan pesan error tetap apa adanya.
- Aturan copywriting berbahasa Inggris dari skill (Title Case gaya Chicago,
  tanda kutip melengkung, "second person", dsb.) **tidak berlaku** untuk teks
  UI kita. Pakai ejaan Indonesia baku dengan huruf kapital di awal kalimat.

## Lingkungan

- Pengembang memakai **Windows + PowerShell**. Tulis contoh perintah untuk
  PowerShell (`$env:NAMA="..."`, `.\koperasi.exe`, path `backend\.env`).
- Kode dikerjakan langsung di folder `Downloads\apps-koperasi-cbd`.
- Jangan membaca, menampilkan, atau mengubah `backend\.env` (berisi kata sandi).
  Contoh pengaturan ada di `backend\.env.example`.

## Stack

- Backend: Go (`backend/`), stdlib `net/http` + bcrypt, sesi cookie HMAC,
  PostgreSQL lewat pgx v5 bila `DATABASE_URL` diisi (kalau kosong: memori).
  Skema di `backend/internal/db/schema.sql`, migrasi otomatis dan **tidak
  boleh merusak data lama** (pakai `ALTER ... ADD COLUMN IF NOT EXISTS`, bukan DROP).
- Frontend: React 19 + Vite + React Router (`frontend/`), **CSS biasa** di
  `frontend/src/index.css` dengan variabel `--green`, `--border`, dst.
  Tidak memakai Tailwind dan tidak ada library animasi.
- Jangan menambah dependensi npm atau Go baru tanpa persetujuan.

## Aturan tampilan

- Semua nominal rupiah memakai format akuntansi dari `formatRupiah` /
  `components/Rupiah.jsx` (`Rp 1.500.000`, nol `Rp -`, minus `(Rp 1.500.000)`).
  Input rupiah memakai `components/RupiahInput.jsx` (titik ribuan otomatis).
  Jangan membuat format angka sendiri.
- Angka dan tanggal lain memakai locale `id-ID` (`toLocaleString('id-ID')`).
- Aksi hapus selalu lewat konfirmasi (`components/ConfirmDelete.jsx`).
- Gaya visual (desain 2026-12-15): tenang dan padat untuk aplikasi keuangan.
  Pakai token di `:root` `index.css` (warna `--green*`, `--danger*`, `--warn-*`,
  `--radius*`, durasi `--dur-*`); jangan menulis warna hex baru di komponen.
  Ikon menu memakai `components/Icon.jsx` (SVG inline), bukan emoji.
  Hindari pola "AI slop": gradien dekoratif, bayangan tebal, kartu berwarna-warni,
  emoji sebagai ikon, teks pemasaran, dan animasi hiasan.
- Modal lewat `components/Modal.jsx` (fokus masuk ke isian pertama, Tab berputar
  di dalam, Escape menutup, fokus kembali ke tombol pemicu).
- Hak akses menu diatur di `backend/internal/auth/roles.go` dan
  `frontend/src/menu.js`; backend tetap harus menolak API di luar hak role.

## Tes

```powershell
cd backend
$env:TEST_DATABASE_URL="postgres://postgres:PASSWORD@localhost:5432/koperasi_test?sslmode=disable"
go test -p 1 ./...
```

Frontend: `cd frontend; npm run lint; npm run build`.

## Agent skills

Skill proyek ada di `.agents/skills` (di-link dari `.claude/skills`):

- `web-design-guidelines`: review UI. Ikuti bagian "Penyesuaian proyek" di skill itu.
- `micro-interactions`: animasi dan umpan balik interaksi, khusus web
  keuangan internal (CSS saja, halus, singkat).
- `caveman`: tidak dipakai di proyek ini.
- **superpowers** (obra/superpowers v7.1.0, MIT, disalin apa adanya ke
  `.agents/skills`, di-link ke `.claude/skills` lewat `link-skills.ps1`): `using-superpowers`, `brainstorming`,
  `writing-plans`, `executing-plans`, `subagent-driven-development`,
  `dispatching-parallel-agents`, `test-driven-development`,
  `systematic-debugging`, `verification-before-completion`,
  `requesting-code-review`, `receiving-code-review`,
  `finishing-a-development-branch`, `using-git-worktrees`, `writing-skills`.
- **ponytail** (DietrichGebert/ponytail v5.4.0, MIT, disalin apa adanya ke
  `.agents/skills`): `ponytail`, `ponytail-review`, `ponytail-audit`,
  `ponytail-debt`, `ponytail-help`. Tidak dipasang: hook/band/ledger plugin,
  `ponytail-gain`, dan `ponytail-task-to-pr` (butuh GitHub PR).

Catatan: `web-design-guidelines` dan `micro-interactions` sudah diubah untuk
proyek ini. Menjalankan `skills update` akan menimpanya dengan versi asli.

### Penyesuaian superpowers untuk proyek ini

Aturan di bawah ini adalah instruksi pengguna, jadi mengalahkan isi skill
superpowers bila bertentangan.

- **Bahasa:** semua percakapan, pertanyaan brainstorming, spec, rencana,
  dan laporan review ditulis dalam bahasa Indonesia, walaupun skill-nya
  berbahasa Inggris.
- **Ukuran tugas:** perbaikan kecil (ganti label, satu validasi, satu kolom)
  tidak perlu brainstorming/spec/rencana lengkap. Cukup jelaskan rencana
  dalam 1–3 kalimat lalu kerjakan. Alur lengkap untuk fitur baru atau
  perubahan aturan bisnis (rumus simulasi, hak akses, skema database).
- **Aturan bisnis ditanyakan, bukan ditebak:** rumus angsuran, biaya,
  batas usia/tenor/BOP, dan hak akses role selalu dikonfirmasi ke Mich.
- **Lokasi dokumen:** spec di `docs/superpowers/specs/`, rencana di
  `docs/superpowers/plans/` (nama file `YYYY-MM-DD-topik.md`).
- **Git:** folder ini belum tentu repo git (riwayat dikirim lewat
  `riwayat-git.bundle`). Jangan membuat worktree, branch, commit, push, atau
  PR kecuali Mich memintanya. Lewati langkah git di `brainstorming`,
  `using-git-worktrees`, dan `finishing-a-development-branch`; cukup
  laporkan file yang berubah.
- **TDD:** logika Go yang tidak sepele (cabang, perhitungan uang, validasi,
  hak akses, penulisan data) wajib tes dulu (`go test -p 1 ./...`,
  PostgreSQL tes lewat `TEST_DATABASE_URL`). Perubahan sepele tidak perlu tes.
  Frontend belum punya test runner; jangan memasang Vitest/Jest tanpa persetujuan. Verifikasi frontend dengan
  `npm run lint` dan `npm run build`.
- **Verifikasi:** sebelum menyatakan selesai, tunjukkan output perintah tes,
  lint, atau build yang benar-benar dijalankan.
- **Windows:** skrip `.sh` dan skrip tanpa ekstensi di skill superpowers
  butuh Git Bash. Bila tidak ada, ikuti langkah manualnya. Visual companion
  di `brainstorming` (server Node lokal) hanya dipakai bila Mich setuju.
- **Subagent:** `subagent-driven-development` dan
  `dispatching-parallel-agents` boros token; pakai hanya untuk rencana besar
  dan setelah Mich memilih cara eksekusi itu.

### Penyesuaian ponytail untuk proyek ini

- **Pembagian peran:** superpowers mengatur *proses* (brainstorming dan
  rencana untuk fitur besar, debugging sistematis, verifikasi). ponytail
  mengatur *ukuran solusi*: perubahan terkecil yang lengkap, pakai yang sudah
  ada di kode, lalu stdlib Go / React, baru dependensi yang sudah terpasang.
  Level bawaan `full`.
- **Komponen yang sudah ada dipakai dulu:** `formatRupiah`, `Rupiah.jsx`,
  `RupiahInput.jsx`, `ConfirmDelete.jsx`, `DataTable.jsx`, `RecordForm.jsx`,
  `tables.js` (FORMS), `roles.go`, dan store master yang ada.
- **Tidak boleh dipangkas** (tambahan dari aturan "never cut" ponytail):
  validasi di backend untuk semua input, batas Total BOP 7%, batas
  usia/tenor/plafon/limit, cek hak akses role di API, migrasi skema yang
  tidak merusak data, dan format Rupiah.
- **Bahasa:** penutup jawaban ponytail ("yang dilewati / risiko") dan laporan
  `ponytail-review` / `ponytail-audit` ditulis dalam bahasa Indonesia
  sederhana. Label: **Wajib diperbaiki**, **Sebaiknya diperbaiki**,
  **Opsional**; tiap temuan berisi *Apa ini*, *Masalah*, *Perbaikan*,
  *Kalau dibiarkan*; akhiri dengan `Putusan:`, `Hemat:`, `Tidak dicek:`.
  Beban yang diasumsikan: puluhan staf kantor pusat, satu server.
- **Komentar `shortcut:`** tetap memakai kata kunci `shortcut:` agar terbaca
  `ponytail-debt`, isinya bahasa Indonesia:
  `// shortcut: <batasnya>, <kapan perlu ditingkatkan>`.
- **Review:** permintaan "review" biasa memakai `ponytail-review`.
  `requesting-code-review` (superpowers) dipakai di akhir eksekusi rencana.
- Bagian "Band", konfigurasi `~/.config/ponytail`, dan update lewat `/plugin`
  di `ponytail-help` tidak berlaku, karena yang dipasang hanya skill-nya.
