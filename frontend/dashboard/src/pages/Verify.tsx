import { useEffect, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { api, errorText } from '../api'
import Logo from '../components/Logo'

// The page the confirm email links to. It confirms the email once, then offers the sign-in page.
export default function Verify() {
  const [params] = useSearchParams()
  const token = params.get('token') ?? ''
  const [result, setResult] = useState<{ ok: boolean; message: string }>()
  // Strict mode runs effects twice, and a confirm link works only once. The ref stops the second call.
  const sent = useRef(false)

  useEffect(() => {
    if (sent.current || !token) return
    sent.current = true
    api('POST', '/register/verify', { token })
      .then(() => setResult({ ok: true, message: 'Your email is confirmed. You can sign in now.' }))
      .catch((err) => setResult({ ok: false, message: errorText(err) }))
  }, [token])

  // A link with no code is refused here, without a call to the server.
  const shown = token ? result : { ok: false, message: 'This link is missing its code. Open the newest email again.' }

  return (
    <div className="login">
      <section className="login-card">
        <Logo height={36} />
        <h1>Confirm your email</h1>
        {!shown && <p className="muted">Checking your link…</p>}
        {shown && (
          <p className={shown.ok ? '' : 'error'} role={shown.ok ? 'status' : 'alert'}>
            {shown.message}
          </p>
        )}
        {shown?.ok && (
          <p>
            <Link to="/login">Sign in</Link>
          </p>
        )}
        {shown && !shown.ok && (
          <p className="muted small">
            <Link to="/register">Go to the sign-up page</Link> to send a new link.
          </p>
        )}
      </section>
      <aside className="login-hero">
        <h2>Promo Display</h2>
        <p>Choose what each screen shows and add its promos.</p>
      </aside>
    </div>
  )
}
