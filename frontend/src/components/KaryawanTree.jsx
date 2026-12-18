import { useEffect, useRef, useState } from 'react'
import { DIVISI_LIST, JABATAN_PER_DIVISI } from '../tables'

// Pohon pilihan karyawan: Karyawan → Divisi → Jabatan → Karyawan. Setiap simpul bisa diperluas atau diciutkan
// dengan panah; kotak centang terpisah dari panah, jadi mencentang tidak membuka atau menutup pohon.
// Mencentang induk memilih semua anaknya; induk tampil setengah terisi bila hanya sebagian anak dipilih.

function Centang({ checked, indeterminate, label, onChange, tebal = false }) {
  const ref = useRef(null)
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = indeterminate
  }, [indeterminate])
  return (
    <label className="akses-item">
      <input type="checkbox" checked={checked} ref={ref} onChange={onChange} />
      <span style={tebal ? { fontWeight: 600 } : undefined}>{label}</span>
    </label>
  )
}

// Simpul yang bisa diperluas (Divisi atau Jabatan). Anak tidak ditampilkan sampai panah dibuka.
function Simpul({ judul, checked, indeterminate, label, onToggle, children }) {
  const [buka, setBuka] = useState(false)
  return (
    <li className="pohon-simpul">
      <div className="pohon-baris">
        <button
          type="button"
          className="pohon-panah"
          aria-expanded={buka}
          aria-label={`${buka ? 'Ciutkan' : 'Buka'} ${judul}`}
          onClick={() => setBuka(!buka)}
        >
          {buka ? '▾' : '▸'}
        </button>
        <Centang checked={checked} indeterminate={indeterminate} label={label} onChange={onToggle} tebal />
      </div>
      {buka && <ul className="pohon-anak">{children}</ul>}
    </li>
  )
}

// Urutan mengikuti daftar di tables.js; nilai yang tidak ada di sana diletakkan di belakang, urut abjad.
function rank(daftar, nilai) {
  const i = daftar.indexOf(nilai)
  return i === -1 ? daftar.length : i
}

// Susun karyawan menjadi [{ nama, jabatan: [{ nama, karyawan: [...] }] }].
function susunPohon(karyawan) {
  const divisi = new Map()
  for (const k of karyawan) {
    const d = k.divisi || '(tanpa divisi)'
    const j = k.jabatan || '(tanpa jabatan)'
    if (!divisi.has(d)) divisi.set(d, new Map())
    const jab = divisi.get(d)
    if (!jab.has(j)) jab.set(j, [])
    jab.get(j).push(k)
  }
  const out = []
  for (const [d, jab] of divisi) {
    const daftarJab = JABATAN_PER_DIVISI[d] || []
    const jabatan = [...jab.entries()]
      .map(([nama, list]) => ({ nama, karyawan: list.sort((a, b) => a.nama.localeCompare(b.nama, 'id')) }))
      .sort((a, b) => rank(daftarJab, a.nama) - rank(daftarJab, b.nama) || a.nama.localeCompare(b.nama, 'id'))
    out.push({ nama: d, jabatan })
  }
  return out.sort((a, b) => rank(DIVISI_LIST, a.nama) - rank(DIVISI_LIST, b.nama) || a.nama.localeCompare(b.nama, 'id'))
}

// Keadaan centang sebuah simpul dari karyawan di dalamnya.
function keadaan(list, terpilih) {
  const n = list.filter((k) => terpilih.has(k.kode)).length
  return { semua: n > 0 && n === list.length, sebagian: n > 0 && n < list.length }
}

// `karyawan`: daftar yang tampil. `terpilih`: Set berisi kode karyawan yang dipilih.
// `onPilih(list, on)`: memilih (on = true) atau melepas (on = false) daftar karyawan.
export default function KaryawanTree({ karyawan, terpilih, onPilih }) {
  const pohon = susunPohon(karyawan)
  if (pohon.length === 0) return <p className="muted">Belum ada data karyawan.</p>
  const sa = keadaan(karyawan, terpilih)
  return (
    <ul className="pohon-karyawan">
      <Simpul
        judul="semua karyawan"
        checked={sa.semua}
        indeterminate={sa.sebagian}
        label={<>Karyawan <span className="muted">({karyawan.length})</span></>}
        onToggle={() => onPilih(karyawan, !sa.semua)}
      >
      {pohon.map((d) => {
        const semuaDivisi = d.jabatan.flatMap((j) => j.karyawan)
        const sd = keadaan(semuaDivisi, terpilih)
        return (
          <Simpul
            key={d.nama}
            judul={`divisi ${d.nama}`}
            checked={sd.semua}
            indeterminate={sd.sebagian}
            label={<>{d.nama} <span className="muted">({semuaDivisi.length} karyawan)</span></>}
            onToggle={() => onPilih(semuaDivisi, !sd.semua)}
          >
            {d.jabatan.map((j) => {
              const sj = keadaan(j.karyawan, terpilih)
              return (
                <Simpul
                  key={j.nama}
                  judul={`jabatan ${j.nama}`}
                  checked={sj.semua}
                  indeterminate={sj.sebagian}
                  label={<>{j.nama} <span className="muted">({j.karyawan.length})</span></>}
                  onToggle={() => onPilih(j.karyawan, !sj.semua)}
                >
                  {j.karyawan.map((k) => (
                    <li key={k.kode} className="pohon-daun">
                      <div className="pohon-baris">
                        <span className="pohon-panah-kosong" aria-hidden="true" />
                        <Centang
                          checked={terpilih.has(k.kode)}
                          label={<>{k.nama}{k.status && <> <span className={`pill ${k.status === 'Aktif' ? 'hijau' : k.status === 'Nonaktif' ? 'bad' : 'off'}`}>{k.status}</span></>}</>}
                          onChange={(e) => onPilih([k], e.target.checked)}
                        />
                      </div>
                    </li>
                  ))}
                </Simpul>
              )
            })}
          </Simpul>
        )
      })}
      </Simpul>
    </ul>
  )
}
