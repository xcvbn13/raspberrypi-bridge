import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { api, type User } from '../api'
import Layout from '../components/Layout'

export default function Users({ user, onLogout }: { user: User; onLogout: () => void }) {
  const [users, setUsers] = useState<User[]>([])
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState('user')
  const [err, setErr] = useState('')
  const [msg, setMsg] = useState('')

  const load = useCallback(() => {
    api<User[]>('/api/users')
      .then(setUsers)
      .catch((e) => setErr((e as Error).message))
  }, [])

  useEffect(load, [load])

  async function create(e: FormEvent) {
    e.preventDefault()
    setErr('')
    setMsg('')
    try {
      await api('/api/users', { method: 'POST', body: JSON.stringify({ username, password, role }) })
      setUsername('')
      setPassword('')
      setRole('user')
      setMsg('Account created')
      load()
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  async function resetPassword(u: User) {
    setErr('')
    setMsg('')
    const pw = prompt(`New password for "${u.username}" (min 8):`)
    if (!pw) return
    try {
      await api(`/api/users/${u.id}/password`, { method: 'POST', body: JSON.stringify({ password: pw }) })
      setMsg(`Password reset for ${u.username}`)
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  async function remove(u: User) {
    setErr('')
    setMsg('')
    if (!confirm(`Delete "${u.username}"? Their personal devices, groups and sessions are removed too.`)) return
    try {
      await api(`/api/users/${u.id}`, { method: 'DELETE' })
      setMsg(`Deleted ${u.username}`)
      load()
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  return (
    <Layout user={user} onLogout={onLogout}>
      <h2>Users</h2>
      <p className="muted">Registration is closed. Create accounts here and share the credentials.</p>

      <form className="card row" onSubmit={create}>
        <input placeholder="username" value={username} onChange={(e) => setUsername(e.target.value)} />
        <input type="password" placeholder="password (min 8)" value={password} onChange={(e) => setPassword(e.target.value)} />
        <select value={role} onChange={(e) => setRole(e.target.value)}>
          <option value="user">user</option>
          <option value="admin">admin</option>
        </select>
        <button type="submit">Create</button>
      </form>

      {err && <div className="error">{err}</div>}
      {msg && <div className="success">{msg}</div>}

      <div className="grid">
        {users.map((u) => (
          <div key={u.id} className="card">
            <div className="row">
              <strong>{u.username}</strong>
              <div className="spacer" />
              <span className="muted">{u.role}</span>
            </div>
            <div className="row">
              <button className="ghost" onClick={() => resetPassword(u)}>Reset password</button>
              {u.id !== user.id && (
                <button className="ghost danger" onClick={() => remove(u)}>Delete</button>
              )}
            </div>
          </div>
        ))}
      </div>
    </Layout>
  )
}
