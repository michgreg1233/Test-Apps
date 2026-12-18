import { formatRupiah } from '../format.jsx'

const tglPanjang = (v) =>
  new Date(`${v}T00:00:00`).toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })
const usia = (u, hari) => `${u.tahun} tahun ${u.bulan} bulan${hari ? ` ${u.hari} hari` : ''}`

// Lembar A4 untuk dicetak / disimpan sebagai PDF. Tersembunyi di layar (lihat .cetak-sheet di index.css).
export default function CetakSimulasi({ hasil, bank }) {
  const v = hasil.isian
  const produk = hasil.produk_dipakai?.produk || 'Tidak ada'
  const dbr = hasil.gaji_bersih > 0 ? `${((hasil.angsuran / hasil.gaji_bersih) * 100).toLocaleString('id-ID', { maximumFractionDigits: 4 })} %` : '–'
  const kiri = [
    ['Nama Pemohon', v.nama_pensiunan],
    ['Nopen', v.nopen],
    ['Kantor Bayar Sebelumnya', v.kantor_bayar_sebelum || '–'],
    ['Kantor Bayar Tujuan', v.kantor_bayar || '–'],
    ['Status Pembiayaan', v.status_pembiayaan],
    ['Pembiayaan Sebelumnya', v.pembiayaan_sebelumnya || '–'],
    ['Jenis Pinjaman', v.jenis_pinjaman],
    ['Jenis Pensiunan', v.jenis_pensiunan],
    ['Kelompok Pensiun', v.kelompok_pensiun],
  ]
  const kanan = [
    ['Tanggal Input', tglPanjang(v.tanggal_input)],
    ['Tanggal Lahir', tglPanjang(v.tanggal_lahir)],
    ['Usia', usia(hasil.usia, true)],
    ['Usia Lunas', usia(hasil.usia_lunas)],
    ['Jangka Waktu', `${v.tenor} Bulan`],
    ['Sumber Dana', bank?.nama_bank ?? v.sumber_dana],
    ['Produk', produk],
  ]
  const pokok = [
    ['Pokok Pembiayaan', formatRupiah(v.plafon)],
    ['Gaji Saat Pengajuan', formatRupiah(hasil.gaji_bersih)],
    ['Sisa Gaji', formatRupiah(hasil.sisa_gaji)],
    ['DBR', dbr],
  ]
  const angsuran = [
    ['Angsuran Eff', formatRupiah(hasil.angsuran_eff)],
    ['BAA', formatRupiah(hasil.baa)],
    ['Total Angsuran', formatRupiah(hasil.angsuran)],
  ]
  const biaya = hasil.potongan.map((p) => [p.nama, p.jumlah])
  // SK di tangan: pencairan langsung 1 tahap. Jenis lainnya: 2 tahap (70% dan 30%).
  const duaTahap = v.status_pembiayaan !== 'SK Ditangan'

  return (
    <div className="cetak-sheet" aria-hidden="true">
      <header className="cetak-kop">
        <img src="/logo-koperasi.jpg" alt="" className="cetak-logo" />
        <div>
          <div className="cetak-judul">SIMULASI PENCAIRAN PEMBIAYAAN</div>
          <div className="cetak-sub">KOPERASI JASA CEMPAKA BAHTERA DIGDAYA</div>
        </div>
      </header>
      <div className="cetak-bank">
        {bank?.nama_bank ?? v.sumber_dana} | {v.jenis_pinjaman}
      </div>

      <table className="cetak-grid"><colgroup><col style={{ width: 165 }} /><col style={{ width: 10 }} /><col /><col style={{ width: 165 }} /><col style={{ width: 10 }} /><col /></colgroup>
        <tbody>
          {kiri.map((r, i) => (
            <tr key={r[0]}>
              <td>{r[0]}</td><td>:</td><td>{r[1]}</td>
              <td>{kanan[i]?.[0] ?? ''}</td><td>{kanan[i] ? ':' : ''}</td><td>{kanan[i]?.[1] ?? ''}</td>
            </tr>
          ))}
        </tbody>
      </table>

      <div className="cetak-garis" />
      <div className="cetak-bawah">
        <table className="cetak-tabel"><colgroup><col style={{ width: 165 }} /><col style={{ width: 10 }} /><col /></colgroup>
          <tbody>
            {pokok.map(([nama, nilai]) => (
              <tr key={nama}><td>{nama}</td><td className="sep">:</td><td className="kanan">{nilai}</td></tr>
            ))}
          </tbody>
        </table>
        <table className="cetak-tabel"><colgroup><col style={{ width: 165 }} /><col style={{ width: 10 }} /><col /></colgroup>
          <tbody>
            {angsuran.map(([nama, nilai]) => (
              <tr key={nama} className={nama === 'Total Angsuran' ? 'total' : ''}>
                <td>{nama}</td><td className="sep">:</td><td className="kanan">{nilai}</td>
              </tr>
            ))}
          </tbody>
        </table>

        <div className="cetak-biaya">
          <div className="cetak-biaya-judul">BIAYA YANG HARUS DIBAYAR</div>
          <table className="cetak-tabel"><colgroup><col style={{ width: 165 }} /><col style={{ width: 10 }} /><col /></colgroup>
            <tbody>
              {biaya.length === 0 && <tr><td>Tidak ada biaya</td><td className="sep">:</td><td className="kanan">{formatRupiah(0)}</td></tr>}
              {biaya.map(([nama, jumlah]) => (
                <tr key={nama}><td>{nama}</td><td className="sep">:</td><td className="kanan">{formatRupiah(jumlah)}</td></tr>
              ))}
              <tr className="total"><td>Total Biaya</td><td className="sep">:</td><td className="kanan">{formatRupiah(hasil.total_potongan)}</td></tr>
              <tr className="jeda"><td colSpan={3}>&nbsp;</td></tr>
              <tr className="hitam"><td>Angsuran Dimuka ({hasil.potongan_dimuka}x)</td><td className="sep">:</td><td className="kanan">{formatRupiah(hasil.angsuran_dimuka)}</td></tr>
              <tr className="hitam"><td>Nominal Pelunasan</td><td className="sep">:</td><td className="kanan">{formatRupiah(hasil.pelunasan)}</td></tr>
              <tr className="hitam garis"><td>Total Pencairan</td><td className="sep">:</td><td className="kanan">{formatRupiah(hasil.terima_bersih)}</td></tr>
              {duaTahap && (
                <>
                  <tr className="hitam"><td>Pencairan Tahap 1 (70%)</td><td className="sep">:</td><td className="kanan">{formatRupiah(hasil.pencairan_tahap1)}</td></tr>
                  <tr className="hitam"><td>Pencairan Tahap 2 (30%)</td><td className="sep">:</td><td className="kanan">{formatRupiah(hasil.pencairan_tahap2)}</td></tr>
                </>
              )}
            </tbody>
          </table>
        </div>

        <ol className="cetak-poin">
          <li>Memberikan kuasa kepada BANK untuk mentransfer dana realisasi pembiayaan ke rekening <b>Kopjas CBD</b> di BANK.</li>
          <li>
            Menyatakan telah menerima fasilitas Pembiayaan BANK melalui <b>Kopjas CBD</b> selaku kuasa BANK sebesar Pokok
            Pembiayaan tersebut di atas dengan cara pembayaran: Transfer ke rekening / Tunai* (coret salah satu).
          </li>
        </ol>
      </div>

      <table className="cetak-ttd">
        <thead>
          <tr><th>Nasabah</th><th>Marketing</th><th>Kepala Cabang</th></tr>
        </thead>
        <tbody>
          <tr className="kotak"><td></td><td></td><td></td></tr>
          <tr><td>Nama</td><td>Nama</td><td>Nama</td></tr>
        </tbody>
      </table>

      <p className="cetak-catatan">Ini hasil simulasi, bukan persetujuan pembiayaan.</p>
    </div>
  )
}
