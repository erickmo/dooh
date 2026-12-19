import { useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { api, errorText } from '../api'
import Logo from '../components/Logo'
import { Field } from '../components/ui'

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
      setError('Enter the password you chose at sign-up.')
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
        <Logo height={36} />
        <h1>Confirm your email</h1>
        {!token ? (
          <p className="error" role="alert">This link is missing its code. Open the newest email again.</p>
        ) : done ? (
          <>
            <p role="status">Your email is confirmed. You can sign in now.</p>
            <p>
              <Link to="/login">Sign in</Link>
            </p>
          </>
        ) : (
          <>
            <p className="muted">Type the password you chose on the sign-up page.</p>
            <form onSubmit={onSubmit} noValidate>
              <Field label="Password" required>
                <input className="ctl" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
              </Field>
              {error && <p className="error" role="alert">{error}</p>}
              <button type="submit" className="btn-primary" disabled={busy}>Confirm</button>
            </form>
            <p className="muted small">
              Did not sign up? Ignore this email. To sign up yourself, use the <Link to="/register">sign-up page</Link>.
            </p>
          </>
        )}
      </section>
      <aside className="login-hero">
        <h2>Promo Display</h2>
        <p>Choose what each screen shows and add its promos.</p>
      </aside>
    </div>
  )
}
