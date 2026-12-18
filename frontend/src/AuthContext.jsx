import { createContext, useContext, useEffect, useState } from 'react'
import { api } from './api'
import { terapkanWarna } from './tema'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)

  // Warna sidebar mengikuti pilihan user yang sedang login (dipakai ulang saat login lagi).
  useEffect(() => {
    terapkanWarna(user?.warna_sidebar)
  }, [user?.warna_sidebar])

  useEffect(() => {
    api
      .me()
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setLoading(false))
  }, [])

  const login = async (username, password) => {
    const u = await api.login(username, password)
    setUser(u)
    return u
  }

  const logout = async () => {
    await api.logout().catch(() => {})
    setUser(null)
  }

  return (
    <AuthContext.Provider value={{ user, loading, login, logout, setUser }}>
      {children}
    </AuthContext.Provider>
  )
}

// eslint-disable-next-line react-refresh/only-export-components
export const useAuth = () => useContext(AuthContext)
