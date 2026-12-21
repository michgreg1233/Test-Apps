// Memorandum Analisa dan Usulan Kredit (tombol Cetak MAUK di Daftar Approval).
// Sementara: tata letak mengikuti contoh MAUK dari Mich. Dibuat di browser: isi HTML dicetak lewat dialog cetak,
// pilih "Simpan sebagai PDF". Tidak ada data yang dikirim ke layanan luar.
// Isian yang belum tersimpan di pengajuan ditampilkan "–" (lihat catatan di pesan balasan).

const esc = (v) => String(v ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c])
const teks = (v) => (String(v ?? '').trim() ? esc(String(v).trim()) : '–')
const rp = (v) => (v === '' || v === null || v === undefined || Number.isNaN(Number(v)) ? '–' : `Rp. ${Number(v).toLocaleString('id-ID')}`)
// Persen dari kolom sim_ (suku bunga %/tahun), mis. "21" → "21%"; kosong → '' (tampil "–").
const persen = (v) => (String(v ?? '').trim() === '' || Number.isNaN(Number(v)) ? '' : `${String(Number(v)).replace('.', ',')}%`)
// Rincian potongan dari sim_potongan (JSON: nama, dasar, jumlah). nama dicocokkan huruf kecil; jumlah dijumlahkan.
// Tidak ada baris yang cocok → '' (tampil "–").
const potongan = (r, ...nama) => {
  let daftar = []
  try {
    daftar = JSON.parse(r.sim_potongan || '[]')
  } catch {
    daftar = []
  }
  const cocok = (Array.isArray(daftar) ? daftar : []).filter((p) => nama.includes(String(p?.nama ?? '').trim().toLowerCase()))
  if (!cocok.length) return ''
  return rp(cocok.reduce((s, p) => s + Number(p.jumlah || 0), 0))
}

// Tanggal (YYYY-MM-DD) ditampilkan dd-mm-yyyy.
const tglDmy = (v) => {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(v ?? ''))
  return m ? `${m[3]}-${m[2]}-${m[1]}` : String(v ?? '')
}

// Alamat KTP dari beberapa kolom, digabung dengan koma.
const alamatKtp = (r) => {
  const rtrw = [r.rt_ktp && `RT ${r.rt_ktp}`, r.rw_ktp && `RW ${r.rw_ktp}`].filter(Boolean).join(' / ')
  return [r.alamat_ktp, rtrw, r.kelurahan_ktp && `Kel. ${r.kelurahan_ktp}`, r.kecamatan_ktp && `Kec. ${r.kecamatan_ktp}`,
    r.kabupaten_kota_ktp, r.provinsi_ktp, r.kode_pos_ktp].filter((x) => String(x ?? '').trim()).join(', ')
}

