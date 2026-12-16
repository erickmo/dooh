import { useState, type FormEvent } from 'react'
import Dialog from '../components/Dialog'
import { Field } from '../components/ui'
import { api, errorText } from '../api'
import { LoadMessage } from '../components/AsyncCard'
import { useLoad } from '../data/useLoad'
import type { Client, DashboardAddress } from '../types'

type Draft = { name: string; email: string; password: string }

// New client: a popup form. After it is created, the popup shows the sign-in details to give the client.
export default function NewClientDialog({ onCreated, onClose }: { onCreated: (c: Client) => void; onClose: () => void }) {
  const [draft, setDraft] = useState<Draft>({ name: '', email: '', password: '' })
  const [errors, setErrors] = useState<Partial<Record<keyof Draft, string>>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)
  // Set once the client exists. The password is shown here once, because the client page does not show it.
  const [done, setDone] = useState<{ client: Client; password: string }>()
  // The client dashboard address, shown once the client exists so the developer can give it out.
  const address = useLoad<DashboardAddress>('/console/dashboard-address')
  const savedAddress = address.data?.address ?? ''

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
      setDone({ client: c, password: draft.password })
      setBusy(false)
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  if (done) {
    return (
      <Dialog key="done" open title="Client created" onDismiss={() => onCreated(done.client)}>
        <p>Send these sign-in details to {done.client.name}.</p>
        <dl className="detail-grid">
          <dt>Sign-in email</dt>
          <dd>{done.client.email}</dd>
          <dt>Starting password</dt>
          <dd>{done.password}</dd>
        </dl>
        {address.error && <LoadMessage state={address} failText="Could not load the dashboard address." />}
        {address.data !== undefined &&
          (savedAddress ? (
            <p>
              Also give them the client dashboard web address:{' '}
              <a href={savedAddress} target="_blank" rel="noopener noreferrer">
                {savedAddress}
              </a>
            </p>
          ) : (
            <p className="muted">
              The client dashboard web address is not set yet.{' '}
              <a href="/dashboard?dialog=dashboard-address" target="_blank" rel="noopener noreferrer">
                Set it on the Dashboard page
              </a>{' '}
              (opens in a new tab). This popup stays open. After you save it there,{' '}
              <button type="button" className="btn-outline" onClick={() => address.reload()}>Check again</button>
            </p>
          ))}
        <p className="muted">You will not see this password again. If it is lost, use Change sign-in on the client page.</p>
        <div className="dialog-actions">
          <button type="button" className="btn-primary" onClick={() => onCreated(done.client)}>Open client</button>
        </div>
      </Dialog>
    )
  }

  return (
    <Dialog key="form" open title="New client" onDismiss={onClose}>
      <p className="muted">Name, sign-in email and a starting password. The client uses them to sign in to its own dashboard.</p>
      <form id="new-client-form" onSubmit={onSubmit} noValidate>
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
        {formError && <p className="error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="new-client-form" className="btn-primary" disabled={busy}>Create client</button>
      </div>
    </Dialog>
  )
}
