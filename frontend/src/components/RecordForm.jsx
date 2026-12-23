import { useEffect, useState } from 'react'
import { api } from '../api'
import { cekTanggal, groupFields, optionLabel } from '../format.jsx'
import InputTanggal from './InputTanggal'
import Modal from './Modal'
import ProdukPicker from './ProdukPicker'
import RupiahInput from './RupiahInput'

const NUMERIC = { int: '1', pct: '0.0001' }

// Form tambah/ubah data. `row` kosong = tambah, berisi = ubah (khusus user).
export default function RecordForm({ entity, form, row, onClose, onSaved }) {
  const editing = Boolean(row)
  const [values, setValues] = useState(() =>
    Object.fromEntries(
      form.fields.map((f) => {
        if (f.type === 'produk') return [f.key, editing ? ProdukPicker.fromList(row[f.key]) : {}]
        if (f.type === 'multi') return [f.key, editing ? [...(row[f.key] || [])] : []]
        return [f.key, editing && f.type !== 'password' ? String(row[f.key] ?? '') : (f.initial ?? '')]
      }),
    ),
  )
  const [options, setOptions] = useState({})
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  // Ambil pilihan dropdown dari tabel lain (mis. daftar role, bank, area).
  useEffect(() => {
    let alive = true
    form.fields
      .filter((f) => f.ref)
      .forEach((f) =>
        api
          .master(f.ref)
          .then((d) => {
            if (!alive) return
            // Dropdown role menampilkan "Nama Role (Awalan Kode User)", misalnya "Staff Verifikator (SVF)".
            // Sub-role tidak punya awalan, jadi hanya namanya.
            const labelRole = (r) => (r.prefix ? `${r.nama} (${r.prefix})` : r.nama)
            const opts = d.rows.map((r) => ({
              value: r[f.refValue || 'kode'],
              // Cabang ditampilkan namanya saja (kode tetap dikirim sebagai nilai).
              label: f.ref === 'roles' ? labelRole(r) : f.ref === 'sub-roles' || f.ref === 'unit-pelayanan' || f.ref === 'area-pelayanan' ? r.nama : optionLabel(r),
            }))
            // Baris mentah disimpan juga: refFilter (mis. cabang aktif dari area terpilih) dihitung saat render.
            setOptions((o) => ({ ...o, [f.key]: opts, [`${f.key}_mentah`]: d.rows }))
          })
          .catch((e) => alive && setError(`Gagal memuat pilihan ${f.label}: ${e.message}`)),
      )
    return () => {
      alive = false
    }
  }, [form])

  const set = (f, v) => setValues((s) => ({ ...s, [f.key]: v, ...(f.fill ? f.fill(v) : {}) }))

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    // Tanggal tidak valid (mis. 31 November) tidak boleh disimpan.
    const tanggalSalah = form.fields.find((f) => f.type === 'date' && cekTanggal(values[f.key]))
    if (tanggalSalah) {
      setError(`${tanggalSalah.label}: ${cekTanggal(values[tanggalSalah.key])}`)
      return
    }
    setSaving(true)
    try {
      const data = Object.fromEntries(
        form.fields
          .filter((f) => !f.computed)
          .map((f) => [f.key, f.type === 'produk' ? ProdukPicker.toList(values[f.key]) : values[f.key]]),
      )
      if (editing && entity === 'users') {
        const { nama, role, subrole, password } = values
        await api.updateUser(row[form.idKey], { nama, role, subrole, password })
      } else if (editing) {
        await api.update(entity, row[form.idKey], data)
      } else {
        await api.create(entity, data)
      }
      onSaved()
    } catch (err) {
      setError(err.message)
      setSaving(false)
    }
  }

  const renderField = (f) => {
    // Field yang disembunyikan (mis. Cabang saat Area belum dipilih) tidak ditampilkan.
    if (f.hideIf && f.hideIf(values)) return null
    if (f.type === 'multi') {
      const cur = values[f.key]
      // Pilihan: daftar tetap (f.options), atau daftar dari tabel lain bila ada ref (mis. cabang AO).
      // Pilihan dari tabel lain disaring refFilter(baris, isian form), misalnya cabang aktif dari area terpilih.
      const list = f.ref
        ? (options[`${f.key}_mentah`] || [])
            .filter((r) => !f.refFilter || f.refFilter(r, values))
            .map((r) => ({ value: r[f.refValue || 'kode'], label: f.ref === 'unit-pelayanan' ? r.nama : optionLabel(r) }))
        : f.options.map((o) => ({ value: o, label: o }))
      const toggle = (o) =>
        setValues((s) => ({
          ...s,
          [f.key]: cur.includes(o)
            ? cur.filter((x) => x !== o)
            : list.map((x) => x.value).filter((x) => x === o || cur.includes(x)),
        }))
      return (
        <div key={f.key} className="multi-field">
          <span className="multi-label">{f.label}</span>
          <div className="multi-options">
            {list.map((o) => (
              <label key={o.value} className={`chip ${cur.includes(o.value) ? 'on' : ''}`}>
                <input type="checkbox" checked={cur.includes(o.value)} onChange={() => toggle(o.value)} />
                {o.label}
              </label>
            ))}
          </div>
        </div>
      )
    }
    if (f.type === 'produk') {
      return (
        <div key={f.key} className="full">
          <ProdukPicker value={values[f.key]} onChange={(v) => setValues((s) => ({ ...s, [f.key]: v }))} />
        </div>
      )
    }
    const locked = (editing && f.lockOnEdit) || Boolean(f.computed) || Boolean(f.lockIf && f.lockIf(values))
    const required = f.required && !(editing && f.optionalOnEdit)
    const value = f.computed ? f.computed(values) : values[f.key]
    const over = f.max !== undefined && Number(value) > f.max
    const common = {
      id: `f-${f.key}`,
      name: f.key,
      value,
      onChange: (e) => set(f, e.target.value),
      required,
      disabled: locked,
      'aria-invalid': over || undefined,
      'aria-describedby': f.hint || (editing && f.optionalOnEdit) ? `f-${f.key}-hint` : undefined,
    }
    const pilihan = f.optionsFor ? f.optionsFor(values) : f.options
    let opts = pilihan ? pilihan.map((o) => ({ value: o, label: o })) : options[f.key] || []
    // Nilai lama yang tidak ada di daftar (mis. jabatan isian bebas) tetap ditampilkan.
    if (f.type === 'select' && value && !opts.some((o) => o.value === value)) {
      opts = [{ value, label: `${value} (nilai lama)` }, ...opts]
    }
    const unit = f.type === 'pct' ? '%' : f.type === 'rupiah' ? 'Rp' : f.unit
    let input
    if (f.type === 'select') {
      input = (
        <select {...common}>
          <option value="">— Pilih {f.label} —</option>
          {opts.map((o) => (
            <option key={o.value} value={o.value}>{o.label}</option>
          ))}
        </select>
      )
    } else if (f.type === 'rupiah') {
      input = <RupiahInput {...common} onChange={(v) => set(f, v)} />
    } else if (f.type === 'date') {
      input = (
        <InputTanggal
          id={common.id}
          name={f.key}
          value={values[f.key]}
          onChange={(v) => set(f, v)}
          required={required}
          disabled={locked}
          describedBy={common['aria-describedby']}
        />
      )
    } else if (NUMERIC[f.type]) {
      input = <input {...common} autoComplete="off" type="number" min="0" max={f.type === 'pct' ? 100 : undefined} step={NUMERIC[f.type]} inputMode="decimal" />
    } else {
      input = (
        <input
          {...common}
          type={f.type === 'password' ? 'password' : f.type === 'date' ? 'date' : 'text'}
          autoComplete={f.autoComplete || 'off'}
          spellCheck={f.key === 'username' || f.key === 'kode' ? false : undefined}
          minLength={f.type === 'password' && values[f.key] ? 8 : undefined}
        />
      )
    }
    return (
      <label key={f.key} htmlFor={common.id}>
        <span>
          {f.label}
          {required && <span className="req"> *</span>}
        </span>
        {unit ? (
          <span className={`with-unit ${f.type === 'rupiah' ? 'prefix' : ''}`}>
            {input}
            <span className="unit">{unit}</span>
          </span>
        ) : (
          input
        )}
        {(f.hint || (editing && f.optionalOnEdit)) && (
          <small id={`${common.id}-hint`} className={over ? 'error-text' : 'muted'}>
            {editing && f.optionalOnEdit ? 'Kosongkan bila tidak ingin diganti. ' : ''}
            {f.hint}
          </small>
        )}
      </label>
    )
  }

  return (
    <Modal
      title={`${editing ? 'Ubah' : 'Tambah'} ${form.title}`}
      onClose={onClose}
      wide={form.wide}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="submit" form="record-form" className="btn-primary" disabled={saving} aria-busy={saving}>
            {saving ? 'Menyimpan…' : 'Simpan'}
          </button>
        </>
      }
    >
      <form id="record-form" className="form-grid" onSubmit={onSubmit}>
        {error && <div className="alert" role="alert">{error}</div>}
        {editing && row.kode ? (
          <div className="kode-info">Kode: <b>{row.kode}</b>{entity === 'users' && ' (berubah otomatis bila role diganti)'}</div>
        ) : (
          !editing && (
            <div className="kode-info">
              Kode dibuat otomatis saat disimpan{entity === 'users' ? ' sesuai role (mis. KEU-001 untuk Keuangan)' : ''}.
            </div>
          )
        )}
        {groupFields(form.fields).map((g, i) => (
          <fieldset key={i} className={form.wide ? 'form-section cols' : 'form-section'}>
            {g.title && <legend>{g.title}</legend>}
            {g.fields.map(renderField)}
          </fieldset>
        ))}
      </form>
    </Modal>
  )
}
