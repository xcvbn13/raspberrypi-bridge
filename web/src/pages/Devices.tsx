import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, type Device, type User } from '../api'
import Layout from '../components/Layout'
import Copy from '../components/Copy'

function ago(ts: string | null) {
  if (!ts) return 'never'
  const s = Math.max(0, (Date.now() - new Date(ts).getTime()) / 1000)
  if (s < 60) return `${Math.round(s)}s ago`
  if (s < 3600) return `${Math.round(s / 60)}m ago`
  if (s < 86400) return `${Math.round(s / 3600)}h ago`
  return `${Math.round(s / 86400)}d ago`
}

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

  const installCmd = token
    ? `curl -fsSL ${location.origin}/install.sh | sudo bash -s -- --server ${location.origin} --token ${token}`
    : ''
  const manualCmd = token ? `sudo rpibridge agent --server ${location.origin} --token ${token}` : ''

  return (
    <Layout user={user} onLogout={onLogout}>
      <div className="row">
        <div>
          <h2>Devices</h2>
          <p className="muted small">
            {devices.filter((d) => d.online).length} of {devices.length} online
          </p>
        </div>
        <div className="spacer" />
        <button onClick={addDevice}>Add device</button>
      </div>

      {token && (
        <div className="card token">
          <p className="muted">Run this on the Pi (expires in 24h):</p>
          <div className="cmd">
            <code>{installCmd}</code>
            <Copy text={installCmd} />
          </div>
          <p className="muted">…or enroll manually (restarts the agent; token is single-use):</p>
          <div className="cmd">
            <code>{manualCmd}</code>
            <Copy text={manualCmd} />
          </div>
          <button className="ghost" onClick={() => setToken('')}>Dismiss</button>
        </div>
      )}

      {err && <div className="error">{err}</div>}

      {devices.length === 0 ? (
        <div className="empty">
          <p>No devices yet.</p>
          <p className="muted">Click “Add device” and run the command on your Pi.</p>
        </div>
      ) : (
        <div className="grid">
          {devices.map((d) => (
            <div key={d.id} className="card device">
              <div className="row">
                <strong className="device-name">{d.name}</strong>
                <div className="spacer" />
                <span className={d.online ? 'pill on' : 'pill off'}>
                  <span className={d.online ? 'dot on' : 'dot off'} />
                  {d.online ? 'online' : 'offline'}
                </span>
              </div>
              <p className="muted small">{d.hostname || 'unknown host'} · {d.os || 'unknown os'}</p>
              <p className="muted small">last seen {ago(d.last_seen)}</p>
              <div className="row card-actions">
                {d.can_manage && (
                  <>
                    <button className="ghost" onClick={() => rename(d)}>Rename</button>
                    <button className="ghost danger" onClick={() => remove(d)}>Delete</button>
                  </>
                )}
                <div className="spacer" />
                <button disabled={!d.online} onClick={() => nav(`/devices/${d.id}`)}>
                  {d.online ? 'Connect' : 'Offline'}
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </Layout>
  )
}
