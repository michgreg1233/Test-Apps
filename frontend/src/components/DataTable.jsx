import { useEffect, useMemo, useState } from 'react'
import { describeAkses } from '../access'
import { formatCell } from '../format.jsx'
import FilterTabel from './FilterTabel'
import { kolomBisaFilter, nilaiFilter } from '../filter'
import Icon from './Icon'

// Kelas sel: angka rata kanan; kolom rupiah dan tanggal diberi lebar sendiri (lihat index.css, tabel-stabil).
function kelasKolom(c) {
  const angka = ['number', 'rupiah', 'pct'].includes(c.type) ? 'num' : ''
  const lebar = c.type === 'rupiah' ? 'kolom-rupiah' : c.type === 'date' ? 'kolom-tanggal' : ''
  return [angka, lebar].filter(Boolean).join(' ')
}

// sortAwal: urutan awal { key, dir } (dir 1 = naik, -1 = turun). Tanpa ini, kolom pertama naik.
// Kolom bisa punya sortKey: nilai yang dipakai untuk mengurutkan, bila kolom menampilkan teks lain (mis. tanggal tampil).
export default function DataTable({ columns, rows, actions, filterKolom, onFilteredChange, perHalaman = 10, className = '', tanpaToolbar = false, sortAwal }) {
  const PAGE_SIZE = perHalaman
  const [query, setQuery] = useState('')
  const [sort, setSort] = useState({ key: sortAwal?.key ?? columns[0].key, dir: sortAwal?.dir ?? 1 })
  const [page, setPage] = useState(0)
  const [filterBuka, setFilterBuka] = useState(false)
  const [filter, setFilter] = useState({}) // { [key kolom]: nilai, '' = semua }

  const kolomFilter = useMemo(() => kolomBisaFilter(columns, rows, filterKolom), [columns, rows, filterKolom])
  const jumlahFilter = Object.values(filter).filter(Boolean).length

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    const text = (r, c) => (c.type === 'akses' ? describeAkses(r[c.key]) : String(r[c.key] ?? ''))
    const aktif = Object.entries(filter).filter(([, v]) => v)
    const byFilter = aktif.length
      ? rows.filter((r) => aktif.every(([key, v]) => nilaiFilter(r, columns.find((c) => c.key === key)) === v))
      : rows
    const list = q
      ? byFilter.filter((r) => columns.some((c) => text(r, c).toLowerCase().includes(q)))
      : byFilter
    const kunciUrut = columns.find((c) => c.key === sort.key)?.sortKey ?? sort.key
    return [...list].sort((a, b) => {
      const x = a[kunciUrut]
      const y = b[kunciUrut]
      if (typeof x === 'number' && typeof y === 'number') return (x - y) * sort.dir
      return String(x ?? '').localeCompare(String(y ?? ''), 'id') * sort.dir
    })
  }, [rows, columns, query, sort, filter])

  const pages = Math.max(1, Math.ceil(filtered.length / PAGE_SIZE))
  const current = Math.min(page, pages - 1)
  const visible = filtered.slice(current * PAGE_SIZE, (current + 1) * PAGE_SIZE)

  // Memberi tahu induk daftar yang sudah difilter dan diurutkan (dipakai untuk ekspor PDF).
  useEffect(() => {
    onFilteredChange?.(filtered)
  }, [filtered, onFilteredChange])

  const onSort = (key) => setSort((s) => ({ key, dir: s.key === key ? -s.dir : 1 }))

  return (
    <div className="card table-card">
      {!tanpaToolbar && (
      <div className="table-toolbar">
        <div className="table-toolbar-kiri">
          <input
            type="search"
            name="cari"
            className="search"
            placeholder="Cari kode, nama, …"
            aria-label="Cari data di tabel"
            autoComplete="off"
            spellCheck={false}
            value={query}
            onChange={(e) => {
              setQuery(e.target.value)
              setPage(0)
            }}
          />
          {kolomFilter.length > 0 && (
            <button
              type="button"
              className={`btn-outline btn-filter${jumlahFilter ? ' aktif' : ''}`}
              aria-expanded={filterBuka}
              onClick={() => setFilterBuka((b) => !b)}
            >
              <Icon name="filter" size={16} />
              Filter
              {jumlahFilter > 0 && <span className="filter-badge">{jumlahFilter}</span>}
            </button>
          )}
        </div>
        <span className="muted table-count" aria-live="polite">{filtered.length.toLocaleString('id-ID')} data</span>
      </div>
      )}
      {!tanpaToolbar && filterBuka && kolomFilter.length > 0 && (
        <FilterTabel
          kolom={kolomFilter}
          nilai={filter}
          onChange={(key, v) => {
            setFilter((f) => ({ ...f, [key]: v }))
            setPage(0)
          }}
          onReset={() => {
            setFilter({})
            setPage(0)
          }}
        />
      )}
      <div className="table-wrap">
        <table className={`tabel-stabil${className ? ` ${className}` : ''}`}>
          <thead>
            <tr>
              <th className="num nomor" scope="col">No</th>
              {columns.map((c) => (
                <th
                  key={c.key}
                  scope="col"
                  className={kelasKolom(c)}
                  aria-sort={sort.key === c.key ? (sort.dir === 1 ? 'ascending' : 'descending') : 'none'}
                >
                  <button type="button" onClick={() => onSort(c.key)}>
                    {c.label}
                    <span className="sort" aria-hidden="true">{sort.key === c.key ? (sort.dir === 1 ? '▲' : '▼') : ''}</span>
                  </button>
                </th>
              ))}
              {actions && <th className="actions-col" scope="col">Aksi</th>}
            </tr>
          </thead>
          <tbody>
            {visible.length === 0 ? (
              <tr>
                <td colSpan={columns.length + (actions ? 2 : 1)} className="empty-row">Tidak ada data</td>
              </tr>
            ) : (
              visible.map((r, i) => (
                <tr key={`${current * PAGE_SIZE + i}-${r.kode ?? r.username ?? ''}`}>
                  <td className="num muted">{current * PAGE_SIZE + i + 1}</td>
                  {columns.map((c) => (
                    <td key={c.key} className={kelasKolom(c) || (c.type === 'akses' || c.wrap ? 'wrap' : '')}>{c.render ? c.render(r[c.key], r) : formatCell(r[c.key], c.type)}</td>
                  ))}
                  {actions && <td className="actions-col">{actions(r)}</td>}
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
      {pages > 1 && (
        <nav className="pager" aria-label="Halaman tabel">
          <button type="button" className="btn-outline" disabled={current === 0} onClick={() => setPage(current - 1)}>‹ Sebelumnya</button>
          <span className="muted">Halaman {current + 1} dari {pages}</span>
          <button type="button" className="btn-outline" disabled={current >= pages - 1} onClick={() => setPage(current + 1)}>Berikutnya ›</button>
        </nav>
      )}
    </div>
  )
}
