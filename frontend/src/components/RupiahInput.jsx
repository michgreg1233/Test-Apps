// Input nominal rupiah yang langsung tampil berformat ribuan ("1.500.000") saat diketik.
// Nilai yang disimpan tetap angka polos tanpa titik ("1500000").
const digits = (v) => String(v ?? '').replace(/\D/g, '').replace(/^0+(?=\d)/, '')
// boleh minus: isian diawali "-" dibiarkan (dipakai bonus, lembur, dan potongan manual Periode Gaji).
const tampil = (v, boleh) => {
  const minus = boleh && String(v ?? '').trim().startsWith('-')
  const d = digits(v)
  if (!d) return minus ? '-' : ''
  return (minus ? '-' : '') + Number(d).toLocaleString('id-ID')
}

export default function RupiahInput({ value, onChange, allowNegative = false, ...rest }) {
  const handle = (e) => {
    const el = e.target
    // Pertahankan posisi kursor: hitung digit di kiri kursor, lalu taruh kembali setelah format ulang.
    const kiri = digits(el.value.slice(0, el.selectionStart)).length
    const minus = allowNegative && el.value.trim().startsWith('-')
    const raw = (minus ? '-' : '') + digits(el.value)
    onChange(raw)
    requestAnimationFrame(() => {
      const s = tampil(raw, allowNegative)
      let pos = 0
      for (let n = 0; pos < s.length && n < kiri; pos++) if (/\d/.test(s[pos])) n++
      if (document.activeElement === el) el.setSelectionRange(pos, pos)
    })
  }
  return <input {...rest} type="text" inputMode="numeric" autoComplete="off" value={tampil(value, allowNegative)} onChange={handle} />
}
