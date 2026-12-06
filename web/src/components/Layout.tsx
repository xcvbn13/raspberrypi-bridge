import type { ReactNode } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { api } from '../api'

export default function Layout({ children, onLogout }: { children: ReactNode; onLogout?: () => void }) {
  const nav = useNavigate()
  async function logout() {
    await api('/api/auth/logout', { method: 'POST' }).catch(() => {})
    onLogout?.()
    nav('/login')
  }
  return (
    <div className="page">
      <header className="bar">
        <strong>RaspBerryPi-Bridge</strong>
        <Link to="/">Devices</Link>
        <Link to="/groups">Groups</Link>
        <div className="spacer" />
        {onLogout && (
          <button className="ghost" onClick={logout}>
            Sign out
          </button>
        )}
      </header>
      <main className="pagebody">{children}</main>
    </div>
  )
}
