import { useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import RFB from '@novnc/novnc'
import { api, type Device } from '../api'

export default function DeviceView() {
  const { id } = useParams()
  const [device, setDevice] = useState<Device | null>(null)
  const [status, setStatus] = useState('loading')
  const screen = useRef<HTMLDivElement>(null)

  useEffect(() => {
    api<Device[]>('/api/devices')
      .then((list) => {
        const d = list.find((x) => x.id === id) || null
        setDevice(d)
        setStatus(d ? (d.online ? 'connecting' : 'offline') : 'not found')
      })
      .catch((e) => setStatus((e as Error).message))
  }, [id])

  useEffect(() => {
    if (!device?.online || !screen.current) return
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    const url = `${proto}://${location.host}/api/devices/${id}/vnc`
    const rfb = new RFB(screen.current, url)
    rfb.scaleViewport = true
    rfb.addEventListener('connect', () => setStatus('connected'))
    rfb.addEventListener('disconnect', (e: any) =>
      setStatus('disconnected' + (e.detail?.reason ? `: ${e.detail.reason}` : '')),
    )
    return () => rfb.disconnect()
  }, [device?.online, id])

  return (
    <div className="page">
      <header className="bar">
        <Link to="/">← Back</Link>
        <strong>{device?.name ?? 'Device'}</strong>
        <div className="spacer" />
        <Link to={`/devices/${id}/terminal`}>Terminal</Link>
        <Link to={`/devices/${id}/files`}>Files</Link>
        <span className="muted">{status}</span>
      </header>
      <div className="screen" ref={screen} />
    </div>
  )
}
