import { useEffect, useRef, useState } from 'react'
import { MENU, accessKey } from '../menu'

// Pohon hak akses menu. Hanya baca bila `editable` false (Profil Saya, pengguna biasa).
// Administrator dapat mengubah centang lalu menekan Simpan (lewat `onSave`).
// Props: `akses` (daftar "menu/submenu" atau "menu/*"), atau `user` yang berisi akses.

function Centang({ checked, indeterminate, label, disabled, onChange }) {
  const ref = useRef(null)
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = indeterminate
  }, [indeterminate])
  return (
    <label className="akses-item">
      <input
        type="checkbox"
        checked={checked}
        ref={ref}
        disabled={disabled}
        readOnly={!onChange}
        onChange={onChange}
      />
      <span>{label}</span>
    </label>
  )
}

// Daftar akses awal → himpunan "menu/submenu" yang dipilih.
function dariAkses(akses) {
  const set = new Set()
  for (const m of MENU) {
    for (const s of m.submenus) {
      const key = accessKey(m, s)
      const punya = akses.includes('*') || akses.includes(key) || (!s.aksi && akses.includes(`${m.key}/*`))
      if (punya) set.add(key)
    }
  }
  return set
}

// Himpunan terpilih → daftar akses yang disimpan; semua submenu dipilih disimpan sebagai "menu/*".
function keAkses(pilih) {
  const out = []
  for (const m of MENU) {
    const keys = m.submenus.map((s) => accessKey(m, s))
    const dipilih = keys.filter((k) => pilih.has(k))
    if (dipilih.length === 0) continue
    // Menu yang punya aksi tidak disimpan sebagai "menu/*", karena wildcard tidak berlaku untuk aksi.
    const adaAksi = m.submenus.some((s) => s.aksi)
    if (dipilih.length === keys.length && !adaAksi) out.push(`${m.key}/*`)
    else out.push(...dipilih)
  }
  return out
}

export default function AksesTree({ akses, user, editable = false, onSave }) {
  const awal = akses ?? user?.akses ?? []
  const [pilih, setPilih] = useState(() => dariAkses(awal))
  const [status, setStatus] = useState('') // '', 'simpan', 'gagal'
  const [pesan, setPesan] = useState('')
  const [busy, setBusy] = useState(false)
  const [kotor, setKotor] = useState(false)

  const ubah = (fn) => {
    setPilih((cur) => {
      const next = new Set(cur)
      fn(next)
      return next
    })
    setKotor(true)
    setStatus('')
  }
  const togglSubmenu = (m, s) => ubah((set) => {
    const k = accessKey(m, s)
    if (set.has(k)) set.delete(k)
    else set.add(k)
  })
  const togglMenu = (m, semua) => ubah((set) => {
    m.submenus.forEach((s) => (semua ? set.add(accessKey(m, s)) : set.delete(accessKey(m, s))))
  })

  const simpan = async () => {
    if (!onSave) return
    setBusy(true)
    setStatus('')
    try {
      await onSave(keAkses(pilih))
      setKotor(false)
      setStatus('simpan')
      setPesan('Hak akses tersimpan dan langsung berlaku.')
    } catch (err) {
      setStatus('gagal')
      setPesan(err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="akses-tree">
      {MENU.map((m) => {
        const izin = m.submenus.map((s) => pilih.has(accessKey(m, s)))
        const semua = izin.every(Boolean)
        const sebagian = izin.some(Boolean) && !semua
        return (
          <details key={m.key} open className="akses-menu">
            <summary>
              <Centang
                checked={izin.some(Boolean)}
                indeterminate={sebagian}
                label={m.label}
                disabled={!editable}
                onChange={editable ? () => togglMenu(m, !semua) : undefined}
              />
            </summary>
            <ul>
              {m.submenus.map((s, i) => (
                <li key={s.key}>
                  <Centang
                    checked={izin[i]}
                    label={s.label}
                    disabled={!editable}
                    onChange={editable ? () => togglSubmenu(m, s) : undefined}
                  />
                </li>
              ))}
            </ul>
          </details>
        )
      })}
      {editable && (
        <div className="akses-simpan">
          {status === 'simpan' && <div className="success" role="status">{pesan}</div>}
          {status === 'gagal' && <div className="alert" role="alert">{pesan}</div>}
          <button type="button" className="btn-primary" disabled={busy || !kotor} onClick={simpan}>
            {busy ? 'Menyimpan…' : 'Simpan'}
          </button>
        </div>
      )}
    </div>
  )
}
