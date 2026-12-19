import { useState, type FormEvent } from 'react'
import Dialog from '../components/Dialog'
import { Field } from '../components/ui'
import { api, errorText } from '../api'
import type { MailSettings } from '../types'

type Draft = { host: string; port: string; username: string; from: string; password: string }
type Problems = Partial<Record<keyof Draft, string>>

// Client-side checks that copy the server rules. The server checks again and sends its first problem, which shows at the top of the form.
function problems(d: Draft): Problems {
  const next: Problems = {}
  if (!/^[A-Za-z0-9.-]{1,255}$/.test(d.host)) next.host = 'Use the host name only, for example smtp.example.com.'
  const port = Number(d.port)
  if (!Number.isInteger(port) || port < 1 || port > 65535) next.port = 'Use a number from 1 to 65535. Usually 587.'
  if (d.username.length > 255) next.username = 'Use 255 characters or fewer.'
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(d.from) || d.from.length > 255) next.from = 'Enter a valid address, for example noreply@example.com.'
  if (d.password.length > 256 || /[\r\n]/.test(d.password)) next.password = 'Use 256 characters or fewer, on one line.'
  return next
}

// Change mail server: a popup form. An empty password keeps the saved one.
export default function MailSettingsDialog({ settings, onSaved, onClose }: { settings: MailSettings; onSaved: () => void; onClose: () => void }) {
  const [draft, setDraft] = useState<Draft>({
    host: settings.host,
    port: settings.configured ? String(settings.port) : '587',
    username: settings.username,
    from: settings.from,
    password: '',
  })
  const [errors, setErrors] = useState<Problems>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  function set(key: keyof Draft, value: string) {
    setDraft((d) => ({ ...d, [key]: value }))
    setErrors((e) => ({ ...e, [key]: undefined }))
    setFormError(undefined)
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    const body: Draft = {
      host: draft.host.trim(),
      port: draft.port.trim(),
      username: draft.username.trim(),
      from: draft.from.trim(),
      password: draft.password,
    }
    const next = problems(body)
    if (Object.keys(next).length) {
      setErrors(next)
      return
    }
    setBusy(true)
    setFormError(undefined)
    try {
      await api<MailSettings>('PUT', '/console/mail', { ...body, port: Number(body.port) })
      onSaved()
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog open title="Change mail server" onDismiss={onClose}>
      <p className="muted">The mail server that sends sign-up confirm links. The password is never shown again.</p>
      <form id="mail-form" onSubmit={onSubmit} noValidate>
        <div className="form-fields">
          <Field label="Server" required full error={errors.host} hint="The host name of the mail server, for example smtp.example.com.">
            <input className="ctl" autoComplete="off" value={draft.host} onChange={(e) => set('host', e.target.value)} />
          </Field>
          <Field label="Port" required error={errors.port} hint="Usually 587.">
            <input className="ctl" inputMode="numeric" autoComplete="off" value={draft.port} onChange={(e) => set('port', e.target.value)} />
          </Field>
          <Field label="User name" error={errors.username} hint="Leave empty if the server needs no sign-in.">
            <input className="ctl" autoComplete="off" value={draft.username} onChange={(e) => set('username', e.target.value)} />
          </Field>
          <Field label="Sender address" required full error={errors.from} hint="The address confirm emails come from.">
            <input className="ctl" type="email" autoComplete="off" value={draft.from} onChange={(e) => set('from', e.target.value)} />
          </Field>
          <Field label="Password" error={errors.password} hint="Leave empty if the server needs no sign-in, or to keep the saved password.">
            <input
              className="ctl"
              type="password"
              autoComplete="new-password"
              placeholder={settings.password_saved ? 'Leave empty to keep the saved password' : undefined}
              value={draft.password}
              onChange={(e) => set('password', e.target.value)}
            />
          </Field>
        </div>
        {formError && <p className="error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="mail-form" className="btn-primary" disabled={busy}>Save</button>
      </div>
    </Dialog>
  )
}
