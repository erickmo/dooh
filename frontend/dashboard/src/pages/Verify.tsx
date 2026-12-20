import { useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { api, errorText } from '../api'
import AuthLayout from '../components/AuthLayout'
import LangSwitch from '../components/LangSwitch'
import { Button, FormField, Icon, TextInput } from '../kit'
import { t } from '../i18n'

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
    <AuthLayout title={t('Confirm your email')}>
      <div className="flex justify-end">
        <LangSwitch />
      </div>
      {!token ? (
        <div className="ui3-error-box" role="alert">
          <Icon name="alert" size={15} />
          {t('This link is missing its code. Open the newest email again.')}
        </div>
      ) : done ? (
        <>
          <p role="status">{t('Your email is confirmed. You can sign in now.')}</p>
          <p>
            <Link to="/login" className="ui3-link">{t('Sign in')}</Link>
          </p>
        </>
      ) : (
        <>
          <p className="ui3-muted">{t('Type the password you chose on the sign-up page.')}</p>
          <form onSubmit={onSubmit} noValidate className="ui3-stack">
            <FormField id="verify-password" label={t('Password')} required error={error}>
              <TextInput id="verify-password" type="password" autoComplete="current-password" invalid={!!error} value={password} onChange={(e) => setPassword(e.target.value)} />
            </FormField>
            <Button type="submit" busy={busy} className="ui3-btn--block">
              {t('Confirm')}
            </Button>
          </form>
          <p className="ui3-muted text-xs">
            {t('Did not sign up? Ignore this email.')} {t('To sign up yourself, use the')}{' '}
            <Link to="/register" className="ui3-link">{t('sign-up page')}</Link>.
          </p>
        </>
      )}
    </AuthLayout>
  )
}
