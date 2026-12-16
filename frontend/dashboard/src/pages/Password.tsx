import { useState, type FormEvent } from 'react'
import Breadcrumbs from '../components/Breadcrumbs'
import Dialog from '../components/Dialog'
import { Field, PageHeader } from '../components/ui'
import { useDialogUrl } from '../data/dialogUrl'
import { api, errorText } from '../api'

// Change this client's own password. The page opens a form dialog (?dialog=change-password); the current password must be right first.
export default function Password() {
  const { dialog, open, close } = useDialogUrl()
  const [saved, setSaved] = useState(false)

  return (
    <>
      <Breadcrumbs items={[{ label: 'Password' }]} />
      <PageHeader
        title="Change password"
        subtitle="Type your current password first, then the new one."
        actions={
          <button type="button" className="btn-primary" onClick={() => { setSaved(false); open('change-password') }}>
            Change password
          </button>
        }
      />
      {saved && <p className="saved-note" role="status">Saved. Use the new password next time you sign in.</p>}
      {dialog === 'change-password' && (
        <PasswordDialog
          onSaved={() => {
            close()
            setSaved(true)
          }}
          onClose={close}
        />
      )}
    </>
  )
}

// One message per field: each one sits under the field it is about. The last one is for the whole form (for example a wrong current password from the server).
type Errors = { current?: string; password?: string; again?: string; form?: string }

function PasswordDialog({ onSaved, onClose }: { onSaved: () => void; onClose: () => void }) {
  const [current, setCurrent] = useState('')
  const [password, setPassword] = useState('')
  const [again, setAgain] = useState('')
  const [errors, setErrors] = useState<Errors>({})
  const [busy, setBusy] = useState(false)

  // Typing clears the message of that field and the whole-form message.
  function clear(key: keyof Errors) {
    setErrors((e) => ({ ...e, [key]: undefined, form: undefined }))
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    const next: Errors = {}
    if (!current) next.current = 'Enter your current password.'
    if (password.length < 8) next.password = 'The new password must be at least 8 characters.'
    if (password !== again) next.again = 'The new passwords do not match.'
    if (Object.keys(next).length) {
      setErrors(next)
      return
    }
    setBusy(true)
    setErrors({})
    try {
      await api('POST', '/account/password', { current, password })
      onSaved()
    } catch (err) {
      setErrors({ form: errorText(err) })
      setBusy(false)
    }
  }

  return (
    <Dialog open title="Change password" onDismiss={onClose}>
      <p className="muted">At least 8 characters.</p>
      <form id="password-form" onSubmit={onSubmit} noValidate>
        <div className="form-fields">
          <Field label="Current password" error={errors.current}>
            <input className="ctl" type="password" autoComplete="current-password" value={current} onChange={(e) => { setCurrent(e.target.value); clear('current') }} />
          </Field>
          <Field label="New password" hint="At least 8 characters." error={errors.password}>
            <input className="ctl" type="password" autoComplete="new-password" value={password} onChange={(e) => { setPassword(e.target.value); clear('password') }} />
          </Field>
          <Field label="Type the new password again" error={errors.again}>
            <input className="ctl" type="password" autoComplete="new-password" value={again} onChange={(e) => { setAgain(e.target.value); clear('again') }} />
          </Field>
        </div>
        {errors.form && <p className="error" role="alert">{errors.form}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="password-form" className="btn-primary" disabled={busy}>Save password</button>
      </div>
    </Dialog>
  )
}
