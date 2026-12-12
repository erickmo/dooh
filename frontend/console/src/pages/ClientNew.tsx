import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import { Card, Field, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import type { Client } from '../types'

type Draft = { name: string; email: string; password: string }

// New client: a name, the sign-in email and a starting password. Give the password to the client.
export default function ClientNew() {
  const navigate = useNavigate()
  const [draft, setDraft] = useState<Draft>({ name: '', email: '', password: '' })
  const [errors, setErrors] = useState<Partial<Record<keyof Draft, string>>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  function set(key: keyof Draft, value: string) {
    setDraft((d) => ({ ...d, [key]: value }))
    setErrors((e) => ({ ...e, [key]: undefined }))
    setFormError(undefined)
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    const next: Partial<Record<keyof Draft, string>> = {}
    if (!draft.name.trim()) next.name = 'Give the client a name.'
    if (!draft.email.trim()) next.email = 'Enter the sign-in email.'
    if (draft.password.length < 8) next.password = 'Use at least 8 characters.'
    if (Object.keys(next).length) {
      setErrors(next)
      return
    }
    setBusy(true)
    setFormError(undefined)
    try {
      const c = await api<Client>('POST', '/console/clients', { name: draft.name.trim(), email: draft.email.trim(), password: draft.password })
      navigate(`/clients/${c.id}`, { replace: true })
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'Clients', to: '/clients' }, { label: 'New client' }]} />
      <PageHeader title="New client" />
      <form onSubmit={onSubmit} noValidate>
        <Card title="Client">
          <div className="form-fields">
            <Field label="Name" required error={errors.name}>
              <input className="ctl" value={draft.name} onChange={(e) => set('name', e.target.value)} />
            </Field>
            <Field label="Sign-in email" required error={errors.email} hint="The client signs in with this email.">
              <input className="ctl" type="email" autoComplete="off" value={draft.email} onChange={(e) => set('email', e.target.value)} />
            </Field>
            <Field label="Starting password" required error={errors.password} hint="At least 8 characters. Give it to the client.">
              <input className="ctl" type="text" autoComplete="off" value={draft.password} onChange={(e) => set('password', e.target.value)} />
            </Field>
          </div>
        </Card>
        {formError && <p className="error" role="alert">{formError}</p>}
        <div className="form-actions">
          <button type="button" className="btn-outline" onClick={() => navigate('/clients')}>Cancel</button>
          <button type="submit" className="btn-primary" disabled={busy}>Create client</button>
        </div>
      </form>
    </>
  )
}
