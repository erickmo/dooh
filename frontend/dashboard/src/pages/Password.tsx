import { useState, type FormEvent } from 'react'
import Breadcrumbs from '../components/Breadcrumbs'
import { Card, Field, PageHeader } from '../components/ui'
import { api, errorText } from '../api'

// Change this client's own password. The current password must be right first.
export default function Password() {
  const [current, setCurrent] = useState('')
  const [password, setPassword] = useState('')
  const [again, setAgain] = useState('')
  const [error, setError] = useState<string>()
  const [saved, setSaved] = useState(false)
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setSaved(false)
    if (!current || !password) {
      setError('Enter your current password and a new one.')
      return
    }
    if (password.length < 8) {
      setError('The new password must be at least 8 characters.')
      return
    }
    if (password !== again) {
      setError('The new passwords do not match.')
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      await api('POST', '/account/password', { current, password })
      setCurrent('')
      setPassword('')
      setAgain('')
      setSaved(true)
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'Password' }]} />
      <PageHeader title="Change password" />
      <form onSubmit={onSubmit} noValidate>
        <Card title="Your password">
          <div className="form-fields">
            <Field label="Current password" error={error}>
              <input className="ctl" type="password" autoComplete="current-password" value={current} onChange={(e) => { setCurrent(e.target.value); setError(undefined) }} />
            </Field>
            <Field label="New password" hint="At least 8 characters.">
              <input className="ctl" type="password" autoComplete="new-password" value={password} onChange={(e) => { setPassword(e.target.value); setError(undefined) }} />
            </Field>
            <Field label="Type the new password again">
              <input className="ctl" type="password" autoComplete="new-password" value={again} onChange={(e) => { setAgain(e.target.value); setError(undefined) }} />
            </Field>
          </div>
        </Card>
        {saved && <p className="hint">Saved. Use the new password next time you sign in.</p>}
        <div className="form-actions">
          <button type="submit" className="btn-primary" disabled={busy}>Save password</button>
        </div>
      </form>
    </>
  )
}
