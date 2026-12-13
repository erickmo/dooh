import { useState, type FormEvent } from 'react'
import WizardDialog from '../components/WizardDialog'
import { Field } from '../components/ui'
import { api, errorText } from '../api'
import type { Client } from '../types'

type Draft = { name: string; email: string; password: string }

// New client: a popup with one step. Give the starting password to the client.
export default function NewClientDialog({ onCreated, onClose }: { onCreated: (c: Client) => void; onClose: () => void }) {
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
      onCreated(c)
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <WizardDialog
      open
      title="New client"
      steps={[{ label: 'Client details', hint: 'Name, sign-in email and a starting password.' }]}
      onDismiss={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Cancel</button>
          <button type="submit" form="new-client-form" className="btn-primary" disabled={busy}>Create client</button>
        </>
      }
    >
      <form id="new-client-form" onSubmit={onSubmit} noValidate>
        <div className="dialog-fields">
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
    </WizardDialog>
  )
}
