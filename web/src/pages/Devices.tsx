import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, type Device, type User } from '../api'
import Layout from '../components/Layout'

export default function Devices({ user, onLogout }: { user: User; onLogout: () => void }) {
  const [devices, setDevices] = useState<Device[]>([])
  const [err, setErr] = useState('')
  const [token, setToken] = useState('')
  const nav = useNavigate()

  const load = useCallback(() => {
    api<Device[]>('/api/devices')
      .then(setDevices)
      .catch((e) => setErr((e as Error).message))
  }, [])

  useEffect(() => {
    load()
    const t = setInterval(load, 5000)
    return () => clearInterval(t)
  }, [load])

  async function addDevice() {
    setErr('')
    try {
      const r = await api<{ token: string }>('/api/join-tokens', { method: 'POST', body: '{}' })
      setToken(r.token)
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  async function rename(d: Device) {
    setErr('')
    const name = prompt('Device name', d.name)?.trim()
    if (!name || name === d.name) return
    try {
      await api(`/api/devices/${d.id}`, { method: 'PATCH', body: JSON.stringify({ name }) })
      load()
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  async function remove(d: Device) {
    setErr('')
    if (!confirm(`Delete "${d.name}"? The Pi has to be enrolled again to reconnect.`)) return
    try {
      await api(`/api/devices/${d.id}`, { method: 'DELETE' })
      load()
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  return (
    <Layout user={user} onLogout={onLogout}>
      <div className="row">
        <h2>Devices</h2>
        <div className="spacer" />
        <span className="muted">{user.username}</span>
        <button onClick={addDevice}>Add device</button>
      </div>

      {token && (
        <div className="card token">
          <p className="muted">Run this on the Pi (expires in 24h):</p>
          <code>curl -fsSL {location.origin}/install.sh | sudo bash -s -- --server {location.origin} --token {token}</code>
          <p className="muted">…or enroll manually (restarts the agent; token is single-use):</p>
          <code>sudo rpibridge agent --server {location.origin} --token {token}</code>
          <button className="ghost" onClick={() => setToken('')}>Dismiss</button>
        </div>
      )}

      {err && <div className="error">{err}</div>}

      {devices.length === 0 ? (
        <p className="muted">No devices yet. Click “Add device”.</p>
      ) : (
        <div className="grid">
          {devices.map((d) => (
            <div key={d.id} className="card device">
              <div className="row">
                <span className={d.online ? 'dot on' : 'dot off'} />
                <strong>{d.name}</strong>
                <div className="spacer" />
                {d.can_manage && (
                  <>
                    <button className="ghost" onClick={() => rename(d)}>Rename</button>
                    <button className="ghost danger" onClick={() => remove(d)}>Delete</button>
                  </>
                )}
              </div>
              <p className="muted">{d.hostname} · {d.os}</p>
              <button disabled={!d.online} onClick={() => nav(`/devices/${d.id}`)}>
                {d.online ? 'Connect' : 'Offline'}
              </button>
            </div>
          ))}
        </div>
      )}
    </Layout>
  )
}
