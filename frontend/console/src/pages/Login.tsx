import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { api, errorText } from '../api'
import { setToken } from '../auth'
import Logo from '../components/Logo'
import { Field } from '../components/ui'

// Dev quick login: shown only in a build that sets VITE_QUICK_LOGIN_EMAIL and VITE_QUICK_LOGIN_PWD at build time.
const QUICK_EMAIL = import.meta.env.VITE_QUICK_LOGIN_EMAIL as string | undefined
const QUICK_PWD = import.meta.env.VITE_QUICK_LOGIN_PWD as string | undefined

// Developers sign in here with their email and password. Clients use the client dashboard instead.
// Layout from the ui1 template's login: form card on the left, gradient panel on the right.
export default function Login() {
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function signIn(email: string, password: string) {
    setBusy(true)
    setError(undefined)
    try {
      const reply = await api<{ token: string; role: string }>('POST', '/login', { email, password })
      if (reply.role !== 'developer') {
        setError('This sign-in is for clients. Use the client dashboard address instead.')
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

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!email.trim() || !password) {
      setError('Enter your email and password.')
      return
    }
    await signIn(email.trim(), password)
  }

  return (
    <div className="login">
      <section className="login-card">
        <Logo height={36} />
        <h1>Developer sign in</h1>
        <p className="muted">Sign in to add clients and turn their sign-in on or off.</p>
        <p className="muted">Clients do not sign in here. Use the dashboard address you were sent.</p>
        <form onSubmit={onSubmit} noValidate>
          <Field label="Email">
            <input className="ctl" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Field label="Password">
            <input className="ctl" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </Field>
          {error && <p className="error" role="alert">{error}</p>}
          <button type="submit" className="btn-primary" disabled={busy}>Sign in</button>
        </form>
        {QUICK_EMAIL && QUICK_PWD && (
          <button type="button" className="btn-outline" disabled={busy} onClick={() => signIn(QUICK_EMAIL, QUICK_PWD)}>
            Quick login
          </button>
        )}
      </section>
      <aside className="login-hero">
        <h2>Promo Display console</h2>
        <p>Add clients, set their sign-in, and see how many screens each one runs.</p>
      </aside>
    </div>
  )
}
