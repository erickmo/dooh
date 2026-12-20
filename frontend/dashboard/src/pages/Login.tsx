import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { api, errorText } from '../api'
import { setRole, setToken } from '../auth'
import Logo from '../components/Logo'
import { Button, FormField, Icon, TextInput } from '../kit'
import { t } from '../i18n'
import './login.css'

const YEAR = new Date().getFullYear()

// Clients sign in here with their email and password. Developers use the developer console instead.
// Split layout: brand panel on the left (the purple overview gradient), sign-in card on the right. Stacks on small screens.
export default function Login() {
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  // ?off=1 comes from a client that was switched off while signed in (see api.ts)
  const [error, setError] = useState<string | undefined>(() =>
    new URLSearchParams(window.location.search).has('off') ? t('This client is turned off. Ask your developer.') : undefined,
  )
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!email.trim() || !password) {
      setError(t('Enter your email and password.'))
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      const reply = await api<{ token: string; role: string; client_role: string }>('POST', '/login', { email: email.trim(), password })
      if (reply.role !== 'client') {
        setError(t('This sign-in is for the developer console. Use the console address instead.'))
        setBusy(false)
        return
      }
      setToken(reply.token)
      setRole(reply.client_role)
      navigate('/dashboard', { replace: true })
    } catch (err) {
      setError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <div className="login-split">
      <aside className="login-side">
        <Logo height={48} tone="light" />
        <div className="login-lead">
          <p className="login-kicker">{t('Client area')}</p>
          <h2>{t('Choose what each screen shows and add its promos.')}</h2>
          <p>{t('Sign in to see your screen groups, screens and templates.')}</p>
        </div>
        <p className="login-foot">
          <Icon name="shield" size={13} />
          {t('Secure sign-in')} · © {YEAR} TAMPILNO
        </p>
      </aside>
      <main className="login-main">
        <section className="login-card">
          <h1>{t('Sign in')}</h1>
          {error && (
            <div className="ui3-error-box" role="alert">
              <Icon name="alert" size={15} />
              {error}
            </div>
          )}
          <form onSubmit={onSubmit} noValidate className="ui3-stack">
            <FormField id="login-email" label={t('Email')} required>
              <div className="ui3-input-icon">
                <Icon name="mail" size={16} />
                <TextInput id="login-email" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} />
              </div>
            </FormField>
            <FormField id="login-password" label={t('Password')} required>
              <TextInput id="login-password" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
            </FormField>
            <Button type="submit" busy={busy} className="ui3-btn--block">
              {t('Sign in')}
            </Button>
          </form>
          <p className="login-help">{t('Forgot your password? Ask the person who set up your account to reset it.')}</p>
          <p className="login-help">
            {t('New here?')} <Link to="/register" className="ui3-link">{t('Create a client account')}</Link>
          </p>
        </section>
      </main>
    </div>
  )
}
