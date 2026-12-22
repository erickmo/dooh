import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { api, errorText } from '../api'
import { clearToken, setRole, setToken } from '../auth'
import AuthLayout from '../components/AuthLayout'
import LangSwitch from '../components/LangSwitch'
import PasswordInput from '../components/PasswordInput'
import { Button, ButtonLink, FormField, Icon } from '../kit'
import { t } from '../i18n'

// What POST /register/verify answers. The session fields come only when the server also signs the person in.
type VerifyReply = { status: string; token?: string; role?: string; client_role?: string }

// The page the confirm email links to. The person types the password they chose at sign-up.
// The email is confirmed only when that password is right, so a link sent by someone else cannot confirm an account.
// A confirm that works also signs the person in, so the next page is the dashboard, not the sign-in page.
export default function Verify() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const token = params.get('token') ?? ''
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [done, setDone] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!password) {
      setError(t('Enter the password you chose at sign-up.'))
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      const reply = await api<VerifyReply>('POST', '/register/verify', { token, password })
      if (reply.token && reply.role === 'client') {
        setToken(reply.token)
        if (reply.client_role) setRole(reply.client_role)
        navigate('/dashboard', { replace: true })
        return
      }
      // Confirmed, but the server gave no session (for example the client was turned off): sign in the usual way.
      // An older session of another account in this browser is dropped, so "Sign in" does not open that account.
      clearToken()
      setDone(true)
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthLayout title={t('Confirm your email')} lead={t('One step left: confirm your email and your dashboard opens.')}>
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
            <Link to="/login" className="ui3-link">{t('Sign in')}</Link> · <Link to="/register" className="ui3-link">{t('Get a new link')}</Link>
          </p>
        </>
      ) : done ? (
        <>
          <p role="status">{t('Your email is confirmed. You can sign in now.')}</p>
          <ButtonLink to="/login" className="ui3-btn--block">
            {t('Sign in')}
          </ButtonLink>
        </>
      ) : (
        <>
          <p className="ui3-muted">{t('Type the password you chose on the sign-up page.')}</p>
          <form onSubmit={onSubmit} noValidate className="ui3-stack">
            <FormField id="verify-password" label={t('Password')} required error={error}>
              <PasswordInput id="verify-password" autoFocus autoComplete="current-password" invalid={!!error} value={password} onChange={(e) => setPassword(e.target.value)} />
            </FormField>
            <Button type="submit" busy={busy} className="ui3-btn--block">
              {t('Confirm and open my dashboard')}
            </Button>
          </form>
          {error && (
            <p className="ui3-muted text-xs">
              {t('Stuck?')} <Link to="/login" className="ui3-link">{t('Sign in')}</Link> · <Link to="/register" className="ui3-link">{t('Get a new link')}</Link>
            </p>
          )}
          <p className="ui3-muted text-xs">
            {t('Did not sign up? Ignore this email.')} {t('To sign up yourself, use the')}{' '}
            <Link to="/register" className="ui3-link">{t('sign-up page')}</Link>.
          </p>
        </>
      )}
    </AuthLayout>
  )
}
