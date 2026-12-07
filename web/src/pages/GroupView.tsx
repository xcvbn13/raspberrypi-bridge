import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api, type Device, type GroupDetail } from '../api'
import Layout from '../components/Layout'
import type { User } from '../api'
import Copy from '../components/Copy'

export default function GroupView({ user, onLogout }: { user: User; onLogout: () => void }) {
  const { id } = useParams()
  const [group, setGroup] = useState<GroupDetail | null>(null)
  const [username, setUsername] = useState('')
  const [err, setErr] = useState('')
  const [token, setToken] = useState('')
  const [devices, setDevices] = useState<Device[]>([])
  const [deviceID, setDeviceID] = useState('')

  const load = useCallback(() => {
    Promise.all([api<GroupDetail>(`/api/groups/${id}`), api<Device[]>('/api/devices')])
      .then(([g, ds]) => {
        setGroup(g)
        setDevices(ds)
      })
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

  async function addExistingDevice() {
    if (!deviceID) return
    setErr('')
    try {
      await api(`/api/groups/${id}/devices`, {
        method: 'POST',
        body: JSON.stringify({ device_id: deviceID }),
      })
      setDeviceID('')
      load()
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  const personal = devices.filter((d) => d.owner_user_id === user.id && d.owner_user_id !== '')

  return (
    <Layout user={user} onLogout={onLogout}>
      <p>
        <Link to="/groups">← Groups</Link>
      </p>
      <div className="row">
        <h2>{group?.name ?? 'Group'}</h2>
        <div className="spacer" />
        <button onClick={addDevice}>Enroll new device</button>
      </div>

      {personal.length > 0 && (
        <div className="card" style={{ marginTop: 16 }}>
          <p className="muted">Add a device you already enrolled into this group:</p>
          <div className="row">
            <select value={deviceID} onChange={(e) => setDeviceID(e.target.value)}>
              <option value="">Select a device…</option>
              {personal.map((d) => (
                <option key={d.id} value={d.id}>
                  {d.name} ({d.online ? 'online' : 'offline'})
                </option>
              ))}
            </select>
            <button disabled={!deviceID} onClick={addExistingDevice}>Add to group</button>
          </div>
          <p className="muted small">Group members get access to this device.</p>
        </div>
      )}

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
