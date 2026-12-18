const angka = (n) => Math.round(Math.abs(n)).toLocaleString('id-ID')

// Tampilan akuntansi: "Rp" rata kiri, angka rata kanan (seperti format Accounting di Excel).
// nolTanpaRp: nol tampil "-" saja tanpa "Rp" (dipakai di Periode Gaji dan Slip Gaji).
export default function Rupiah({ value, nolTanpaRp = false }) {
  const n = Number(value)
  if (value === null || value === undefined || value === '' || isNaN(n)) return '–'
  if (nolTanpaRp && Math.round(n) === 0) return <span className="acct"><span /><span>-</span></span>
  const neg = Math.round(n) < 0
  return (
    <span className={`acct${neg ? ' neg' : ''}`}>
      <span>{neg ? '(Rp' : 'Rp'}</span>
      <span>{Math.round(n) === 0 ? '-' : angka(n)}{neg ? ')' : ''}</span>
    </span>
  )
}

Rupiah.angka = angka
