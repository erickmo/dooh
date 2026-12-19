import { useState, type FormEvent } from 'react'
import { Link, NavLink, Outlet, useOutletContext, useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import Dialog from '../components/Dialog'
import { AsyncCard, LoadMessage } from '../components/AsyncCard'
import { Badge, Card, Field, PageHeader } from '../components/ui'
import { ApiError, api, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { count, dash } from '../format'
import type { Client, ClientGroup, ClientToken, DashboardAddress, PromoSummary } from '../types'

// The client page: a menu on the left, one pane on the right. Each pane has its own address: /clients/:id, /access, /share.
// This parent loads the client once and hands it to the pane through the outlet context.
// Forms live in popups. Each popup has its own address: ?dialog=edit-name, change-sign-in or turn-off.
export type ClientPaneContext = {
  client: Client
  open: (name: string) => void
  setActive: (active: boolean) => void
  busy: boolean
}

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

  const context: ClientPaneContext | undefined = c ? { client: c, open, setActive, busy } : undefined

  return (
    <>
      <Breadcrumbs items={[{ label: 'Clients', to: '/clients' }, { label: c?.name ?? 'Client' }]} />
      <PageHeader title={c?.name ?? 'Client'} badge={c && <Badge tone={c.active ? 'ok' : 'danger'}>{c.active ? 'On' : 'Turned off'}</Badge>} />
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
      {c && context && (
        <div className="client-panes">
          <nav className="pane-menu" aria-label="Client menu">
            <NavLink end to={`/clients/${c.id}`} className="pane-link">Overview</NavLink>
            <NavLink to={`/clients/${c.id}/access`} className="pane-link">Sign-in and access</NavLink>
            <NavLink to={`/clients/${c.id}/billing`} className="pane-link">Billing</NavLink>
            <NavLink to={`/clients/${c.id}/share`} className="pane-link">Share with client</NavLink>
          </nav>
          <div className="pane-main">
            <Outlet context={context} />
          </div>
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

function useClientPane() {
  return useOutletContext<ClientPaneContext>()
}

// A date from the server in the reader's own format. A value that is not a date shows a dash.
function when(value: string) {
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? '—' : d.toLocaleString()
}

export function ClientOverview() {
  const { client, open } = useClientPane()
  const promos = useLoad<PromoSummary>(`/console/clients/${client.id}/promo-summary`)
  const groups = useLoad<ClientGroup[]>(`/console/clients/${client.id}/groups`)
  const tokens = useLoad<ClientToken[]>(`/console/clients/${client.id}/api-tokens`)
  return (
    <div className="pane-cards">
      <Card title="Client" action={<button type="button" className="btn-outline" onClick={() => open('edit-name')}>Edit name</button>}>
        <dl className="detail-grid">
          <dt>Name</dt>
          <dd>{client.name}</dd>
          <dt>Status</dt>
          <dd>{client.active ? 'On' : 'Turned off'}</dd>
          <dt>Time zone</dt>
          <dd>{dash(client.time_zone)}</dd>
          <dt>Sign-in email</dt>
          <dd>{dash(client.email)}</dd>
          <dt>Screen groups</dt>
          <dd>{client.group_count}</dd>
          <dt>Screens</dt>
          <dd>{client.screen_count}</dd>
          <dt>Created</dt>
          <dd>{when(client.created_at)}</dd>
          <dt>Last changed</dt>
          <dd>{when(client.updated_at)}</dd>
        </dl>
      </Card>
      <AsyncCard title="Promos" state={promos} failText="Could not load the promos.">
        {(p) => (
          <dl className="detail-grid">
            <dt>All promo slides</dt>
            <dd>{p.total}</dd>
            <dt>Running now</dt>
            <dd>{p.running}</dd>
            <dt>Starting in the next 14 days</dt>
            <dd>{p.starting_soon}</dd>
            <dt>Ended</dt>
            <dd>{p.ended}</dd>
            <dt>Newest promo added</dt>
            <dd>{p.newest_at ? when(p.newest_at) : 'No promos yet'}</dd>
          </dl>
        )}
      </AsyncCard>
      <AsyncCard
        title="Screen groups"
        state={groups}
        failText="Could not load the screen groups."
        isEmpty={(list) => list.length === 0}
        emptyText="No screen groups yet."
      >
        {(list) => (
          <ul className="pane-list">
            {list.map((g) => (
              <li key={g.id}>
                <span>{g.name}</span>
                <span className="muted">{count(g.screen_count, 'screen', 'screens')}</span>
                {g.screen_count === 0 && <Badge tone="danger">No screens</Badge>}
              </li>
            ))}
          </ul>
        )}
      </AsyncCard>
      <AsyncCard title="API tokens" state={tokens} failText="Could not load the API tokens.">
        {(list) => {
          const lastUsed = list.reduce<string | null>((latest, t) => (t.last_used_at && (!latest || t.last_used_at > latest) ? t.last_used_at : latest), null)
          return (
            <dl className="detail-grid">
              <dt>Tokens</dt>
              <dd>{list.length}</dd>
              <dt>Last used</dt>
              <dd>{lastUsed ? when(lastUsed) : 'Never'}</dd>
            </dl>
          )
        }}
      </AsyncCard>
    </div>
  )
}

export function ClientAccess() {
  const { client, open, setActive, busy } = useClientPane()
  return (
    <div className="pane-cards">
      <Card title="Sign-in" action={<button type="button" className="btn-outline" onClick={() => open('change-sign-in')}>Change sign-in</button>}>
        <dl className="detail-grid">
          <dt>Sign-in email</dt>
          <dd>{dash(client.email)}</dd>
        </dl>
        <p className="muted">Changing the sign-in sets a new password. The client's old password stops working.</p>
      </Card>
      <Card
        title="Status"
        action={
          client.active ? (
            <button type="button" className="btn-danger" onClick={() => open('turn-off')}>Turn off</button>
          ) : (
            <button type="button" className="btn-primary" onClick={() => setActive(true)} disabled={busy}>Turn on</button>
          )
        }
      >
        <p className="muted">
          {client.active
            ? 'This client can sign in and its screens show promos. Turning it off stops both at once.'
            : 'This client cannot sign in. Its screens show the waiting message.'}
        </p>
      </Card>
    </div>
  )
}

type Billing = {
  billed: boolean
  balance: number
  screens: number
  off: number
  price_per_month: number
  next_end: string | null
}

// Billing for this client: whether its screens need paid months, its wallet, and adding credit.
export function ClientBilling() {
  const { client } = useClientPane()
  const billing = useLoad<Billing>(`/console/clients/${client.id}/billing`)
  const b = billing.data
  const [amount, setAmount] = useState('')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  async function run(action: () => Promise<unknown>) {
    setBusy(true)
    setError(undefined)
    try {
      await action()
      billing.reload()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  function addCredit(e: FormEvent) {
    e.preventDefault()
    run(async () => {
      await api('POST', `/console/clients/${client.id}/credit`, { amount: Number(amount), note })
      setAmount('')
      setNote('')
    })
  }

  return (
    <div className="pane-cards">
      {!b && <LoadMessage state={billing} failText="Could not load the billing." />}
      {b && (
        <>
          <Card title="Billing">
            <label>
              <input
                type="checkbox"
                checked={b.billed}
                disabled={busy}
                onChange={() => run(() => api('PUT', `/console/clients/${client.id}/billing`, { billed: !b.billed }))}
              />{' '}
              Charge for screens (prepaid)
            </label>
            <p className="muted">When this is off, the screens stay on and nothing is charged.</p>
            <dl className="detail-grid">
              <dt>Wallet balance</dt>
              <dd>IDR {b.balance.toLocaleString('en-US')}</dd>
              <dt>Price per screen a month</dt>
              <dd>{b.price_per_month ? `IDR ${b.price_per_month.toLocaleString('en-US')}` : 'No price set'}</dd>
              <dt>Screens</dt>
              <dd>{count(b.screens, 'screen', 'screens')}</dd>
              <dt>Screens with no paid month</dt>
              <dd>{b.off}</dd>
              <dt>Next paid month ends</dt>
              <dd>{b.next_end ? when(b.next_end) : '—'}</dd>
            </dl>
            {error && <p className="error" role="alert">{error}</p>}
          </Card>
          <Card title="Add credit">
            <p className="muted">Record money this client has paid you. It goes into the wallet. Nothing is charged for it.</p>
            <form onSubmit={addCredit} noValidate>
              <Field label="Amount in rupiah" required>
                <input className="ctl" type="number" min={1} value={amount} onChange={(e) => setAmount(e.target.value)} />
              </Field>
              <Field label="Note" hint="For example, the bank transfer reference.">
                <input className="ctl" maxLength={200} value={note} onChange={(e) => setNote(e.target.value)} />
              </Field>
              <button type="submit" className="btn-primary" disabled={busy || !amount}>
                Add credit
              </button>
            </form>
          </Card>
        </>
      )}
    </div>
  )
}

export function ClientShare() {
  const { client } = useClientPane()
  const address = useLoad<DashboardAddress>('/console/dashboard-address')
  const [copied, setCopied] = useState<'ok' | 'fail'>()
  const link = address.data?.address ?? ''
  const note = `Sign in at ${link} with the email ${client.email}. Use the password we gave you.`

  async function copy() {
    try {
      await navigator.clipboard.writeText(note)
      setCopied('ok')
    } catch {
      setCopied('fail')
    }
  }

  return (
    <div className="pane-cards">
      <Card title="Share with client" subtitle="Copy this note and send it to the client.">
        {address.data === undefined && <LoadMessage state={address} failText="Could not load the dashboard address." />}
        {address.data !== undefined && !link && (
          <p className="muted">
            No dashboard address is saved yet. <Link to="/dashboard?dialog=dashboard-address">Set it on the Dashboard page</Link> first.
          </p>
        )}
        {address.data !== undefined && link && (
          <>
            {client.email ? (
              <p className="share-note">{note}</p>
            ) : (
              <p className="muted">This client has no sign-in email yet. Set one under Sign-in and access first.</p>
            )}
            <div className="share-actions">
              <button type="button" className="btn-primary" onClick={copy} disabled={!client.email}>Copy note</button>
              <span role="status" className="muted">
                {copied === 'ok' ? 'Copied.' : copied === 'fail' ? 'Could not copy. Select the note above and copy it by hand.' : ''}
              </span>
            </div>
          </>
        )}
      </Card>
    </div>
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
