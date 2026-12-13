import { useState, type FormEvent } from 'react'
import { useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import WizardDialog from '../components/WizardDialog'
import { LoadMessage } from '../components/AsyncCard'
import { Badge, Card, Field, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { dash } from '../format'
import type { Client } from '../types'

// Which popup is open. Forms live in popups opened from the buttons at the top, not inline on the page.
type OpenDialog = 'name' | 'signin' | 'off' | null

export default function ClientDetail() {
  const { id } = useParams()
  const client = useLoad<Client>(`/console/clients/${id}`)
  const c = client.data
  const [open, setOpen] = useState<OpenDialog>(null)
  const [toggleError, setToggleError] = useState<string>()
  const [busy, setBusy] = useState(false)

  // Turning a client off stops its sign-in and its screens at once.
  async function setActive(active: boolean) {
    if (!c) return
    setBusy(true)
    setToggleError(undefined)
    try {
      await api('PUT', `/console/clients/${c.id}`, { name: c.name, active })
      setOpen(null)
      client.reload()
    } catch (err) {
      setToggleError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  const close = () => setOpen(null)
  const saved = () => {
    setOpen(null)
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
            <button type="button" className="btn-outline" onClick={() => setOpen('name')}>Edit name</button>
            <button type="button" className="btn-outline" onClick={() => setOpen('signin')}>Change sign-in</button>
            {c.active ? (
              <button type="button" className="btn-danger" onClick={() => setOpen('off')}>Turn off</button>
            ) : (
              <button type="button" className="btn-primary" onClick={() => setActive(true)} disabled={busy}>Turn on</button>
            )}
          </>
        )}
      />
      {open !== 'off' && toggleError && <p className="error" role="alert">{toggleError}</p>}
      {!c && <LoadMessage state={client} failText="Could not load this client." />}
      {c && (
        <div className="detail-cards">
          <Card title="Client">
            <dl className="detail-grid">
              <dt>Name</dt>
              <dd>{c.name}</dd>
              <dt>Sign-in email</dt>
              <dd>{dash(c.email)}</dd>
              <dt>Data connections</dt>
              <dd>{c.connection_count}</dd>
              <dt>Screens</dt>
              <dd>{c.screen_count}</dd>
            </dl>
          </Card>
        </div>
      )}

      {c && open === 'name' && <NameDialog client={c} onSaved={saved} onClose={close} />}
      {c && open === 'signin' && <SignInDialog client={c} onSaved={saved} onClose={close} />}
      {c && (
        <ConfirmDialog
          open={open === 'off'}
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
    <WizardDialog
      open
      title="Edit name"
      steps={[{ label: 'Name', hint: "The client's display name." }]}
      onDismiss={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Cancel</button>
          <button type="submit" form="name-form" className="btn-primary" disabled={busy}>Save name</button>
        </>
      }
    >
      <form id="name-form" onSubmit={onSubmit} noValidate>
        <Field label="Name" error={error}>
          <input className="ctl" value={name} onChange={(e) => { setName(e.target.value); setError(undefined) }} />
        </Field>
      </form>
    </WizardDialog>
  )
}

function SignInDialog({ client, onSaved, onClose }: { client: Client; onSaved: () => void; onClose: () => void }) {
  const [email, setEmail] = useState(client.email)
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!email.trim()) {
      setError('Enter the sign-in email.')
      return
    }
    if (password.length < 8) {
      setError('The password must be at least 8 characters.')
      return
    }
    setBusy(true)
    setError(undefined)
    try {
      await api('POST', `/console/clients/${client.id}/reset-password`, { email: email.trim(), password })
      onSaved()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <WizardDialog
      open
      title="Change sign-in"
      steps={[{ label: 'Sign-in', hint: "Set a new password. The client's current password stops working." }]}
      onDismiss={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Cancel</button>
          <button type="submit" form="signin-form" className="btn-primary" disabled={busy}>Save sign-in</button>
        </>
      }
    >
      <form id="signin-form" onSubmit={onSubmit} noValidate>
        <div className="dialog-fields">
          <Field label="Sign-in email" error={error}>
            <input className="ctl" type="email" autoComplete="off" value={email} onChange={(e) => { setEmail(e.target.value); setError(undefined) }} />
          </Field>
          <Field label="New password" hint="At least 8 characters. Give it to the client.">
            <input className="ctl" type="text" autoComplete="off" value={password} onChange={(e) => { setPassword(e.target.value); setError(undefined) }} />
          </Field>
        </div>
      </form>
    </WizardDialog>
  )
}
