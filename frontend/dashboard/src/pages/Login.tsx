import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { api, errorText } from '../api'
import { pageAfterLogin, setRole, setToken } from '../auth'
import FingerprintButton from '../components/FingerprintButton'
import LangSwitch from '../components/LangSwitch'
import Logo from '../components/Logo'
import PasswordInput from '../components/PasswordInput'
import { Button, ButtonLink, FormField, Icon, PartOf, TextInput } from '../kit'
import { t } from '../i18n'
import { fingerprintSignIn } from '../passkey'
import './login.css'

const YEAR = new Date().getFullYear()

type Reply = { token: string; role: string; client_role: string }

// Clients sign in here with their email and password. Developers use the developer console instead.
// Split layout: brand panel on the left (the purple overview gradient), sign-in card on the right. Stacks on small screens.
// This is also the first page a new visitor sees, so the brand panel says what the product does and leads to sign-up.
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
    await signIn(() => api<Reply>('POST', '/login', { email: email.trim(), password }))
  }

  // way is the password or the fingerprint: both end with the same reply
  async function signIn(way: () => Promise<Reply>) {
    setBusy(true)
    setError(undefined)
    try {
      const reply = await way()
      if (reply.role !== 'client') {
        setError(t('This sign-in is for the developer console. Use the console address instead.'))
        setBusy(false)
        return
      }
      setToken(reply.token)
      setRole(reply.client_role)
      navigate(pageAfterLogin(), { replace: true })
    } catch (err) {
      setError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <div className="login-split">
      <aside className="login-side">
        <Logo height={40} tone="light" />
        <div className="login-lead">
          <p className="login-kicker">{t('Promo screens for your business')}</p>
          <h2>{t('Manage what your screens show from one place.')}</h2>
          <ul className="login-points">
            <li>
              <Icon name="check" size={18} />
              {t('Ready in minutes: pick a look, add promo slides, open one link on the TV.')}
            </li>
            <li>
              <Icon name="check" size={18} />
              {t('Change promos from your phone or laptop. The screens update by themselves.')}
            </li>
            <li>
              <Icon name="check" size={18} />
              {t('Choose the days and hours each promo shows.')}
            </li>
          </ul>
          <Link to={`/register${window.location.search}`} className="login-cta">
            {t('Create a free account')}
          </Link>
          <p className="login-cta-note">{t('Sign-up is free. No card needed.')}</p>
        </div>
        <p className="login-foot">
          <Icon name="shield" size={13} />
          {t('Secure sign-in')} · © {YEAR} TAMPILNO · <PartOf />
        </p>
      </aside>
      <main className="login-main">
        <section className="login-card">
          <div className="login-card-top">
            <h1>{t('Sign in')}</h1>
            <LangSwitch />
          </div>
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
              <PasswordInput id="login-password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
            </FormField>
            <Button type="submit" busy={busy} className="ui3-btn--block">
              {t('Sign in')}
            </Button>
          </form>
          <FingerprintButton disabled={busy} onClick={() => signIn(() => fingerprintSignIn<Reply>())} />
          <p className="login-help">
            <Link to="/forgot" className="ui3-link">{t('Forgot your password?')}</Link>
          </p>
          <div className="login-new">
            <span>{t('New to TAMPILNO?')}</span>
            <ButtonLink to={`/register${window.location.search}`} variant="secondary" className="ui3-btn--block">
              {t('Create a free account')}
            </ButtonLink>
          </div>
        </section>
      </main>
    </div>
  )
}
