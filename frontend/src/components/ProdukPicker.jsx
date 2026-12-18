import { PRODUK_USIA } from '../tables'
import RupiahInput from './RupiahInput'

// Checklist produk bank. Produk yang dicentang menampilkan isian batas usia
// (diisi otomatis dari batas awal, bisa diubah) dan maksimum tenor.
// value: { Reguler: { usia_masuk, usia_lunas, maks_tenor }, ... } — hanya produk yang dicentang.
export default function ProdukPicker({ value, onChange }) {
  const toggle = (name) => {
    const next = { ...value }
    if (next[name]) delete next[name]
    else {
      const [masuk, lunas] = PRODUK_USIA[name]
      next[name] = { usia_masuk: String(masuk), usia_lunas: String(lunas), maks_tenor: '', maks_plafon: '', rate_cbd: '', rate_bank: '', asuransi: '' }
    }
    onChange(next)
  }
  const set = (name, key, v) => onChange({ ...value, [name]: { ...value[name], [key]: v } })

  return (
    <div className="produk-picker">
      <small className="muted">
        Centang produk yang tersedia di bank ini. Pengajuan dengan usia masuk ≥ batas usia masuk dan usia lunas ≤
        batas usia lunas termasuk produk tersebut.
      </small>
      {Object.keys(PRODUK_USIA).map((name) => {
        const p = value[name]
        return (
          <div key={name} className={`produk-row ${p ? 'on' : ''}`}>
            <label className="check">
              <input type="checkbox" checked={Boolean(p)} onChange={() => toggle(name)} />
              <b>{name}</b>
            </label>
            {p ? (
              <div className="produk-inputs">
                {[
                  ['usia_masuk', 'Usia masuk min.', 'tahun', true],
                  ['usia_lunas', 'Usia lunas maks.', 'tahun', true],
                  ['maks_tenor', 'Maks tenor', 'bulan', false],
                  ['maks_plafon', 'Maks plafon', 'Rp', false],
                  ['rate_cbd', 'Rate CBD', '% / tahun', true],
                  ['rate_bank', 'Rate bank', '% / tahun', true],
                  ['asuransi', 'Asuransi', '%', true],
                ].map(([key, label, unit, req]) => (
                  <label key={key} htmlFor={`f-${name}-${key}`}>
                    <span>
                      {label}
                      {req && <span className="req"> *</span>}
                    </span>
                    <span className="with-unit">
                      {key === 'maks_plafon' ? (
                        <RupiahInput
                          id={`f-${name}-${key}`}
                          required={req}
                          value={p[key]}
                          onChange={(v) => set(name, key, v)}
                        />
                      ) : (
                        <input
                          id={`f-${name}-${key}`}
                          type="number"
                          min="0"
                          step={unit === 'bulan' || unit === 'tahun' ? '1' : 'any'}
                          required={req}
                          value={p[key]}
                          onChange={(e) => set(name, key, e.target.value)}
                        />
                      )}
                      <span className="unit">{unit}</span>
                    </span>
                  </label>
                ))}
              </div>
            ) : (
              <span className="muted produk-off">Tidak tersedia</span>
            )}
          </div>
        )
      })}
    </div>
  )
}

// Ubah isian checklist menjadi daftar untuk dikirim ke server.
ProdukPicker.toList = (value) =>
  Object.entries(value || {}).map(([produk, p]) => ({ produk, ...p }))

// Ubah daftar dari server menjadi isian checklist (untuk form ubah).
ProdukPicker.fromList = (list) =>
  Object.fromEntries(
    (list || []).map((p) => [
      p.produk,
      {
        usia_masuk: String(p.usia_masuk),
        usia_lunas: String(p.usia_lunas),
        maks_tenor: p.maks_tenor ? String(p.maks_tenor) : '',
        maks_plafon: p.maks_plafon ? String(p.maks_plafon) : '',
        rate_cbd: String(p.rate_cbd ?? ''),
        rate_bank: String(p.rate_bank ?? ''),
        asuransi: String(p.asuransi ?? ''),
      },
    ]),
  )
