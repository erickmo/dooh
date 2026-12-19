import { useState, type FormEvent } from 'react'
import { LoadMessage } from '../components/AsyncCard'
import { Card, Field } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'

type Pack = { size_mb: number; price_per_month: number }
type StorageSettings = { free_storage_mb: number; video_cap_mb: number; packs: Pack[] }

// Storage for clients: the free storage each client gets, the largest video allowed, and the packs clients may buy.
// A pack is storage in MB for one month, at a price a month in rupiah. Saving replaces the whole list of packs.
export default function StorageCard() {
  const load = useLoad<StorageSettings>('/console/storage-settings')
  const [draft, setDraft] = useState<StorageSettings>()
  const [error, setError] = useState<string>()
  const [saved, setSaved] = useState(false)
  const [busy, setBusy] = useState(false)
  const shown = draft ?? load.data

  function edit(next: StorageSettings) {
    setDraft(next)
    setError(undefined)
    setSaved(false)
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!shown) return
    const problem = check(shown)
    if (problem) {
      setError(problem)
      return
    }
    setBusy(true)
    setError(undefined)
    setSaved(false)
    try {
      await api<StorageSettings>('PUT', '/console/storage-settings', shown)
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
      title="Storage quota"
      footer={
        <button type="submit" form="storage-form" className="btn-primary" disabled={busy || !load.data}>
          Save
        </button>
      }
    >
      {!shown && <LoadMessage state={load} failText="Could not load the storage settings." />}
      {shown && (
        <form id="storage-form" onSubmit={onSubmit} noValidate>
          <p className="muted">
            Pictures count by their size. Each client gets the free storage below, and can buy packs from its wallet for more. A video
            may not be larger than the video size cap (video upload comes later).
          </p>
          <Field label="Free storage for each client, in MB" hint="0 means no free storage. One MB is 1,048,576 bytes.">
            <input
              className="ctl"
              type="number"
              min={0}
              max={10000}
              inputMode="numeric"
              value={shown.free_storage_mb}
              onChange={(e) => edit({ ...shown, free_storage_mb: Number(e.target.value) })}
            />
          </Field>
          <Field label="Largest video allowed, in MB">
            <input
              className="ctl"
              type="number"
              min={1}
              max={10000}
              inputMode="numeric"
              value={shown.video_cap_mb}
              onChange={(e) => edit({ ...shown, video_cap_mb: Number(e.target.value) })}
            />
          </Field>
          <h3>Packs clients can buy</h3>
          {shown.packs.length === 0 && <p className="muted">No packs yet. Clients can use only the free storage.</p>}
          {shown.packs.map((p, i) => (
            <div className="row" key={i}>
              <input
                className="ctl"
                type="number"
                min={1}
                aria-label={`Pack ${i + 1} size in MB`}
                value={p.size_mb}
                onChange={(e) => edit({ ...shown, packs: shown.packs.map((x, j) => (j === i ? { ...x, size_mb: Number(e.target.value) } : x)) })}
              />
              <input
                className="ctl"
                type="number"
                min={1}
                aria-label={`Pack ${i + 1} price a month in rupiah`}
                value={p.price_per_month}
                onChange={(e) =>
                  edit({ ...shown, packs: shown.packs.map((x, j) => (j === i ? { ...x, price_per_month: Number(e.target.value) } : x)) })
                }
              />
              <button type="button" className="btn-outline" onClick={() => edit({ ...shown, packs: shown.packs.filter((_, j) => j !== i) })}>
                Remove
              </button>
            </div>
          ))}
          <button type="button" className="btn-outline" onClick={() => edit({ ...shown, packs: [...shown.packs, { size_mb: 100, price_per_month: 10000 }] })}>
            Add pack
          </button>
          {error && <p className="error" role="alert">{error}</p>}
          {saved && !error && <p className="test-ok" role="status">Saved.</p>}
        </form>
      )}
    </Card>
  )
}

// check returns the first problem with the settings, in words the developer can act on, or '' when all is well.
function check(s: StorageSettings): string {
  if (!Number.isInteger(s.free_storage_mb) || s.free_storage_mb < 0 || s.free_storage_mb > 10000) return 'Enter free storage from 0 to 10000 MB.'
  if (!Number.isInteger(s.video_cap_mb) || s.video_cap_mb < 1 || s.video_cap_mb > 10000) return 'Enter a video size cap from 1 to 10000 MB.'
  if (s.packs.length > 20) return 'Keep at most 20 packs.'
  for (const p of s.packs) {
    if (!Number.isInteger(p.size_mb) || p.size_mb < 1 || p.size_mb > 100000) return 'Each pack needs a size from 1 to 100000 MB.'
    if (!Number.isInteger(p.price_per_month) || p.price_per_month < 1 || p.price_per_month > 100000000) return 'Each pack needs a price from 1 to 100000000 rupiah a month.'
  }
  return ''
}
