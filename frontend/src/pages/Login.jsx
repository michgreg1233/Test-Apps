import { useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'
import { canOpenPath, homePath } from '../access'
import { useAuth } from '../AuthContext'

export default function Login() {
  const { user, login } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const from = location.state?.from?.pathname || '/'
  // Kembali ke halaman sebelumnya hanya bila role user ini boleh membukanya.
  const target = (u) => (from !== '/' && canOpenPath(u, from) ? from : homePath(u))
  if (user) return <Navigate to={target(user)} replace />

  const onSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSubmitting(true)
    try {
      const u = await login(username, password)
      navigate(target(u), { replace: true })
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="login-page">
      <form className="login-card" onSubmit={onSubmit} aria-labelledby="login-judul">
        <img className="login-logo" src={`${import.meta.env.BASE_URL}logo-koperasi.jpg`} alt="Logo Koperasi Cempaka Bahtera Digdaya" />
        {/* <h1 id="login-judul">Koperasi Cempaka Bahtera Digdaya</h1> */}
        <p className="muted">Masuk untuk melanjutkan ke aplikasi tim pusat</p>
        {error && <div className="alert" role="alert">{error}</div>}
        <label>
          Username
          <input
            name="username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            autoFocus
            required
          />
        </label>
        <label>
          Kata sandi
          <input name="password" type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" required />
        </label>
        <button type="submit" className="btn-primary" disabled={submitting} aria-busy={submitting}>
          {submitting ? 'Memproses…' : 'Masuk'}
        </button>
      </form>
    </div>
  )
}
