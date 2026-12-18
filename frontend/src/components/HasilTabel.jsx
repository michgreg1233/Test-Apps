import Rupiah from './Rupiah'

const tglPanjang = (v) =>
  new Date(`${v}T00:00:00`).toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })
const usia = (u, hari) => `${u.tahun} Tahun ${u.bulan} Bulan${hari ? ` ${u.hari} Hari` : ''}`

// Tabel "Informasi Pembiayaan" dan "Rincian Biaya Potongan" dari hasil simulasi. Hanya dibaca.
// Isian (hasil.isian) dan bank (hasil.bank) ikut di dalam objek hasil.
export default function HasilTabel({ hasil, ringkas = false }) {
  const values = hasil.isian
  const bank = hasil.bank
  const produk = hasil.produk_dipakai?.produk || 'Tidak ada'
  const baris = (label, isi, cls = '') => (
    <tr key={label} className={cls}>
      <td>{label}</td>
      <td className="sep">:</td>
      <td>{isi}</td>
    </tr>
  )
  const rp = (v) => <Rupiah value={v} />
  return (
    <div className="hasil-dua-kolom">
      <div>
        <table className="info-table">
          <thead>
            <tr><th colSpan={3}>INFORMASI PEMBIAYAAN</th></tr>
          </thead>
          <tbody>
            {!ringkas && baris('Nama Pensiunan', `${values.nama_pensiunan} (Nopen ${values.nopen})`)}
            {!ringkas && baris('Jenis Pinjaman', values.jenis_pinjaman)}
            {baris('Tanggal Lahir', tglPanjang(values.tanggal_lahir))}
            {baris('Usia', usia(hasil.usia, true))}
            {baris('Tanggal Input', tglPanjang(values.tanggal_input))}
            {!ringkas && baris('Sumber Dana', bank?.nama_bank ?? values.sumber_dana)}
            {!ringkas && baris('Produk', produk)}
            {!ringkas && baris('Usia Lunas', usia(hasil.usia_lunas))}
            {baris('Tenor', `${values.tenor} Bulan`)}
            {baris('Plafond', rp(values.plafon))}
            {!ringkas && baris('Angsuran', rp(hasil.angsuran))}
            {!ringkas && baris('Sisa Gaji', rp(hasil.sisa_gaji))}
          </tbody>
        </table>
        {ringkas ? (
          <div className="terima-bersih terima-dua">
            <div>
              <span>Terima Bersih</span>
              <strong>{rp(hasil.terima_bersih)}</strong>
            </div>
            <div>
              <span>Angsuran</span>
              <strong>{rp(hasil.angsuran)}</strong>
            </div>
          </div>
        ) : (
          <div className="terima-bersih">
            <span>Terima Bersih</span>
            <strong>{rp(hasil.terima_bersih)}</strong>
          </div>
        )}
      </div>
      <table className="info-table">
        <thead>
          <tr><th colSpan={3}>RINCIAN BIAYA POTONGAN</th></tr>
        </thead>
        <tbody>
          {hasil.potongan.length === 0 && baris('Tidak ada biaya', rp(0))}
          {hasil.potongan.map((p) => baris(p.nama, rp(p.jumlah)))}
          {baris('Jumlah Biaya Potongan', rp(hasil.total_potongan), 'head')}
          {baris('Angsuran Dimuka', rp(hasil.angsuran_dimuka))}
          {baris('Extra BOP', rp(hasil.extra_bop))}
          {baris('Pelunasan', rp(hasil.pelunasan))}
        </tbody>
      </table>
    </div>
  )
}
