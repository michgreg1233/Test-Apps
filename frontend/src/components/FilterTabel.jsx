// Panel filter yang sama untuk semua tabel: satu pilihan per kolom.
export default function FilterTabel({ kolom, nilai, onChange, onReset }) {
  return (
    <div className="filter-panel" role="group" aria-label="Filter tabel">
      <div className="filter-grid">
        {kolom.map((c) => (
          <label key={c.key}>
            <span>{c.label}</span>
            <select value={nilai[c.key] ?? ''} onChange={(e) => onChange(c.key, e.target.value)}>
              <option value="">Semua</option>
              {c.pilihan.map((p) => (
                <option key={p} value={p}>{p}</option>
              ))}
            </select>
          </label>
        ))}
      </div>
      <div className="filter-aksi">
        <button type="button" className="btn-small" onClick={onReset}>Hapus semua filter</button>
      </div>
    </div>
  )
}
