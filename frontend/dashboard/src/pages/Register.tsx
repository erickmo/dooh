import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { api, errorText } from '../api'
import Logo from '../components/Logo'
import { Field } from '../components/ui'
import { zoneNames } from '../data/zones'
import { t } from '../i18n'
import LangSwitch from '../components/LangSwitch'

// New clients make their own account here. The email must be confirmed with the link sent to it
// before the client can sign in.
export default function Register() {
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [zone, setZone] = useState('Asia/Jakarta')
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)
  // Set once the server has taken the sign-up. It shows the same message for any email.
  const [sentTo, setSentTo] = useState<string>()
  const [note, setNote] = useState<string>()

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim() || !email.trim() || !password) {
      setError(t('Enter your company name, email and password.'))
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      await api('POST', '/register', { name: name.trim(), email: email.trim(), password, time_zone: zone })
      setSentTo(email.trim())
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  async function sendAgain() {
    if (!sentTo) return
    setBusy(true)
    setNote(undefined)
    try {
      await api('POST', '/register/resend', { email: sentTo })
      setNote(t('A new link is on its way. Use the newest email only.'))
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
        <h1>{t('Create your account')}</h1>
        {sentTo ? (
          <>
            <p>{t('Check your email for a link to finish sign-up.')}</p>
            <p className="muted">{t('The link works once and for 24 hours. Open it and type the password you chose here.')}</p>
            {note && <p className="muted" role="status">{note}</p>}
            {error && <p className="error" role="alert">{error}</p>}
            <button type="button" className="btn-outline" disabled={busy} onClick={sendAgain}>
              {t('Send the link again')}
            </button>
            <p className="muted small">
              <Link to="/login">{t('Back to sign in')}</Link>
            </p>
          </>
        ) : (
          <>
            <p className="muted">{t('Sign up to add your screens and promos. You can use the dashboard after you confirm your email.')}</p>
            <form onSubmit={onSubmit} noValidate>
              <Field label={t('Company name')} required>
                <input className="ctl" value={name} maxLength={100} onChange={(e) => setName(e.target.value)} />
              </Field>
              <Field label={t('Email')} required>
                <input className="ctl" type="email" autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} />
              </Field>
              <Field label={t('Password')} hint={t('At least 8 characters.')} required>
                <input className="ctl" type="password" autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
              </Field>
              <Field label={t('Time zone')} hint={t('Your dashboard and screens use this zone.')} required>
                <select className="ctl" value={zone} onChange={(e) => setZone(e.target.value)}>
                  {zoneNames().map((z) => (
                    <option key={z} value={z}>{z}</option>
                  ))}
                </select>
              </Field>
              {error && <p className="error" role="alert">{error}</p>}
              <button type="submit" className="btn-primary" disabled={busy}>{t('Sign up')}</button>
            </form>
            <p className="muted small">
              {t('Already have an account?')} <Link to="/login">{t('Sign in')}</Link>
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
