import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { api, errorText } from '../api'
import { setToken } from '../auth'
import Logo from '../components/Logo'
import { Field } from '../components/ui'

// Clients make their own account here, then sign in straight away. A new account starts empty:
// add a screen group first, then its screens.
export default function Register() {
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | undefined>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim() || !email.trim() || !password) {
      setError('Fill in your business name, email and password.')
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      const reply = await api<{ token: string }>('POST', '/signup', { name: name.trim(), email: email.trim(), password })
      setToken(reply.token)
      navigate('/dashboard', { replace: true })
    } catch (err) {
      setError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <div className="login">
      <section className="login-card">
        <Logo height={36} />
        <h1>Create your account</h1>
        <p className="muted">Set up your account, then add your first screen group.</p>
        <form onSubmit={onSubmit} noValidate>
          <Field label="Business name">
            <input className="ctl" autoComplete="organization" value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field label="Email">
            <input className="ctl" type="email" autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Field label="Password">
            <input className="ctl" type="password" autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </Field>
          <p className="muted small">At least 8 characters.</p>
          {error && <p className="error" role="alert">{error}</p>}
          <button type="submit" className="btn-primary" disabled={busy}>Create account</button>
        </form>
        <p className="muted small">
          Already have an account? <Link to="/login">Sign in</Link>
        </p>
      </section>
      <aside className="login-hero">
        <h2>Promo Display</h2>
        <p>Make a screen group, add its promos, then open the screen link on a TV.</p>
      </aside>
    </div>
  )
}
