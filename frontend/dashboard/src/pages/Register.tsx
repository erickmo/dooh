import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { api, errorText } from '../api'
import AuthLayout from '../components/AuthLayout'
import LangSwitch from '../components/LangSwitch'
import { zoneNames } from '../data/zones'
import { Button, FormField, Icon, TextInput } from '../kit'
import { t } from '../i18n'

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

  if (sentTo) {
    return (
      <AuthLayout title={t('Create your account')}>
        <div className="flex justify-end">
          <LangSwitch />
        </div>
        <p>{t('Check your email for a link to finish sign-up.')}</p>
        <p className="ui3-muted">{t('The link works once and for 24 hours. Open it and type the password you chose here.')}</p>
        {note && <p className="ui3-muted" role="status">{note}</p>}
        {error && (
          <div className="ui3-error-box" role="alert">
            <Icon name="alert" size={15} />
            {error}
          </div>
        )}
        <Button variant="secondary" busy={busy} onClick={sendAgain} className="ui3-btn--block">
          {t('Send the link again')}
        </Button>
        <p className="ui3-muted text-xs">
          <Link to="/login" className="ui3-link">{t('Back to sign in')}</Link>
        </p>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout title={t('Create your account')} subtitle={t('Sign up to add your screens and promos. You can use the dashboard after you confirm your email.')}>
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
        <FormField id="reg-name" label={t('Company name')} required>
          <TextInput id="reg-name" value={name} maxLength={100} onChange={(e) => setName(e.target.value)} />
        </FormField>
        <FormField id="reg-email" label={t('Email')} required>
          <TextInput id="reg-email" type="email" autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} />
        </FormField>
        <FormField id="reg-password" label={t('Password')} help={t('At least 8 characters.')} required>
          <TextInput id="reg-password" type="password" autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </FormField>
        <FormField id="reg-zone" label={t('Time zone')} help={t('Your dashboard and screens use this zone.')} required>
          <select id="reg-zone" className="ui3-input" value={zone} onChange={(e) => setZone(e.target.value)}>
            {zoneNames().map((z) => (
              <option key={z} value={z}>
                {z}
              </option>
            ))}
          </select>
        </FormField>
        <Button type="submit" busy={busy} className="ui3-btn--block">
          {t('Sign up')}
        </Button>
      </form>
      <p className="ui3-muted text-xs">
        {t('Already have an account?')} <Link to="/login" className="ui3-link">{t('Sign in')}</Link>
      </p>
    </AuthLayout>
  )
}
