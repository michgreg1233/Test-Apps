import { useState } from 'react'
import { Outlet } from 'react-router-dom'
import { useAuth } from '../AuthContext'
import Icon from './Icon'
import Sidebar from './Sidebar'

export default function Layout() {
  const { user, logout } = useAuth()
  const [open, setOpen] = useState(false)

  return (
    <div className="layout">
      <a href="#konten" className="skip-link">Langsung ke konten</a>
      <Sidebar open={open} onNavigate={() => setOpen(false)} />
      {open && <div className="backdrop" aria-hidden="true" onClick={() => setOpen(false)} />}
      <div className="main">
        <header className="topbar">
          <button
            type="button"
            className="hamburger"
            aria-label={open ? 'Tutup menu' : 'Buka menu'}
            aria-expanded={open}
            onClick={() => setOpen((o) => !o)}
          >
            <Icon name="menu" size={22} />
          </button>
          <div className="spacer" />
          <span className="user-name" translate="no">
            {user?.name || user?.username}
            {user?.role_nama && <span className="role-tag">{user.role_nama}</span>}
          </span>
          <button type="button" className="btn-outline" onClick={logout}>Keluar</button>
        </header>
        <main className="content" id="konten" tabIndex={-1}>
          <Outlet />
        </main>
      </div>
    </div>
  )
}
