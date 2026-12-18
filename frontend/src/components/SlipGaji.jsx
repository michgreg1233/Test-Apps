import { formatRupiah } from '../format.jsx'

const BULAN = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember']

// "2026-12" -> "Desember 2026"
const periodeTeks = (ym) => {
  if (!ym) return '–'
  const [y, m] = ym.split('-')
  return `${BULAN[Number(m) - 1]} ${y}`
}

// Tanggal hari ini, misalnya "17 Desember 2026". Dipakai untuk Tanggal Bayar saat slip dicetak.
const tanggalCetakTeks = () => new Date().toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })

// Baris yang belum ada datanya di sistem tampil "–" (lihat formatRupiah).
const kanan = (v) => <td className="slip-kanan">{formatRupiah(v, true)}</td>

// Potongan absensi (lebih dari 3 kali terlambat) dihitung di backend, sama dengan Periode Gaji.

// Slip gaji satu karyawan, susunan mengikuti contoh slip Koperasi Jasa Cempaka Bahtera Digdaya.
// Gaji dibagi dari total: pokok, tunjangan jabatan, makan, dan transport (dihitung backend).
// Tunjangan komunikasi belum ada nominalnya, jadi tampil "–" dan tidak ikut total.
// tambahan: baris Periode Gaji karyawan (bonus, lembur, potongan manual, potongan terlambat); null bila belum dimuat.
export default function SlipGaji({ row, periode, tambahan }) {
  const pendapatan = [
    ['Gaji Pokok', row.gaji_pokok],
    ['Tunj. Jabatan', row.tunj_jabatan],
    ['Tunj. Makan', row.tunj_makan],
    ['Tunj. Transport', row.tunj_transport],
    ['Tunj. Komunikasi', null],
    ['Lembur', tambahan?.lembur ?? null],
  ]
  const potongan = [
    ['BPJS Kesehatan', null],
    ['BPJS Ketenagakerjaan', null],
    ['PPh Pasal 21', null],
    ['Iuran Koperasi', null],
    ['Potongan Pinjaman', null],
    // Potongan lainnya dari Periode Gaji dijumlahkan ke baris ini, jadi tidak tampil sendiri di slip.
    ['Potongan Absensi', tambahan ? (tambahan.potongan_terlambat ?? 0) + (tambahan.potongan_manual ?? 0) : null],
  ]
  const totalPendapatan = pendapatan.reduce((jumlah, [, v]) => jumlah + Number(v ?? 0), 0)
  // Total potongan: jumlah baris potongan yang sudah terisi. Baris yang belum ada datanya tidak dihitung.
  const adaPotongan = potongan.some(([, v]) => v != null)
  const totalPotongan = potongan.reduce((jumlah, [, v]) => jumlah + Number(v ?? 0), 0)
  const gajiBersih = totalPendapatan - totalPotongan

  return (
    <div className="slip-layar">
      <div className="slip-kop">
        <img src="/logo-koperasi.jpg" alt="Logo Koperasi Jasa Cempaka Bahtera Digdaya" className="slip-logo" />
        <div>
          <div className="slip-kop-nama">KOPERASI JASA CEMPAKA BAHTERA DIGDAYA</div>
          <div className="slip-kop-alamat">Komplek Sanggar Hurip, Jl. Sanggar Kencana IV No.2B. Bandung</div>
        </div>
      </div>
      <div className="slip-judul">SLIP GAJI KARYAWAN</div>

      <dl className="slip-identitas">
        <div><dt>Nama Karyawan</dt><dd>{row.nama}</dd></div>
        <div><dt>ID Karyawan</dt><dd>{row.nip || '–'}</dd></div>
        <div><dt>Jabatan</dt><dd>{row.jabatan || '–'}</dd></div>
        <div><dt>Departemen</dt><dd>{row.departemen || '–'}</dd></div>
        <div><dt>Periode Gaji</dt><dd>{periodeTeks(periode)}</dd></div>
        <div><dt>Tanggal Bayar</dt><dd data-tanggal-cetak>{tanggalCetakTeks()}</dd></div>
        <div><dt>Metode Bayar</dt><dd>{row.metode_bayar === 'TUNAI' ? 'Tunai' : 'Transfer'}</dd></div>
        <div><dt>No. Rekening</dt><dd>{row.no_rekening || '–'}</dd></div>
      </dl>

      <div className="slip-dua-kolom">
        <table className="slip-tabel">
          <thead><tr><th>Pendapatan</th><th className="slip-kanan">Jml</th></tr></thead>
          <tbody>
            {pendapatan.map(([label, v]) => (
              <tr key={label}><td>{label}</td>{kanan(v)}</tr>
            ))}
            <tr className="slip-total"><td>Total</td>{kanan(totalPendapatan)}</tr>
          </tbody>
        </table>
        <table className="slip-tabel">
          <thead><tr><th>Potongan</th><th className="slip-kanan">Jml</th></tr></thead>
          <tbody>
            {potongan.map(([label, v]) => (
              <tr key={label}><td>{label}</td>{kanan(v)}</tr>
            ))}
            <tr className="slip-total"><td>Total</td>{kanan(adaPotongan ? totalPotongan : null)}</tr>
          </tbody>
        </table>
      </div>

      <div className="slip-bersih">
        <span>Gaji Bersih<small>Pendapatan dikurangi potongan</small></span>
        <span>{formatRupiah(gajiBersih, true)}</span>
      </div>

      <div className="slip-catatan">
        <div>Catatan</div>
        <p>Slip gaji ini dibuat otomatis dan sah tanpa tanda tangan basah. Pertanyaan hubungi HRD &amp; Payroll Koperasi Jasa Cempaka Bahtera Digdaya.</p>
      </div>

      <div className="slip-ttd">
        <div><div className="slip-ttd-garis" />Disiapkan oleh (HRD)<br /><b>Yuke Triarini Berina Prami</b></div>
        <div><div className="slip-ttd-garis" />Diterima oleh (Karyawan)<br /><b>{row.nama}</b></div>
      </div>
    </div>
  )
}
