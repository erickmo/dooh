import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { api, ApiError, errorText } from '../api'
import AuthLayout from '../components/AuthLayout'
import LangSwitch from '../components/LangSwitch'
import PasswordInput from '../components/PasswordInput'
import { useLoad } from '../data/useLoad'
import { zoneNames } from '../data/zones'
import { Button, FormField, Icon, SelectInput, TextInput } from '../kit'
import { lang, t } from '../i18n'

// What GET /register/status says: is sign-up open at this address, and how many free screens a new account gets.
type SignUpStatus = { open: boolean; free_screens: number }

type FieldErrors = { name?: string; email?: string; password?: string }

const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

// The zone this browser runs in, when the list has it. Most people never need to change it.
function browserZone(): string {
  try {
    const zone = Intl.DateTimeFormat().resolvedOptions().timeZone
    return zone && zoneNames().includes(zone) ? zone : 'Asia/Jakarta'
  } catch {
    return 'Asia/Jakarta'
  }
}

// Checked in the browser first: the server counts every send against an hourly limit, so a typing mistake
// must not use one up.
function check(name: string, email: string, password: string): FieldErrors {
  const errors: FieldErrors = {}
  if (!name.trim()) errors.name = t('Enter your company name.')
  if (!EMAIL.test(email.trim())) errors.email = t('Enter a valid email address.')
  if (password.length < 8) errors.password = t('The password needs at least 8 characters.')
  return errors
}

// Where this visitor came from: ?ref=<name> (or utm_source) in the sign-up link. The provider sees it in the reports.
function signUpSource() {
  const q = new URLSearchParams(window.location.search)
  return q.get('ref') ?? q.get('utm_source') ?? ''
}

