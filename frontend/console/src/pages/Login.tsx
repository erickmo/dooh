import { useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router';
import { api, errorText } from '../api';
import { setToken } from '../auth';
import Logo from '../components/Logo';
import { Button, FormField, Icon, TextInput } from '../kit';

// Dev quick login: shown only in a build that sets VITE_QUICK_LOGIN_EMAIL and VITE_QUICK_LOGIN_PWD at build time.
const QUICK_EMAIL = import.meta.env.VITE_QUICK_LOGIN_EMAIL as string | undefined;
const QUICK_PWD = import.meta.env.VITE_QUICK_LOGIN_PWD as string | undefined;
const YEAR = new Date().getFullYear();

// Developers sign in here with their email and password. Clients use the client dashboard instead.
// The UI3 sign-in card: brand, title, the form, then a footer line.
export default function Login() {
  const navigate = useNavigate();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string>();
  const [busy, setBusy] = useState(false);

  async function signIn(email: string, password: string) {
    setBusy(true);
    setError(undefined);
    try {
      const reply = await api<{ token: string; role: string }>('POST', '/login', { email, password });
      if (reply.role !== 'developer') {
        setError('This sign-in is for clients. Use the client dashboard address instead.');
        setBusy(false);
        return;
      }
      setToken(reply.token);
      navigate('/dashboard', { replace: true });
    } catch (err) {
      setError(errorText(err));
      setBusy(false);
    }
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!email.trim() || !password) {
      setError('Enter your email and password.');
      return;
    }
    await signIn(email.trim(), password);
  }

  return (
    <main className="ui3-login">
      <div className="ui3-login__card">
        <div className="ui3-login__brand">
          <span className="ui3-login__mark">
            <Logo height={22} />
          </span>
          <span className="ui3-login__name">Promo Display</span>
          <span className="ui3-login__tag">Developer console</span>
          <span className="ui3-muted text-sm">Add clients, set their sign-in, and see how many screens each one runs.</span>
        </div>
        <div className="ui3-login__head">
          <h1>Developer sign in</h1>
          <p className="ui3-muted">Clients do not sign in here. Use the dashboard address you were sent.</p>
        </div>
        <form onSubmit={onSubmit} noValidate className="grid gap-4">
          <FormField id="login-email" label="Email" required>
            <TextInput id="login-email" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} />
          </FormField>
          <FormField id="login-password" label="Password" required>
            <TextInput id="login-password" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </FormField>
          {error && (
            <p role="alert" className="ui3-error-box">
              {error}
            </p>
          )}
          <Button type="submit" busy={busy} className="ui3-btn--block">
            Sign in
          </Button>
        </form>
        {QUICK_EMAIL && QUICK_PWD && (
          <Button variant="secondary" className="ui3-btn--block mt-3" disabled={busy} onClick={() => signIn(QUICK_EMAIL, QUICK_PWD)}>
            Quick login
          </Button>
        )}
      </div>
      <p className="ui3-login__foot">
        <Icon name="shield" size={13} />
        Secure sign-in · © {YEAR} Promo Display
      </p>
    </main>
  );
}
