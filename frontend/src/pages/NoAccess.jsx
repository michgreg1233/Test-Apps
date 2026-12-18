import { Link } from 'react-router-dom'
import { homePath } from '../access'
import { useAuth } from '../AuthContext'

export default function NoAccess() {
  const { user } = useAuth()
  return (
    <section>
      <h2>Tidak punya akses</h2>
      <div className="card empty">
        Role Anda (<b>{user?.role_nama || user?.role}</b>) tidak punya akses ke halaman ini.
        <p><Link to={homePath(user)}>Kembali ke halaman awal</Link></p>
      </div>
    </section>
  )
}
