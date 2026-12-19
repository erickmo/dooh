import { useState, type FormEvent } from 'react'
import { LoadMessage } from '../components/AsyncCard'
import { Card, Field } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import type { FreeScreens } from '../types'

// How many screens a self-signed client may have. It applies to every self-signed client. The developer's own clients have no limit.
export default function FreeScreensCard() {
  const load = useLoad<FreeScreens>('/console/free-screens')
  const [draft, setDraft] = useState<string>()
  const [error, setError] = useState<string>()
  const [saved, setSaved] = useState(false)
  const [busy, setBusy] = useState(false)
  const shown = draft ?? (load.data ? String(load.data.free_screens) : '')

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    const n = Number(shown)
    if (!Number.isInteger(n) || n < 1 || n > 1000) {
      setError('Enter a number of screens from 1 to 1000.')
      return
    }
    setBusy(true)
    setError(undefined)
    setSaved(false)
    try {
      await api<FreeScreens>('PUT', '/console/free-screens', { free_screens: n })
      setDraft(undefined)
      setSaved(true)
      load.reload()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card
      title="Free screens"
      footer={
        <button type="submit" form="free-screens-form" className="btn-primary" disabled={busy || !load.data}>
          Save
        </button>
      }
    >
      {!load.data && <LoadMessage state={load} failText="Could not load the free screens." />}
      {load.data && (
        <form id="free-screens-form" onSubmit={onSubmit} noValidate>
          <p className="muted">
            How many screens a client who signed up can add. Clients the developer made have no limit. Past this number, the client sees a message to ask for more screens.
          </p>
          <Field label="Screens free for new clients" hint="1 means one screen only. Use 2 or more to allow more.">
            <input
              className="ctl"
              type="number"
              min={1}
              max={1000}
              inputMode="numeric"
              value={shown}
              onChange={(e) => {
                setDraft(e.target.value)
                setError(undefined)
                setSaved(false)
              }}
            />
          </Field>
          {error && <p className="error" role="alert">{error}</p>}
          {saved && !error && <p className="test-ok" role="status">Saved.</p>}
        </form>
      )}
    </Card>
  )
}
