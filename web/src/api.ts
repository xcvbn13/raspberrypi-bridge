export type User = { id: string; username: string; role: string }
export type Device = {
  id: string
  name: string
  hostname: string
  os: string
  online: boolean
  last_seen: string | null
  can_manage: boolean
}
export type Group = { id: string; name: string; owner_id: string; members: number }
export type GroupMember = { id: string; username: string; role: string }
export type GroupDetail = { id: string; name: string; owner_id: string; members: GroupMember[] }
export type FSEntry = { name: string; dir: boolean; size: number; mtime: number }

export async function api<T = any>(path: string, opts: RequestInit = {}): Promise<T> {
  const res = await fetch(path, {
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    ...opts,
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error || res.statusText)
  }
  if (res.status === 204) return null as T
  return res.json()
}