const htmlMemo = (r) => {
  const tujuan = r.tujuan_penggunaan ? esc(r.tujuan_penggunaan) : '–'
  const kolomKiri = [
    ['NAMA', r.nama_ktp],
    ['TEMPAT, TGL. LAHIR', [r.tempat_lahir_ktp, tglDmy(r.tanggal_lahir_ktp)].filter(Boolean).join(', ')],
    ['STATUS PERKAWINAN', r.status_perkawinan],
    ['NO. KTP', r.nik_ktp],
    ['NO. NPWP', r.npwp],
    ['ALAMAT KTP', alamatKtp(r)],
    ['ALAMAT DOMISILI', alamatKtp(r)], // alamat tempat tinggal sama dengan alamat KTP (Mich, 2026-12-21)
    ['NM. IBU KANDUNG', r.nama_ibu_kandung],
    ['NO. TLP / HP', r.no_tlp],
  ].map(([l, v]) => `<tr><td class="l">${esc(l)}</td><td>: ${teks(v)}</td></tr>`).join('')
  const kolomKanan = [
    ['NAMA PASANGAN', r.nama_pasangan],
    ['TEMPAT, TGL. LAHIR', [r.tempat_lahir_pasangan, tglDmy(r.tanggal_lahir_pasangan)].filter(Boolean).join(', ')],
    ['STATUS PERKAWINAN', r.status_perkawinan],
    ['NO. KTP PASANGAN', r.nik_pasangan],
    ['ALAMAT KTP', alamatKtp(r)],
  ].map(([l, v]) => `<tr><td class="l">${esc(l)}</td><td>: ${teks(v)}</td></tr>`).join('')
  const usulan = [
    ['Tanggal Input', tglDmy(r.tanggal_input)],
    ['Fasilitas', r.jenis_pinjaman],
    ['Jenis', r.jenis_akad],
    ['Jangka Waktu', r.tenor ? `${r.tenor} Bulan` : ''],
    ['Plafon', r.plafon === '' || r.plafon == null ? '' : Number(r.plafon).toLocaleString('id-ID')],
    ['Bunga', persen(r.sim_suku_bunga)],
  ].map(([l, v]) => `<tr><td class="l">${esc(l)}</td><td>: ${teks(v)}</td></tr>`).join('')
  const usulanKanan = [
    ['Biaya Admin', potongan(r, 'administrasi')],
    ['Biaya Provisi', potongan(r, 'provisi', 'provisi asabri')],
    ['Biaya Asuransi', potongan(r, 'asuransi')],
    ['KOP + TAB', potongan(r, 'kop + tab')],
    ['Angsuran Dimuka', rp(r.sim_angsuran_dimuka)],
    ['Nominal Take Over', rp(r.sim_pelunasan)],
    ['Terima Bersih', rp(r.terima_bersih)],
  ].map(([l, v]) => `<tr><td class="l">${esc(l)}</td><td>: ${v === '' ? '–' : esc(v)}</td></tr>`).join('')
  const pendapatan = [
    ['Pendapatan', rp(r.sim_gaji_bersih)],
    ['Angsuran Bank', rp(r.angsuran)],
    ['BAA', rp(r.sim_baa)],
    ['Angsuran Total', rp(r.sim_angsuran)],
  ].map(([l, v]) => `<tr><td class="l">${esc(l)}</td><td>: ${v === '' ? '–' : esc(v)}</td></tr>`).join('')
  const kotakSuara = `<table class="suara"><tr><th>Diusulkan</th><th>Direkomendasikan</th><th>Disetujui / Ditolak</th><th>Disetujui / Ditolak</th></tr>
<tr><td class="kotak-tinggi"></td><td class="kotak-tinggi"></td><td class="kotak-tinggi"></td><td class="kotak-tinggi"></td></tr>
<tr><td class="kotak-kecil"></td><td class="kotak-kecil"></td><td class="kotak-kecil"></td><td class="kotak-kecil"></td></tr></table>`

  return `<!doctype html><html lang="id"><head><meta charset="utf-8"><title>MAUK ${esc(r.nopen || '')} ${esc(r.nama_ktp || '')}</title><style>
@page { size: A4; margin: 12mm; }
html, body { margin: 0; padding: 0; background: #fff; color: #000; }
body { font-family: Arial, Helvetica, sans-serif; font-size: 9.5pt; }
.judul { text-align: center; font-weight: 700; font-size: 11pt; }
.sub { text-align: center; font-weight: 700; font-size: 10pt; margin-top: 4px; }
.no { border-bottom: 1px solid #000; margin: 6px 0 8px; height: 14px; }
table { border-collapse: collapse; width: 100%; }
td { vertical-align: top; padding: 1px 4px; }
td.l { width: 34%; white-space: nowrap; }
.box { border: 1px solid #000; }
.box > table td { padding: 2px 6px; }
.dua { display: flex; border: 1px solid #000; border-top: 0; }
.dua > div { flex: 1; }
.dua > div:first-child { border-right: 1px solid #000; }
.judul-blok { font-weight: 700; text-align: center; padding: 4px 0 2px; }
.blok { border: 1px solid #000; border-top: 0; padding: 4px 6px; }
.suara { width: 100%; border: 1px solid #000; margin-top: 6px; }
.suara th, .suara td { border: 1px solid #000; text-align: center; font-size: 9pt; }
.suara .kotak-tinggi { height: 120px; }
.suara .kotak-kecil { height: 18px; }
</style></head><body>
<div class="judul">MEMORANDUN ANALISA DAN USULAN KREDIT</div>
<div class="sub">KREDIT BARU / TAMBAHAN / PERPANJANGAN / RESTRUKTUR</div>
<div class="no">No. ${teks(r.nopen)}</div>
<div class="box"><div class="dua" style="border-top:1px solid #000">
  <div><table>${kolomKiri}</table></div>
  <div><table>${kolomKanan}</table></div>
</div></div>
<div class="dua">
  <div><div class="judul-blok">PENDAPATAN/PENGELUARAN/BULAN</div><table>${pendapatan}</table>
    <div class="judul-blok" style="margin-top:6px">JAMINAN</div><table><tr><td class="l">No. SK Pensiun</td><td>: ${teks(r.nomor_skep)}</td></tr></table></div>
  <div><div class="judul-blok">TUJUAN PENGAJUAN PINJAMAN</div>
    <div style="padding:2px 6px">Pemohon mengajukan pinjaman sebesar ${rp(r.plafon)} yang dipergunakan untuk ${tujuan}</div>
    <div class="judul-blok" style="margin-top:6px">LATAR BELAKANG</div>
    <div style="padding:2px 6px">Pemohon adalah Pensiunan ${teks(r.kelompok_pensiun)} dengan data sbb :<br>
      No Pensiun : ${teks(r.nopen)}<br>No SK : ${teks(r.nomor_skep)}<br>Penerbit SK : ${teks(r.penerbit_skep)}</div>
  </div>
</div>
<div class="blok"><b>USULAN DAN REKOMENDASI</b><br>Mempertimbangkan hasil analisa dan data diatas maka kami mengusulkan kepada Komite Kredit untuk menyetujui Fasilitas kredit kepada calon debitur sebagai berikut :
<table style="margin-top:4px"><tr><td style="width:50%"><table>${usulan}</table></td><td><table>${usulanKanan}</table></td></tr></table>
${kotakSuara}
<div style="text-align:center;margin-top:6px">Kepada: Bagian Adm. Kredit<br>Mohon disiapkan pengikatan kredit ymk. pada tanggal:</div>
</div>
</body></html>`
}

// Membuka dialog cetak browser untuk MAUK ini. Data hanya dipakai di halaman ini.
// Baris dari Daftar Approval sudah membawa kolom MAUK (backend approval.go, kolomMAUK), jadi tidak ada
// pengambilan ulang dari daftar pengajuan (yang butuh akses halaman Pengajuan dan membuat field hilang).
export function cetakMemo(row) {
  const frame = document.createElement('iframe')
  frame.title = 'Cetak MAUK'
  frame.setAttribute('aria-hidden', 'true')
  frame.style.cssText = 'position:fixed;left:-10000px;top:0;width:900px;height:1200px;border:0'
  document.body.appendChild(frame)
  const win = frame.contentWindow
  win.document.open()
  win.document.write(htmlMemo(row))
  win.document.close()
  win.addEventListener('afterprint', () => frame.remove())
  const mulai = () => {
    win.focus()
    win.print()
  }
  if (win.document.readyState === 'complete') setTimeout(mulai, 200)
  else win.addEventListener('load', () => setTimeout(mulai, 200))
}
