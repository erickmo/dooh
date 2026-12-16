import { Link, useNavigate } from 'react-router'
import DataTable, { type Column } from '../components/DataTable'
import { LoadMessage } from '../components/AsyncCard'
import { Badge, Card, PageHeader } from '../components/ui'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import type { Client, DashboardAddress } from '../types'
import DashboardAddressDialog from './DashboardAddressDialog'

// Overview for the developer: how many clients there are, how many can sign in, and the newest clients.
// The top part sits on the purple gradient band (.dash-hero), like the ui2 overview.
function Stat({ label, value, to }: { label: string; value: number | undefined; to: string }) {
  return (
    <Link to={to} className="stat-tile">
      <span className="stat-num">{value ?? '—'}</span>
      <span className="stat-label">{label}</span>
    </Link>
  )
}

export default function DashboardPage() {
  const navigate = useNavigate()
  const clients = useLoad<Client[]>('/console/clients')
  const address = useLoad<DashboardAddress>('/console/dashboard-address')
  const { dialog, open, close } = useDialogUrl()
  const savedAddress = address.data?.address ?? ''
  const addressLine = savedAddress
    ? `Also give it the client dashboard web address: ${savedAddress}`
    : 'Also give it the client dashboard web address. Set that address in the card below first.'
  const list = clients.data ?? []
  // On and has a sign-in email (the email is set together with the password), so the client can sign in.
  const on = list.filter((c) => c.active && c.email !== '').length
  const off = list.filter((c) => !c.active).length
  const sum = (pick: (c: Client) => number) => list.reduce((total, c) => total + pick(c), 0)
  const newest = [...list].sort((a, b) => b.created_at.localeCompare(a.created_at)).slice(0, 5)

  const columns: Column<Client>[] = [
    { key: 'name', header: 'Name', render: (c) => c.name },
    { key: 'email', header: 'Sign-in email', render: (c) => (c.email === '' ? '—' : c.email) },
    {
      key: 'status',
      header: 'Status',
      nowrap: true,
      render: (c) => <Badge tone={c.active ? 'ok' : 'danger'}>{c.active ? 'On' : 'Turned off'}</Badge>,
    },
  ]

  return (
    <>
      <section className="dash-hero">
        <PageHeader title="Dashboard" subtitle="All clients, their station groups and their screens." />
        <div className="stat-grid">
          <Stat label="Clients" value={clients.data && list.length} to="/clients" />
          <Stat label="Can sign in" value={clients.data && on} to="/clients" />
          <Stat label="Turned off" value={clients.data && off} to="/clients" />
          <Stat label="Station groups" value={clients.data && sum((c) => c.group_count)} to="/clients" />
          <Stat label="Screens" value={clients.data && sum((c) => c.screen_count)} to="/clients" />
        </div>
      </section>
      {clients.error && <LoadMessage state={clients} failText="Could not load the dashboard." />}
      {clients.data && list.length === 0 && (
        <Card title="Start here" footer={<Link to="/clients?dialog=new-client" className="btn-primary">New client</Link>}>
          <ol className="start-steps">
            <li>Add a client. Give it a name, a sign-in email and a starting password.</li>
            <li>Send the client its sign-in email and starting password. {addressLine}</li>
            <li>The client signs in and sets up its station groups, promo slides and screens.</li>
          </ol>
        </Card>
      )}
      <Card
        title="Client dashboard address"
        subtitle="The web address clients sign in at. Give it to each client with its sign-in details."
        action={
          <button type="button" className="btn-outline" disabled={address.data === undefined} onClick={() => open('dashboard-address')}>
            Edit
          </button>
        }
      >
        {address.data === undefined && !address.error && <p className="muted">Loading the address. Edit is available when it is loaded.</p>}
        {address.error && <LoadMessage state={address} failText="Could not load the dashboard address." />}
        {address.data &&
          (savedAddress ? (
            <p>
              <a href={savedAddress} target="_blank" rel="noopener noreferrer">
                {savedAddress}
              </a>
            </p>
          ) : (
            <p className="muted">Not set yet. Set it before you send sign-in details to a client.</p>
          ))}
      </Card>
      <Card title="Newest clients" action={<Link to="/clients" className="btn-outline">All clients</Link>}>
        <DataTable
          rows={newest}
          columns={columns}
          onRowClick={(c) => navigate(`/clients/${c.id}`)}
          loading={clients.loading && clients.data === undefined}
          empty={clients.error ? null : 'No clients yet. Add one under Clients.'}
        />
      </Card>
      {dialog === 'dashboard-address' && address.data && (
        <DashboardAddressDialog
          key="dashboard-address"
          current={savedAddress}
          onSaved={() => {
            close()
            address.reload()
          }}
          onClose={close}
        />
      )}
    </>
  )
}
