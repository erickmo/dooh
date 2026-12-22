import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { api, errorText } from '../api'
import AuthLayout from '../components/AuthLayout'
import LangSwitch from '../components/LangSwitch'
import { Button, ButtonLink, FormField, Icon, TextInput } from '../kit'
import { lang, t } from '../i18n'

const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

// A client who forgot the password asks for a link here. The server answers the same for any email, so this page
// never says whether an email has an account.
export default function Forgot() {
  const [email, setEmail] = useState('')
  const [fieldError, setFieldError] = useState<string>()
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const [sentTo, setSentTo] = useState<string>()

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    // checked here first: the server counts every send against an hourly limit
    if (!EMAIL.test(email.trim())) {
      setFieldError(t('Enter a valid email address.'))
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      // lang: the email is written in the language of this page
      await api('POST', '/password/forgot', { email: email.trim(), lang: lang() })
      setSentTo(email.trim())
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  const lead = t('Set a new password with a link sent to your email.')

  if (sentTo) {
    return (
      <AuthLayout title={t('Check your email')} lead={lead}>
        <div className="flex justify-end">
          <LangSwitch />
        </div>
        <p>
          {t('If this email has an account, a link to set a new password is on its way:')} <strong className="text-ink break-all">{sentTo}</strong>
        </p>
        <ul className="ui3-muted grid list-disc gap-1.5 pl-5 text-sm">
          <li>{t('The link works once and for 1 hour.')}</li>
          <li>{t('No email after a few minutes? Look in the spam folder.')}</li>
          <li>{t('Still nothing? If someone else made your sign-in, ask the owner of your team to set a new password for you.')}</li>
        </ul>
        <div className="grid gap-2">
          <ButtonLink to="/login" className="ui3-btn--block">
            {t('Back to sign in')}
          </ButtonLink>
          <Button variant="ghost" className="ui3-btn--block" onClick={() => setSentTo(undefined)}>
            {t('Use another email')}
          </Button>
        </div>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout title={t('Forgot your password?')} subtitle={t('Type the email you sign in with. We send a link to set a new password.')} lead={lead}>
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
        <FormField id="forgot-email" label={t('Email')} required error={fieldError}>
          <TextInput
            id="forgot-email"
            type="email"
            inputMode="email"
            autoFocus
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            value={email}
            invalid={!!fieldError}
            onChange={(e) => {
              setEmail(e.target.value)
              setFieldError(undefined)
            }}
          />
        </FormField>
        <Button type="submit" busy={busy} className="ui3-btn--block">
          {t('Send the link')}
        </Button>
      </form>
      <p className="ui3-muted text-xs">
        <Link to="/login" className="ui3-link">{t('Back to sign in')}</Link>
      </p>
    </AuthLayout>
  )
}
