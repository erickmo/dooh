import { useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { api, errorText } from '../api'
import Logo from '../components/Logo'
import { Field } from '../components/ui'
import { t } from '../i18n'
import LangSwitch from '../components/LangSwitch'

// The page the confirm email links to. The person types the password they chose at sign-up.
// The email is confirmed only when that password is right, so a link sent by someone else cannot confirm an account.
export default function Verify() {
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
      await api('POST', '/register/verify', { token, password })
      setDone(true)
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="login">
      <section className="login-card">
        <LangSwitch />
        <Logo height={36} />
        <h1>{t('Confirm your email')}</h1>
        {!token ? (
          <p className="error" role="alert">{t('This link is missing its code. Open the newest email again.')}</p>
        ) : done ? (
          <>
            <p role="status">{t('Your email is confirmed. You can sign in now.')}</p>
            <p>
              <Link to="/login">{t('Sign in')}</Link>
            </p>
          </>
        ) : (
          <>
            <p className="muted">{t('Type the password you chose on the sign-up page.')}</p>
            <form onSubmit={onSubmit} noValidate>
              <Field label={t('Password')} required>
                <input className="ctl" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
              </Field>
              {error && <p className="error" role="alert">{error}</p>}
              <button type="submit" className="btn-primary" disabled={busy}>{t('Confirm')}</button>
            </form>
            <p className="muted small">
              {t('Did not sign up? Ignore this email.')} {t('To sign up yourself, use the')} <Link to="/register">{t('sign-up page')}</Link>.
            </p>
          </>
        )}
      </section>
      <aside className="login-hero">
        <h2>Promo Display</h2>
        <p>{t('Choose what each screen shows and add its promos.')}</p>
      </aside>
    </div>
  )
}
