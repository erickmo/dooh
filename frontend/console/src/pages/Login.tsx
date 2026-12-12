import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { api, errorText } from '../api'
import { setToken } from '../auth'
import { Field } from '../components/ui'

// Developers sign in here with their email and password. Clients use the client dashboard instead.
export default function Login() {
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!email.trim() || !password) {
      setError('Enter your email and password.')
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      const reply = await api<{ token: string; role: string }>('POST', '/login', { email: email.trim(), password })
      if (reply.role !== 'developer') {
        setError('This sign-in is for clients. Use the client dashboard address instead.')
        setBusy(false)
        return
      }
      setToken(reply.token)
      navigate('/clients', { replace: true })
    } catch (err) {
      setError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <div className="login">
      <header className="login-band">
        <span className="logo-text">Promo Display console</span>
        <h1>Developer sign in</h1>
      </header>
      <section className="login-card">
        <form onSubmit={onSubmit} noValidate>
          <Field label="Email" error={error}>
            <input className="ctl" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Field label="Password">
            <input className="ctl" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </Field>
          <button type="submit" className="btn-primary" disabled={busy}>Sign in</button>
        </form>
      </section>
    </div>
  )
}
