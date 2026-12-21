// Form Verifikasi Kesesuaian KTP vs Dukcapil (tombol Extract PDF di Daftar Verifikasi).
// Dibuat di browser: isi HTML dicetak lewat dialog cetak, pilih "Simpan sebagai PDF". Tidak ada data yang dikirim ke layanan luar.

const esc = (v) => String(v ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c])
const teks = (v) => (String(v ?? '').trim() ? esc(String(v).trim()) : '–')

// Tanggal lahir dari data (YYYY-MM-DD) ditampilkan dd-mm-yyyy.
const tglDmy = (v) => {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(v ?? ''))
  return m ? `${m[3]}-${m[2]}-${m[1]}` : String(v ?? '')
}

// Parameter dan data sistem, dengan urutan sesuai formulir.
const baris = (row) => [
  ['NIK', row.nik_ktp],
  ['Nama Lengkap', row.nama_ktp],
  ['Tempat Lahir', row.tempat_lahir_ktp],
  ['Tanggal Lahir', tglDmy(row.tanggal_lahir_ktp)],
  ['Jenis Kelamin', row.jenis_kelamin],
  ['Jenis Pekerjaan', 'PENSIUNAN'], // semua pengajuan adalah pensiunan
  ['Status Perkawinan', row.status_perkawinan],
]

const htmlFormKtp = (row, judul) => {
  const isi = baris(row).map(([label, nilai], i) => (
    `<tr><td class="c">${i + 1}</td><td>${esc(label)}</td><td>${teks(nilai)}</td><td class="kotak">&#9744;</td><td class="kotak">&#9744;</td></tr>`
  )).join('')
  return `<!doctype html><html lang="id"><head><meta charset="utf-8"><title>${esc(judul)}</title><style>
@page { size: A4; margin: 14mm; }
html, body { margin: 0; padding: 0; background: #fff; color: #000; }
body { font-family: Arial, Helvetica, sans-serif; font-size: 11pt; }
h1 { text-align: center; color: #1f3864; font-size: 16pt; margin: 0 0 14px; }
table { width: 100%; border-collapse: collapse; font-size: 10pt; }
th, td { border: 1px solid #bfbfbf; padding: 7px 8px; text-align: left; vertical-align: middle; }
thead th { background: #1f3864; color: #fff; text-align: center; font-weight: 700; }
td.c { text-align: center; }
td.kotak { text-align: center; font-size: 13pt; }
.bagian { margin-top: 18px; background: #1f3864; color: #fff; font-weight: 700; font-size: 10pt; padding: 6px 8px; }
.kotak-besar { display: flex; border: 1px solid #bfbfbf; height: 230px; }
.kotak-besar div { flex: 1; position: relative; }
.catatan-label { position: absolute; top: 6px; left: 8px; font-weight: 700; font-size: 10pt; }
.watermark { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; color: #c8c8c8; font-size: 28pt; font-weight: 700; }
.kotak-besar div:first-child { border-right: 1px solid #bfbfbf; }
</style></head><body>
<h1>FORM VERIFIKASI KESESUAIAN KTP vs DUKCAPIL</h1>
<table>
<thead><tr><th style="width:8%">No</th><th style="width:24%">Parameter (sesuai KTP)</th><th>Data Sistem</th><th style="width:12%">Sesuai</th><th style="width:12%">Tidak</th></tr></thead>
<tbody>${isi}</tbody>
</table>
<div class="bagian">KETERANGAN / CATATAN &amp; LAMPIRAN BUKTI SCREENSHOT</div>
<div class="kotak-besar"><div><span class="catatan-label">Catatan:</span></div><div><span class="watermark">Foto</span></div></div>
</body></html>`
}

// Membuka dialog cetak browser untuk form ini. Data hanya dipakai di halaman ini.
export function cetakFormKtp(row) {
  const judul = `Form Verifikasi KTP ${row.nopen || ''} ${row.nama_ktp || ''}`.trim()
  const frame = document.createElement('iframe')
  frame.title = 'Cetak form verifikasi KTP'
  frame.setAttribute('aria-hidden', 'true')
  frame.style.cssText = 'position:fixed;left:-10000px;top:0;width:900px;height:1200px;border:0'
  document.body.appendChild(frame)
  const win = frame.contentWindow
  win.document.open()
  win.document.write(htmlFormKtp(row, judul))
  win.document.close()
  win.addEventListener('afterprint', () => frame.remove())
  const mulai = () => {
    win.focus()
    win.print()
  }
  if (win.document.readyState === 'complete') setTimeout(mulai, 200)
  else win.addEventListener('load', () => setTimeout(mulai, 200))
}
