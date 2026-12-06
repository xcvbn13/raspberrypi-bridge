import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { api, type User } from '../api'

export default function Register({ onLogin }: { onLogin: (u: User) => void }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [err, setErr] = useState('')
  const nav = useNavigate()

  async function submit(e: FormEvent) {
    e.preventDefault()
    setErr('')
    try {
      const u = await api<User>('/api/auth/register', {
        method: 'POST',
        body: JSON.stringify({ username, password }),
      })
      onLogin(u)
      nav('/')
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  return (
    <div className="center">
      <form className="card auth" onSubmit={submit}>
        <h1>Create account</h1>
        <p className="muted">The first account becomes the admin.</p>
        <input placeholder="username (3-32 chars)" value={username} onChange={(e) => setUsername(e.target.value)} autoFocus />
        <input type="password" placeholder="password (min 8)" value={password} onChange={(e) => setPassword(e.target.value)} />
        {err && <div className="error">{err}</div>}
        <button type="submit">Create</button>
        <p className="muted">
          Have an account? <Link to="/login">Sign in</Link>
        </p>
      </form>
    </div>
  )
}
