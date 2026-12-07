import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api, type GroupDetail } from '../api'
import Layout from '../components/Layout'
import type { User } from '../api'
import Copy from '../components/Copy'

export default function GroupView({ user, onLogout }: { user: User; onLogout: () => void }) {
  const { id } = useParams()
  const [group, setGroup] = useState<GroupDetail | null>(null)
  const [username, setUsername] = useState('')
  const [err, setErr] = useState('')
  const [token, setToken] = useState('')

  const load = useCallback(() => {
    api<GroupDetail>(`/api/groups/${id}`)
      .then(setGroup)
      .catch((e) => setErr((e as Error).message))
  }, [id])

  useEffect(() => {
    load()
  }, [load])

  async function addMember(e: FormEvent) {
    e.preventDefault()
    setErr('')
    try {
      await api(`/api/groups/${id}/members`, { method: 'POST', body: JSON.stringify({ username }) })
      setUsername('')
      load()
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  async function removeMember(userId: string) {
    setErr('')
    try {
      await api(`/api/groups/${id}/members/${userId}`, { method: 'DELETE' })
      load()
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  async function addDevice() {
    setErr('')
    try {
      const r = await api<{ token: string }>('/api/join-tokens', {
        method: 'POST',
        body: JSON.stringify({ owner_group_id: id }),
      })
      setToken(r.token)
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  return (
    <Layout user={user} onLogout={onLogout}>
      <p>
        <Link to="/groups">← Groups</Link>
      </p>
      <div className="row">
        <h2>{group?.name ?? 'Group'}</h2>
        <div className="spacer" />
        <button onClick={addDevice}>Add device to group</button>
      </div>

      {token && (
        <div className="card token">
          <p className="muted">Enroll a device into this group (expires in 24h):</p>
          <div className="cmd">
            <code>{`curl -fsSL ${location.origin}/install.sh | sudo bash -s -- --server ${location.origin} --token ${token}`}</code>
            <Copy
              text={`curl -fsSL ${location.origin}/install.sh | sudo bash -s -- --server ${location.origin} --token ${token}`}
            />
          </div>
          <button className="ghost" onClick={() => setToken('')}>Dismiss</button>
        </div>
      )}

      {err && <div className="error">{err}</div>}

      <h3>Members</h3>
      <form className="row" onSubmit={addMember}>
        <input placeholder="member username" value={username} onChange={(e) => setUsername(e.target.value)} />
        <button type="submit">Add member</button>
      </form>

      <div className="grid">
        {(group?.members ?? []).map((m) => (
          <div key={m.id} className="card">
            <div className="row">
              <strong>{m.username}</strong>
              <div className="spacer" />
              <button className="ghost" onClick={() => removeMember(m.id)}>Remove</button>
            </div>
            <p className="muted">
              {m.role}
              {m.id === group?.owner_id ? ' · owner' : ''}
            </p>
          </div>
        ))}
      </div>
    </Layout>
  )
}
