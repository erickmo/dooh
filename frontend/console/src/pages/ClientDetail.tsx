import { useState, type FormEvent } from 'react'
import { useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import { LoadMessage } from '../components/AsyncCard'
import { Badge, Card, Field, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { dash } from '../format'
import type { Client } from '../types'

export default function ClientDetail() {
  const { id } = useParams()
  const client = useLoad<Client>(`/console/clients/${id}`)
  const c = client.data

  return (
    <>
      <Breadcrumbs items={[{ label: 'Clients', to: '/clients' }, { label: c?.name ?? 'Client' }]} />
      <PageHeader
        title={c?.name ?? 'Client'}
        badge={c && <Badge tone={c.active ? 'ok' : 'danger'}>{c.active ? 'On' : 'Turned off'}</Badge>}
      />
      {!c && <LoadMessage state={client} failText="Could not load this client." />}
      {c && <Details key={`${c.id}-${c.updated_at}`} client={c} reload={client.reload} />}
    </>
  )
}

// Details, name, on or off, and sign-in. The form values start from the loaded client.
function Details({ client, reload }: { client: Client; reload: () => void }) {
  return (
    <>
      <div className="detail-cards">
        <Card title="Client">
          <dl className="detail-grid">
            <dt>Name</dt>
            <dd>{client.name}</dd>
            <dt>Sign-in email</dt>
            <dd>{dash(client.email)}</dd>
            <dt>Data connections</dt>
            <dd>{client.connection_count}</dd>
            <dt>Screens</dt>
            <dd>{client.screen_count}</dd>
          </dl>
        </Card>
        <NameCard client={client} reload={reload} />
        <SignInCard client={client} reload={reload} />
      </div>
      <OnOffCard client={client} reload={reload} />
    </>
  )
}

function NameCard({ client, reload }: { client: Client; reload: () => void }) {
  const [name, setName] = useState(client.name)
  const [error, setError] = useState<string>()
  const [saved, setSaved] = useState(false)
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
      setSaved(true)
      reload()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="Name">
      <form onSubmit={onSubmit} noValidate>
        <Field label="Name" error={error}>
          <input className="ctl" value={name} onChange={(e) => { setName(e.target.value); setSaved(false); setError(undefined) }} />
        </Field>
        {saved && <p className="hint">Saved.</p>}
        <div className="form-actions">
          <button type="submit" className="btn-primary" disabled={busy}>Save name</button>
        </div>
      </form>
    </Card>
  )
}

function SignInCard({ client, reload }: { client: Client; reload: () => void }) {
  const [email, setEmail] = useState(client.email)
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string>()
  const [saved, setSaved] = useState(false)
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
      setPassword('')
      setSaved(true)
      reload()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="Sign-in" subtitle="Set a new password for the client. The client's current password stops working.">
      <form onSubmit={onSubmit} noValidate>
        <Field label="Sign-in email" error={error}>
          <input className="ctl" type="email" autoComplete="off" value={email} onChange={(e) => { setEmail(e.target.value); setSaved(false); setError(undefined) }} />
        </Field>
        <Field label="New password" hint="At least 8 characters. Give it to the client.">
          <input className="ctl" type="text" autoComplete="off" value={password} onChange={(e) => { setPassword(e.target.value); setSaved(false); setError(undefined) }} />
        </Field>
        {saved && <p className="hint">Saved. The client signs in with the new details.</p>}
        <div className="form-actions">
          <button type="submit" className="btn-primary" disabled={busy}>Save sign-in</button>
        </div>
      </form>
    </Card>
  )
}

// Turning a client off stops its sign-in and its screens at once.
function OnOffCard({ client, reload }: { client: Client; reload: () => void }) {
  const [confirmOpen, setConfirmOpen] = useState(false)
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function toggle() {
    setBusy(true)
    setError(undefined)
    try {
      await api('PUT', `/console/clients/${client.id}`, { name: client.name, active: !client.active })
      setConfirmOpen(false)
      reload()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="On or off" subtitle={client.active ? 'This client can sign in and its screens show promos.' : 'This client cannot sign in. Its screens show the waiting message.'}>
      {error && <p className="error" role="alert">{error}</p>}
      <div className="form-actions">
        {client.active ? (
          <button type="button" className="btn-danger" onClick={() => setConfirmOpen(true)}>Turn off</button>
        ) : (
          <button type="button" className="btn-primary" onClick={toggle} disabled={busy}>Turn on</button>
        )}
      </div>
      <ConfirmDialog
        open={confirmOpen}
        title="Turn this client off?"
        message="The client cannot sign in, and its screens show the waiting message right away. You can turn it on again later."
        confirmLabel="Turn off"
        danger
        busy={busy}
        error={error}
        onConfirm={toggle}
        onCancel={() => {
          setConfirmOpen(false)
          setError(undefined)
        }}
      />
    </Card>
  )
}
