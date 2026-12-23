import { useState, type FormEvent } from 'react'
import { Check, CircleCheck, Eye, EyeOff, KeyRound } from 'lucide-react'
import { api, errorText } from '../api'
import { setToken } from '../auth'
import { Button, Dialog, FormField, Icon, TextInput } from '../kit'
import { t } from '../i18n'

// One message per field: each one sits under the field it is about. The last one is for the whole form (for example a wrong current password from the server).
type Errors = { current?: string; password?: string; again?: string; form?: string }

export default function PasswordDialog({ onClose }: { onClose: () => void }) {
  const [current, setCurrent] = useState('')
  const [password, setPassword] = useState('')
  const [again, setAgain] = useState('')
  const [show, setShow] = useState(false)
  const [errors, setErrors] = useState<Errors>({})
  const [busy, setBusy] = useState(false)
  const [done, setDone] = useState(false)

  const longEnough = password.length >= 8
  const matches = again.length > 0 && again === password

  // Typing clears the message of that field and the whole-form message.
  function clear(key: keyof Errors) {
    setErrors((e) => ({ ...e, [key]: undefined, form: undefined }))
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    const next: Errors = {}
    if (!current) next.current = t('Enter your current password.')
    if (!longEnough) next.password = t('The new password must be at least 8 characters.')
    if (password !== again) next.again = t('The new passwords do not match.')
    if (Object.keys(next).length) {
      setErrors(next)
      return
    }
    setBusy(true)
    setErrors({})
    try {
      // the change ends every older sign-in; the new token keeps this device signed in
      const { token } = await api<{ token: string }>('POST', '/account/password', { current, password })
      setToken(token)
      setDone(true)
    } catch (err) {
      setErrors({ form: errorText(err) })
    } finally {
      setBusy(false)
    }
  }

  if (done) {
    return (
      <Dialog key="done" open title={t('Password changed')} onClose={onClose} footer={<Button onClick={onClose}>{t('Done')}</Button>}>
        <div className="grid justify-items-center gap-3 py-4 text-center">
          <CircleCheck size={40} aria-hidden="true" className="text-emerald-600" />
          <p>{t('Use the new password the next time you sign in. If you sign in with a fingerprint, add your devices again.')}</p>
        </div>
      </Dialog>
    )
  }

  const type = show ? 'text' : 'password'
  const toggle = (
    <button type="button" className="ui3-input-icon__toggle" onClick={() => setShow((s) => !s)} aria-label={show ? t('Hide passwords') : t('Show passwords')} aria-pressed={show}>
      {show ? <EyeOff size={16} aria-hidden="true" /> : <Eye size={16} aria-hidden="true" />}
    </button>
  )

  return (
    <Dialog
      open
      title={t('Change password')}
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button type="submit" form="password-form" busy={busy}>
            {t('Save password')}
          </Button>
        </>
      }
    >
      <p className="ui3-muted mb-4">{t('Enter your current password, then choose a new one.')}</p>
      <form id="password-form" onSubmit={onSubmit} noValidate className="grid gap-4">
        <div className="grid size-10 place-items-center rounded-full bg-brand-soft text-brand" aria-hidden="true">
          <KeyRound size={18} />
        </div>
        <FormField id="pw-current" label={t('Current password')} error={errors.current}>
          <div className="ui3-input-icon">
            <TextInput id="pw-current" type={type} autoComplete="current-password" invalid={!!errors.current} value={current} onChange={(e) => { setCurrent(e.target.value); clear('current') }} />
            {toggle}
          </div>
        </FormField>
        <FormField id="pw-new" label={t('New password')} error={errors.password} help={errors.password ? undefined : t('At least 8 characters.')}>
          <div className="ui3-input-icon">
            <TextInput id="pw-new" type={type} autoComplete="new-password" invalid={!!errors.password} value={password} onChange={(e) => { setPassword(e.target.value); clear('password') }} />
            {toggle}
          </div>
        </FormField>
        <FormField id="pw-again" label={t('Type the new password again')} error={errors.again}>
          <div className="ui3-input-icon">
            <TextInput id="pw-again" type={type} autoComplete="new-password" invalid={!!errors.again} value={again} onChange={(e) => { setAgain(e.target.value); clear('again') }} />
            {toggle}
          </div>
        </FormField>
        <ul className="grid gap-1 text-xs text-muted" aria-live="polite">
          <li className={`flex items-center gap-1.5 ${longEnough ? 'text-emerald-700' : ''}`}>
            <Check size={14} aria-hidden="true" /> {t('At least 8 characters')}
          </li>
          <li className={`flex items-center gap-1.5 ${matches ? 'text-emerald-700' : ''}`}>
            <Check size={14} aria-hidden="true" /> {t('Both new passwords match')}
          </li>
        </ul>
        {errors.form && (
          <p className="ui3-error-box" role="alert">
            <Icon name="alert" size={15} />
            {errors.form}
          </p>
        )}
      </form>
    </Dialog>
  )
}
