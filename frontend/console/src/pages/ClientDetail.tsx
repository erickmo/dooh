import { useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import Dialog from '../components/Dialog'
import { Badge, Card, Field, PageHeader } from '../components/ui'
import { ApiError, api, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { dash } from '../format'
import type { Client } from '../types'

// Forms live in popups opened from the buttons at the top, not inline on the page.
// Each popup has its own address: ?dialog=edit-name, change-sign-in or turn-off.
export default function ClientDetail() {
  const { id } = useParams()
  const client = useLoad<Client>(`/console/clients/${id}`)
  const c = client.data
  const { dialog, open, close } = useDialogUrl()
  const [toggleError, setToggleError] = useState<string>()
  const [busy, setBusy] = useState(false)

  // Turning a client off stops its sign-in and its screens at once.
  async function setActive(active: boolean) {
    if (!c) return
    setBusy(true)
    setToggleError(undefined)
    try {
      await api('PUT', `/console/clients/${c.id}`, { name: c.name, active })
      close()
      client.reload()
    } catch (err) {
      setToggleError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  const saved = () => {
    close()
    client.reload()
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'Clients', to: '/clients' }, { label: c?.name ?? 'Client' }]} />
      <PageHeader
        title={c?.name ?? 'Client'}
        badge={c && <Badge tone={c.active ? 'ok' : 'danger'}>{c.active ? 'On' : 'Turned off'}</Badge>}
        subtitle={c && (c.active ? 'This client can sign in and its screens show promos.' : 'This client cannot sign in. Its screens show the waiting message.')}
        actions={c && (
          <>
            <button type="button" className="btn-outline" onClick={() => open('edit-name')}>Edit name</button>
            <button type="button" className="btn-outline" onClick={() => open('change-sign-in')}>Change sign-in</button>
            {c.active ? (
              <button type="button" className="btn-danger" onClick={() => open('turn-off')}>Turn off</button>
            ) : (
              <button type="button" className="btn-primary" onClick={() => setActive(true)} disabled={busy}>Turn on</button>
            )}
          </>
        )}
      />
      {dialog !== 'turn-off' && toggleError && <p className="error" role="alert">{toggleError}</p>}
      {!c && (
        <p className="muted">
          {client.error ? `This client could not be loaded: ${client.error}` : 'Loading…'}{' '}
          {client.error && (
            <>
              <button type="button" className="btn-outline dash-retry" onClick={client.reload}>Try again</button>{' '}
              <Link to="/clients">Back to clients</Link>
            </>
          )}
        </p>
      )}
      {c && (
        <div className="detail-cards">
          <Card title="Client">
            <dl className="detail-grid">
              <dt>Name</dt>
              <dd>{c.name}</dd>
              <dt>Sign-in email</dt>
              <dd>{dash(c.email)}</dd>
              <dt>Station groups</dt>
              <dd>{c.group_count}</dd>
              <dt>Screens</dt>
              <dd>{c.screen_count}</dd>
            </dl>
          </Card>
        </div>
      )}

      {c && dialog === 'edit-name' && <NameDialog client={c} onSaved={saved} onClose={close} />}
      {c && dialog === 'change-sign-in' && <SignInDialog client={c} onSaved={saved} onClose={close} />}
      {c && (
        <ConfirmDialog
          open={dialog === 'turn-off'}
          title="Turn this client off?"
          message="The client cannot sign in, and its screens show the waiting message right away. You can turn it on again later."
          confirmLabel="Turn off"
          danger
          busy={busy}
          error={toggleError}
          onConfirm={() => setActive(false)}
          onCancel={() => {
            close()
            setToggleError(undefined)
          }}
        />
      )}
    </>
  )
}

function NameDialog({ client, onSaved, onClose }: { client: Client; onSaved: () => void; onClose: () => void }) {
  const [name, setName] = useState(client.name)
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim()) {
      setError('Give the client a name.')
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      await api('PUT', `/console/clients/${client.id}`, { name: name.trim(), active: client.active })
      onSaved()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog open title="Edit name" onDismiss={onClose}>
      <p className="muted">The client's display name.</p>
      <form id="name-form" onSubmit={onSubmit} noValidate>
        <Field label="Name" error={error}>
          <input className="ctl" value={name} onChange={(e) => { setName(e.target.value); setError(undefined) }} />
        </Field>
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="name-form" className="btn-primary" disabled={busy}>Save name</button>
      </div>
    </Dialog>
  )
}

// Each field shows its own problem. A problem that is not about one field (for example a server failure) shows at the top of the form.
type SignInErrors = { email?: string; password?: string }

function SignInDialog({ client, onSaved, onClose }: { client: Client; onSaved: () => void; onClose: () => void }) {
  const [email, setEmail] = useState(client.email)
  const [password, setPassword] = useState('')
  const [errors, setErrors] = useState<SignInErrors>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    const next: SignInErrors = {}
    if (!email.trim()) next.email = 'Enter the sign-in email.'
    if (password.length < 8) next.password = 'The password must be at least 8 characters.'
    if (next.email || next.password) {
      setErrors(next)
      return
    }
    setBusy(true)
    setErrors({})
    setFormError(undefined)
    try {
      await api('POST', `/console/clients/${client.id}/reset-password`, { email: email.trim(), password })
      onSaved()
    } catch (err) {
      // 409 means another sign-in already uses this email, so it is an email problem.
      if (err instanceof ApiError && err.status === 409) setErrors({ email: errorText(err) })
      else setFormError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog open title="Change sign-in" onDismiss={onClose}>
      <p className="muted">Set the sign-in email and a new password. The client's old password stops working.</p>
      <form id="signin-form" onSubmit={onSubmit} noValidate>
        <div className="form-fields">
          <Field label="Sign-in email" error={errors.email}>
            <input className="ctl" type="email" autoComplete="off" value={email} onChange={(e) => { setEmail(e.target.value); setErrors({}); setFormError(undefined) }} />
          </Field>
          <Field label="New password" error={errors.password} hint="At least 8 characters. Give it to the client.">
            <input className="ctl" type="text" autoComplete="off" value={password} onChange={(e) => { setPassword(e.target.value); setErrors({}); setFormError(undefined) }} />
          </Field>
        </div>
        {formError && <p className="error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="signin-form" className="btn-primary" disabled={busy}>Save sign-in</button>
      </div>
    </Dialog>
  )
}
