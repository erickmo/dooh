import { useState, type FormEvent } from 'react'
import { useNavigate, useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import Select from '../components/Select'
import { LoadMessage } from '../components/AsyncCard'
import { Card, Field, PageHeader } from '../components/ui'
import { api, ApiError, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import type { Connection, Design, Station } from '../types'

// Screen size presets. Custom shows the width and height fields.
const SIZES: { value: string; label: string; size?: [number, number] }[] = [
  { value: '1920x1080', label: 'Wide', size: [1920, 1080] },
  { value: '1080x1920', label: 'Tall', size: [1080, 1920] },
  { value: 'custom', label: 'Custom' },
]

// Promos per page for the grid design.
const ITEMS_PER_PAGE = [1, 2, 3, 4, 6, 8, 9, 12]

type Draft = {
  name: string
  size: string
  width: string
  height: string
  design: string
  connection_id: string
  slide_seconds: string
  refresh_seconds: string
  items_per_page: string
}

function startDraft(station: Station | undefined, designs: Design[]): Draft {
  if (!station) {
    return { name: '', size: '1920x1080', width: '1920', height: '1080', design: designs[0]?.id ?? '', connection_id: '', slide_seconds: '5', refresh_seconds: '300', items_per_page: '6' }
  }
  const preset = SIZES.find((p) => p.size?.[0] === station.width && p.size?.[1] === station.height)
  return {
    name: station.name,
    size: preset?.value ?? 'custom',
    width: String(station.width),
    height: String(station.height),
    design: station.design,
    connection_id: String(station.connection_id),
    slide_seconds: String(station.slide_seconds),
    refresh_seconds: String(station.refresh_seconds),
    items_per_page: String(station.items_per_page),
  }
}

// One form for new and edit. Field errors from a 422 show under their control.
function StationForm({ station, designs, connections }: { station?: Station; designs: Design[]; connections: Connection[] }) {
  const navigate = useNavigate()
  const [draft, setDraft] = useState(() => startDraft(station, designs))
  const [errors, setErrors] = useState<Record<string, string | undefined>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  // Typing clears the old error, so the message does not stay after the fix.
  const set = (key: keyof Draft, value: string) => {
    setDraft((d) => ({ ...d, [key]: value }))
    setErrors((e) => ({ ...e, [key]: undefined }))
    setFormError(undefined)
  }

  // A preset fills in the width and height. Custom keeps whatever is typed.
  function pickSize(value: string) {
    const preset = SIZES.find((p) => p.value === value)
    setDraft((d) => (preset?.size ? { ...d, size: value, width: String(preset.size[0]), height: String(preset.size[1]) } : { ...d, size: value }))
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    setFormError(undefined)
    const body = {
      name: draft.name.trim(),
      design: draft.design,
      width: Number(draft.width),
      height: Number(draft.height),
      connection_id: draft.connection_id ? Number(draft.connection_id) : null,
      slide_seconds: Number(draft.slide_seconds),
      refresh_seconds: Number(draft.refresh_seconds),
      items_per_page: Number(draft.items_per_page),
    }
    try {
      const saved = station
        ? await api<Station>('PUT', `/admin/stations/${station.id}`, body)
        : await api<Station>('POST', '/admin/stations', body)
      navigate(`/stations/${saved.id}`)
    } catch (err) {
      if (err instanceof ApiError && Object.keys(err.fields).length > 0) setErrors(err.fields)
      else setFormError(errorText(err))
      setBusy(false)
    }
  }

  const back = station ? `/stations/${station.id}` : '/stations'

  return (
    <form onSubmit={onSubmit} noValidate>
      <div className="detail-cards">
        <Card title="Screen">
          <div className="form-fields">
            <Field label="Name" required error={errors.name}>
              <input className="ctl" value={draft.name} onChange={(e) => set('name', e.target.value)} />
            </Field>
            <Field label="Screen size" error={errors.width ?? errors.height}>
              <Select options={SIZES} value={draft.size} onChange={pickSize} searchable={false} ariaLabel="Screen size" invalid={!!(errors.width ?? errors.height)} />
            </Field>
            {draft.size === 'custom' && (
              <>
                <Field label="Width (pixels)" hint="320 to 7680" error={errors.width}>
                  <input className="ctl" type="number" inputMode="numeric" value={draft.width} onChange={(e) => set('width', e.target.value)} />
                </Field>
                <Field label="Height (pixels)" hint="320 to 4320" error={errors.height}>
                  <input className="ctl" type="number" inputMode="numeric" value={draft.height} onChange={(e) => set('height', e.target.value)} />
                </Field>
              </>
            )}
          </div>
        </Card>
        <Card title="Content">
          <div className="form-fields">
            <Field label="Design" required error={errors.design}>
              <Select
                options={designs.map((d) => ({ value: d.id, label: d.name }))}
                value={draft.design}
                onChange={(v) => set('design', v)}
                ariaLabel="Design"
                invalid={!!errors.design}
              />
            </Field>
            <Field label="Data connection" required error={errors.connection_id}>
              <Select
                options={connections.map((c) => ({ value: String(c.id), label: c.name }))}
                value={draft.connection_id}
                onChange={(v) => set('connection_id', v)}
                placeholder="Pick one"
                ariaLabel="Data connection"
                invalid={!!errors.connection_id}
              />
            </Field>
            {draft.design === 'grid' && (
              <Field label="Items per page" hint="Promos shown together on each page. Pages change every slide time." error={errors.items_per_page}>
                <Select
                  options={ITEMS_PER_PAGE.map((n) => ({ value: String(n), label: String(n) }))}
                  value={draft.items_per_page}
                  onChange={(v) => set('items_per_page', v)}
                  searchable={false}
                  ariaLabel="Items per page"
                  invalid={!!errors.items_per_page}
                />
              </Field>
            )}
          </div>
        </Card>
        <Card title="Timing">
          <div className="form-fields">
            <Field label="Seconds per slide" hint="2 to 120" error={errors.slide_seconds}>
              <input className="ctl" type="number" inputMode="numeric" value={draft.slide_seconds} onChange={(e) => set('slide_seconds', e.target.value)} />
            </Field>
            <Field label="Refresh every (seconds)" hint="How often the screen checks for new promos. 30 to 3600." error={errors.refresh_seconds}>
              <input className="ctl" type="number" inputMode="numeric" value={draft.refresh_seconds} onChange={(e) => set('refresh_seconds', e.target.value)} />
            </Field>
          </div>
        </Card>
      </div>
      {formError && <p className="error" role="alert">{formError}</p>}
      <div className="form-actions">
        <button type="button" className="btn-outline" onClick={() => navigate(back)}>Cancel</button>
        <button type="submit" className="btn-primary" disabled={busy}>Save</button>
      </div>
    </form>
  )
}

// New station: the form needs the designs and the connections.
export function StationNewPage() {
  const designs = useLoad<Design[]>('/admin/designs')
  const connections = useLoad<Connection[]>('/admin/connections')
  return (
    <>
      <Breadcrumbs items={[{ label: 'Stations', to: '/stations' }, { label: 'New station' }]} />
      <PageHeader title="New station" />
      {designs.data && connections.data ? (
        <StationForm designs={designs.data} connections={connections.data} />
      ) : (
        <LoadMessage state={designs.data ? connections : designs} />
      )}
    </>
  )
}

// Edit station: the form starts from the saved station.
export function StationEditPage() {
  const { id } = useParams()
  const station = useLoad<Station>(`/admin/stations/${id}`)
  const designs = useLoad<Design[]>('/admin/designs')
  const connections = useLoad<Connection[]>('/admin/connections')
  return (
    <>
      <Breadcrumbs items={[{ label: 'Stations', to: '/stations' }, { label: station.data?.name ?? 'Screen', to: `/stations/${id}` }, { label: 'Edit' }]} />
      <PageHeader title="Edit station" subtitle={station.data?.name} />
      {station.data && designs.data && connections.data ? (
        <StationForm key={id} station={station.data} designs={designs.data} connections={connections.data} />
      ) : (
        <LoadMessage state={!station.data ? station : !designs.data ? designs : connections} />
      )}
    </>
  )
}
