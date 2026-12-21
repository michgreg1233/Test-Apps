import { useEffect, useState } from 'react'
import { NavLink, useLocation } from 'react-router-dom'
import { api } from '../api'
import { visibleMenu } from '../access'
import { useAuth } from '../AuthContext'
import { pathOf } from '../menu'
import Icon from './Icon'

export default function Sidebar({ open, onNavigate }) {
  const { user } = useAuth()
  const location = useLocation()
  // Foto profil user ditampilkan di samping nama Koperasi. Diperbarui lewat event "profil-diubah".
  const [foto, setFoto] = useState('')
  useEffect(() => {
    if (!user) return undefined
    const muat = () => api.getFoto().then((d) => setFoto(d.foto || '')).catch(() => setFoto(''))
    muat()
    window.addEventListener('profil-diubah', muat)
    return () => window.removeEventListener('profil-diubah', muat)
  }, [user])
  const MENU = visibleMenu(user) // hanya menu/submenu yang boleh dibuka role user
  const activeMenu = MENU.find((m) => location.pathname.startsWith(`/${m.key}/`))?.key
  // Hanya satu menu terbuka: membuka menu lain otomatis menutup yang sebelumnya.
  const [expanded, setExpanded] = useState(activeMenu || 'dashboard')
  const [lastActive, setLastActive] = useState(activeMenu)
  if (activeMenu !== lastActive) {
    // Pindah halaman ke menu lain (mis. lewat tautan) → buka menu halaman itu.
    setLastActive(activeMenu)
    if (activeMenu) setExpanded(activeMenu)
  }

  const toggle = (key) => setExpanded((cur) => (cur === key ? null : key))

  return (
    <aside className={`sidebar ${open ? 'open' : ''}`} aria-label="Menu utama">
      <div className="brand">
        <img className="brand-logo brand-foto" src={foto || `${import.meta.env.BASE_URL}logo-koperasi.jpg`} alt="" />
        <div>
          <div className="brand-name">Koperasi Cempaka</div>
          <div className="brand-sub">Bahtera Digdaya · Pusat</div>
        </div>
      </div>
      <nav>
        {MENU.map((menu) => {
          const isOpen = expanded === menu.key
          return (
            <div key={menu.key} className={`menu ${activeMenu === menu.key ? 'active' : ''}`}>
              <button
                type="button"
                className="menu-btn"
                aria-expanded={isOpen}
                aria-controls={`submenu-${menu.key}`}
                onClick={() => toggle(menu.key)}
              >
                <Icon name={menu.icon} className="menu-icon" />
                <span className="menu-label">{menu.label}</span>
                <Icon name="chevron" size={16} className={`chevron ${isOpen ? 'up' : ''}`} />
              </button>
              {isOpen && (
                <ul className="submenu" id={`submenu-${menu.key}`}>
                  {menu.submenus.map((sub) => (
                    <li key={sub.key}>
                      <NavLink to={pathOf(menu, sub)} onClick={onNavigate}>
                        {sub.label}
                        {sub.tebakan && <span className="badge-guess" title="Submenu usulan, belum dikonfirmasi">usulan</span>}
                      </NavLink>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )
        })}
      </nav>
    </aside>
  )
}
