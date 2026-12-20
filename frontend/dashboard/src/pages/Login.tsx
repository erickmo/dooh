import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { api, errorText } from '../api'
import { setToken } from '../auth'
import AuthLayout from '../components/AuthLayout'
import LangSwitch from '../components/LangSwitch'
import { Button, FormField, Icon, TextInput } from '../kit'
import { t } from '../i18n'

// Clients sign in here with their email and password. Developers use the developer console instead.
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
      const reply = await api<{ token: string; role: string }>('POST', '/login', { email: email.trim(), password })
      if (reply.role !== 'client') {
        setError(t('This sign-in is for the developer console. Use the console address instead.'))
        setBusy(false)
        return
      }
      setToken(reply.token)
      navigate('/dashboard', { replace: true })
    } catch (err) {
      setError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <AuthLayout title={t('Sign in')} subtitle={t('Sign in to see your screen groups, screens and templates.')}>
      <div className="flex justify-end">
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
          <TextInput id="login-password" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </FormField>
        <Button type="submit" busy={busy} className="ui3-btn--block">
          {t('Sign in')}
        </Button>
      </form>
      <p className="ui3-muted text-xs">{t('Forgot your password? Ask the person who set up your account to reset it.')}</p>
      <p className="ui3-muted text-xs">
        {t('New here?')} <Link to="/register" className="ui3-link">{t('Create a client account')}</Link>
      </p>
    </AuthLayout>
  )
}
