import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { api, type Group } from '../api'
import Layout from '../components/Layout'
import type { User } from '../api'

export default function Groups({ user, onLogout }: { user: User; onLogout: () => void }) {
  const [groups, setGroups] = useState<Group[]>([])
  const [name, setName] = useState('')
  const [err, setErr] = useState('')

  const load = useCallback(() => {
    api<Group[]>('/api/groups')
      .then(setGroups)
      .catch((e) => setErr((e as Error).message))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function create(e: FormEvent) {
    e.preventDefault()
    setErr('')
    try {
      await api('/api/groups', { method: 'POST', body: JSON.stringify({ name }) })
      setName('')
      load()
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  return (
    <Layout user={user} onLogout={onLogout}>
      <div className="row">
        <h2>Groups</h2>
      </div>
      <p className="muted">Devices enrolled in a group are reachable by every member.</p>

      <form className="row" onSubmit={create}>
        <input placeholder="new group name" value={name} onChange={(e) => setName(e.target.value)} />
        <button type="submit">Create</button>
      </form>

      {err && <div className="error">{err}</div>}

      {(groups ?? []).length === 0 ? (
        <p className="muted">No groups yet.</p>
      ) : (
        <div className="grid">
          {groups.map((g) => (
            <Link key={g.id} to={`/groups/${g.id}`} className="card device">
              <strong>{g.name}</strong>
              <p className="muted">{g.members} member{g.members === 1 ? '' : 's'}</p>
            </Link>
          ))}
        </div>
      )}
    </Layout>
  )
}
