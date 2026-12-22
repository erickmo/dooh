import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { api, errorText } from '../api'
import { clearToken, setRole, setToken } from '../auth'
import AuthLayout from '../components/AuthLayout'
import LangSwitch from '../components/LangSwitch'
import PasswordInput from '../components/PasswordInput'
import { Button, ButtonLink, FormField, Icon } from '../kit'
import { t } from '../i18n'

// What POST /password/reset answers. The session fields come only when the server also signs the person in.
type ResetReply = { status: string; token?: string; role?: string; client_role?: string }

// The page the reset email links to. The person chooses a new password. A reset that works also signs them in,
// so the next page is the dashboard.
export default function Reset() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const token = params.get('token') ?? ''
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [done, setDone] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    // checked here first: the server counts every try against an hourly limit
    if (password.length < 8) {
      setError(t('The password needs at least 8 characters.'))
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      const reply = await api<ResetReply>('POST', '/password/reset', { token, password })
      if (reply.token && reply.role === 'client') {
        setToken(reply.token)
        if (reply.client_role) setRole(reply.client_role)
        navigate('/dashboard', { replace: true })
        return
      }
      // The password is changed, but the server gave no session (for example the client is turned off).
      // An older session in this browser is dropped; the person signs in the usual way.
      clearToken()
      // the used code is taken out of the address bar and the browser history
      window.history.replaceState(null, '', '/reset')
      setDone(true)
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthLayout title={t('Set a new password')} lead={t('Choose a new password and your dashboard opens.')}>
      <div className="flex justify-end">
        <LangSwitch />
      </div>
      {!token ? (
        <>
          <div className="ui3-error-box" role="alert">
            <Icon name="alert" size={15} />
            {t('This link is missing its code. Open the newest email again.')}
          </div>
          <p className="ui3-muted text-xs">
            <Link to="/login" className="ui3-link">{t('Sign in')}</Link> · <Link to="/forgot" className="ui3-link">{t('Get a new link')}</Link>
          </p>
        </>
      ) : done ? (
        <>
          <p role="status">{t('Your password is changed. Sign in with the new password.')}</p>
          <ButtonLink to="/login" className="ui3-btn--block">
            {t('Sign in')}
          </ButtonLink>
        </>
      ) : (
        <>
          <form onSubmit={onSubmit} noValidate className="ui3-stack">
            <FormField id="reset-password" label={t('New password')} help={t('At least 8 characters.')} required error={error}>
              <PasswordInput id="reset-password" autoFocus autoComplete="new-password" invalid={!!error} value={password} onChange={(e) => setPassword(e.target.value)} />
            </FormField>
            <Button type="submit" busy={busy} className="ui3-btn--block">
              {t('Save and open my dashboard')}
            </Button>
          </form>
          {error && (
            <p className="ui3-muted text-xs">
              {t('Stuck?')} <Link to="/forgot" className="ui3-link">{t('Get a new link')}</Link> · <Link to="/login" className="ui3-link">{t('Sign in')}</Link>
            </p>
          )}
        </>
      )}
    </AuthLayout>
  )
}
