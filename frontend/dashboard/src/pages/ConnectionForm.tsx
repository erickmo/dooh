import { useState, type FormEvent } from 'react'
import { useNavigate, useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import Select from '../components/Select'
import { LoadMessage } from '../components/AsyncCard'
import { Card, Field, PageHeader } from '../components/ui'
import { api, ApiError, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { TYPE_OPTIONS } from '../connectionTypes'
import type { Connection } from '../types'

type Draft = {
  name: string
  type: string
  base_url: string
  api_key: string
  api_secret: string
  price_list: string
  company: string
}

function startDraft(c: Connection | undefined): Draft {
  if (!c) return { name: '', type: 'erpnext', base_url: '', api_key: '', api_secret: '', price_list: '', company: '' }
  return { name: c.name, type: c.type, base_url: c.base_url, api_key: '', api_secret: '', price_list: c.price_list ?? '', company: c.company ?? '' }
}

// One form for new and edit. On edit, a blank key or secret keeps the saved one.
function ConnectionForm({ connection }: { connection?: Connection }) {
  const navigate = useNavigate()
  const [draft, setDraft] = useState(() => startDraft(connection))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  const set = (key: keyof Draft, value: string) => setDraft((d) => ({ ...d, [key]: value }))
  const saved = connection?.has_key ? 'Saved. Leave blank to keep it.' : undefined

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    setFormError(undefined)
    const body = {
      name: draft.name.trim(),
      type: draft.type,
      base_url: draft.base_url.trim(),
      api_key: draft.api_key,
      api_secret: draft.api_secret,
      price_list: draft.price_list.trim(),
      company: draft.company.trim(),
    }
    try {
      const result = connection
        ? await api<Connection>('PUT', `/admin/connections/${connection.id}`, body)
        : await api<Connection>('POST', '/admin/connections', body)
      navigate(`/connections/${result.id}`)
    } catch (err) {
      if (err instanceof ApiError && Object.keys(err.fields).length > 0) setErrors(err.fields)
      else setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <form onSubmit={onSubmit} noValidate>
      <div className="detail-cards">
        <Card title="Connection">
          <div className="form-fields">
            <Field label="Name" required error={errors.name}>
              <input className="ctl" value={draft.name} onChange={(e) => set('name', e.target.value)} />
            </Field>
            <Field label="Type" required error={errors.type}>
              <Select options={TYPE_OPTIONS} value={draft.type} onChange={(v) => set('type', v)} searchable={false} ariaLabel="Type" invalid={!!errors.type} />
            </Field>
            <Field label="Address" required full error={errors.base_url} hint="The web address of the ERPNext server, for example https://erp.example.com">
              <input className="ctl" type="url" value={draft.base_url} onChange={(e) => set('base_url', e.target.value)} />
            </Field>
          </div>
        </Card>
        <Card title="Access">
          <div className="form-fields">
            <Field label="API key" required={!connection} error={errors.api_key} hint={saved}>
              <input className="ctl" type="password" autoComplete="off" value={draft.api_key} onChange={(e) => set('api_key', e.target.value)} />
            </Field>
            <Field label="API secret" required={!connection} error={errors.api_secret} hint={saved}>
              <input className="ctl" type="password" autoComplete="off" value={draft.api_secret} onChange={(e) => set('api_secret', e.target.value)} />
            </Field>
          </div>
        </Card>
        <Card title="Data">
          <div className="form-fields">
            <Field label="Price list" error={errors.price_list}>
              <input className="ctl" value={draft.price_list} onChange={(e) => set('price_list', e.target.value)} />
            </Field>
            <Field label="Company" error={errors.company}>
              <input className="ctl" value={draft.company} onChange={(e) => set('company', e.target.value)} />
            </Field>
          </div>
        </Card>
      </div>
      {formError && <p className="error" role="alert">{formError}</p>}
      <div className="form-actions">
        <button type="button" className="btn-outline" onClick={() => navigate(connection ? `/connections/${connection.id}` : '/connections')}>Cancel</button>
        <button type="submit" className="btn-primary" disabled={busy}>Save</button>
      </div>
    </form>
  )
}

export function ConnectionNewPage() {
  return (
    <>
      <Breadcrumbs items={[{ label: 'Connections', to: '/connections' }, { label: 'New connection' }]} />
      <PageHeader title="New connection" />
      <ConnectionForm />
    </>
  )
}

export function ConnectionEditPage() {
  const { id } = useParams()
  const connection = useLoad<Connection>(`/admin/connections/${id}`)
  return (
    <>
      <Breadcrumbs items={[{ label: 'Connections', to: '/connections' }, { label: connection.data?.name ?? 'Connection', to: `/connections/${id}` }, { label: 'Edit' }]} />
      <PageHeader title="Edit connection" subtitle={connection.data?.name} />
      {connection.data ? <ConnectionForm key={id} connection={connection.data} /> : <LoadMessage state={connection} />}
    </>
  )
}
