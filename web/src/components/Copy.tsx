import { useEffect, useState } from 'react'

export default function Copy({ text }: { text: string }) {
  const [done, setDone] = useState(false)
  useEffect(() => {
    if (!done) return
    const t = setTimeout(() => setDone(false), 1500)
    return () => clearTimeout(t)
  }, [done])

  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      setDone(true)
    } catch {
      setDone(false)
    }
  }

  return (
    <button type="button" className="ghost copy" onClick={copy} title="Copy to clipboard">
      {done ? 'Copied' : 'Copy'}
    </button>
  )
}