// New clients make their own account here. The email must be confirmed with the link sent to it
// before the client can sign in.
export default function Register() {
  const status = useLoad<SignUpStatus>('/register/status')
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [zone, setZone] = useState(browserZone)
  const [pickZone, setPickZone] = useState(false)
  const [fields, setFields] = useState<FieldErrors>({})
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)
  // Set once the server has taken the sign-up. It shows the same message for any email.
  const [sentTo, setSentTo] = useState<string>()
  const [note, setNote] = useState<string>()

  const lead = t('Manage what your screens show from one place.')

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    const found = check(name, email, password)
    setFields(found)
    const first = found.name ? 'reg-name' : found.email ? 'reg-email' : found.password ? 'reg-password' : undefined
    if (first) {
      document.getElementById(first)?.focus()
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      // lang: the confirm email is written in the language of this page
      await api('POST', '/register', { name: name.trim(), email: email.trim(), password, time_zone: zone, lang: lang(), source: signUpSource() })
      setSentTo(email.trim())
    } catch (err) {
      setError(errorText(err))
      // The browser checks passed, so a refused value may be the time zone: show its picker, so it can be fixed.
      if (err instanceof ApiError && err.status === 422) setPickZone(true)
    } finally {
      setBusy(false)
    }
  }

  async function sendAgain() {
    if (!sentTo) return
    setBusy(true)
    setNote(undefined)
    setError(undefined)
    try {
      await api('POST', '/register/resend', { email: sentTo, lang: lang() })
      setNote(t('A new link is on its way. Use the newest email only.'))
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  // Sign-up is closed at this address (no mail server saved yet): say so before anyone fills in the form.
  if (status.data && !status.data.open) {
    return (
      <AuthLayout title={t('Create your account')} lead={lead}>
        <div className="flex justify-end">
          <LangSwitch />
        </div>
        <p role="status">{t('Sign-up is not open yet.')}</p>
        <p className="ui3-muted">{t('Come back later, or ask the person who gave you this address.')}</p>
        <p className="ui3-muted text-xs">
          {t('Already have an account?')} <Link to="/login" className="ui3-link">{t('Sign in')}</Link>
        </p>
      </AuthLayout>
    )
  }

  if (sentTo) {
    return (
      <AuthLayout title={t('Check your email')} lead={lead}>
        <div className="flex justify-end">
          <LangSwitch />
        </div>
        <p>
          {t('Look for a link to finish sign-up in this inbox:')} <strong className="text-ink break-all">{sentTo}</strong>
        </p>
        <ul className="ui3-muted grid list-disc gap-1.5 pl-5 text-sm">
          <li>{t('The link works once and for 24 hours. Open it and type the password you chose here.')}</li>
          <li>{t('No email after a few minutes? Look in the spam folder, then send the link again.')}</li>
          <li>{t('If this email already has a confirmed account, no link is sent. Sign in instead.')}</li>
        </ul>
        {note && <p className="ui3-muted" role="status">{note}</p>}
        {error && (
          <div className="ui3-error-box" role="alert">
            <Icon name="alert" size={15} />
            {error}
          </div>
        )}
        <div className="grid gap-2">
          <Button variant="secondary" busy={busy} onClick={sendAgain} className="ui3-btn--block">
            {t('Send the link again')}
          </Button>
          <Button
            variant="ghost"
            className="ui3-btn--block"
            disabled={busy}
            onClick={() => {
              setSentTo(undefined)
              setNote(undefined)
              setError(undefined)
            }}
          >
            {t('Use another email')}
          </Button>
        </div>
        <p className="ui3-muted text-xs">
          <Link to="/login" className="ui3-link">{t('Back to sign in')}</Link>
        </p>
      </AuthLayout>
    )
  }

  const free = status.data?.free_screens
  const subtitle = free
    ? `${t('Free. No card needed.')} ${t(free === 1 ? 'Your account includes 1 free screen.' : 'Your account includes {n} free screens.', { n: free })}`
    : t('Free. No card needed.')

  return (
    <AuthLayout title={t('Create your account')} subtitle={subtitle} lead={lead}>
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
        <FormField id="reg-name" label={t('Company name')} required error={fields.name}>
          <TextInput
            id="reg-name"
            autoFocus
            autoComplete="organization"
            value={name}
            maxLength={100}
            invalid={!!fields.name}
            onChange={(e) => {
              setName(e.target.value)
              setFields((f) => ({ ...f, name: undefined }))
            }}
          />
        </FormField>
        <FormField id="reg-email" label={t('Email')} required error={fields.email}>
          <TextInput
            id="reg-email"
            type="email"
            inputMode="email"
            autoComplete="email"
            autoCapitalize="none"
            spellCheck={false}
            value={email}
            invalid={!!fields.email}
            onChange={(e) => {
              setEmail(e.target.value)
              setFields((f) => ({ ...f, email: undefined }))
            }}
          />
        </FormField>
        <FormField id="reg-password" label={t('Password')} help={t('At least 8 characters.')} required error={fields.password}>
          <PasswordInput
            id="reg-password"
            autoComplete="new-password"
            value={password}
            invalid={!!fields.password}
            onChange={(e) => {
              setPassword(e.target.value)
              setFields((f) => ({ ...f, password: undefined }))
            }}
          />
        </FormField>
        {pickZone ? (
          <FormField id="reg-zone" label={t('Time zone')} help={t('Your dashboard and screens use this zone.')} required>
            <SelectInput id="reg-zone" autoFocus value={zone} onChange={(e) => setZone(e.target.value)}>
              {zoneNames().map((z) => (
                <option key={z} value={z}>
                  {z}
                </option>
              ))}
            </SelectInput>
          </FormField>
        ) : (
          <p className="ui3-muted text-xs">
            {t('Time zone: {zone}.', { zone })}{' '}
            <button type="button" className="ui3-link" aria-label={t('Change time zone')} onClick={() => setPickZone(true)}>
              {t('Change')}
            </button>
          </p>
        )}
        <Button type="submit" busy={busy} className="ui3-btn--block">
          {t('Create my free account')}
        </Button>
      </form>
      <p className="ui3-muted text-xs">{t('Next: we send a link to your email. Open it to finish.')}</p>
      <p className="ui3-muted text-xs">
        {t('Already have an account?')} <Link to="/login" className="ui3-link">{t('Sign in')}</Link>
      </p>
    </AuthLayout>
  )
}
