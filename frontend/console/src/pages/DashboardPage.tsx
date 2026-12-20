import { Link, useNavigate } from 'react-router';
import { ListCard } from '../components/ListCard';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, PageHeader, StatusBadge, type Column } from '../kit';
import { useDialogUrl } from '../data/dialogUrl';
import { useLoad } from '../data/useLoad';
import type { Client, DashboardAddress } from '../types';
import DashboardAddressDialog from './DashboardAddressDialog';

// One number card. The whole card is a link to the clients list.
function Stat({ label, value, to }: { label: string; value: number | undefined; to: string }) {
  return (
    <Link to={to} className="dash-stat ui3-card">
      <span className="dash-stat__num">{value ?? '—'}</span>
      <span className="dash-stat__label">{label}</span>
    </Link>
  );
}

// Overview for the developer: how many clients there are, how many can sign in, and the newest clients.
// The top part sits on the purple gradient band (.dash-hero), like the ui2 overview.
export default function DashboardPage() {
  const navigate = useNavigate();
  const clients = useLoad<Client[]>('/console/clients');
  const address = useLoad<DashboardAddress>('/console/dashboard-address');
  const { dialog, open, close } = useDialogUrl();
  const savedAddress = address.data?.address ?? '';
  const addressLine = savedAddress
    ? `Also give them the client dashboard web address: ${savedAddress}`
    : 'Also give them the client dashboard web address. Set that address in the card below first.';
  const list = clients.data ?? [];
  // On and has a sign-in email (the email is set together with the password), so the client can sign in.
  const on = list.filter((c) => c.active && c.email !== '').length;
  const off = list.filter((c) => !c.active).length;
  const sum = (pick: (c: Client) => number) => list.reduce((total, c) => total + pick(c), 0);
  const newest = [...list].sort((a, b) => b.created_at.localeCompare(a.created_at)).slice(0, 5);

  const columns: Column<Client>[] = [
    { key: 'name', label: 'Name', primary: true, render: (c) => c.name },
    { key: 'email', label: 'Sign-in email', render: (c) => (c.email === '' ? '—' : c.email) },
    {
      key: 'status',
      label: 'Status',
      kind: 'badge',
      render: (c) => <StatusBadge label={c.active ? 'On' : 'Turned off'} tone={c.active ? 'success' : 'danger'} />,
    },
  ];

  return (
    <div className="ui3-page">
      <section className="dash-hero">
        <PageHeader title="Dashboard" subtitle="All clients, their screen groups and their screens." />
        <div className="dash-kpis">
          <Stat label="Clients" value={clients.data && list.length} to="/clients" />
          <Stat label="Can sign in" value={clients.data && on} to="/clients" />
          <Stat label="Turned off" value={clients.data && off} to="/clients" />
          <Stat label="Screen groups" value={clients.data && sum((c) => c.group_count)} to="/clients" />
          <Stat label="Screens" value={clients.data && sum((c) => c.screen_count)} to="/clients" />
        </div>
      </section>
      {clients.error && <LoadMessage state={clients} failText="Could not load the dashboard." />}
      {clients.data && list.length === 0 && (
        <Panel
          title="Start here"
          extra={
            <Link to="/clients?dialog=new-client" className="ui3-btn">
              New client
            </Link>
          }
        >
          <ol className="grid list-decimal gap-2 pl-5 text-sm">
            <li>Add a client. Give it a name, a sign-in email and a starting password.</li>
            <li>Send the client its sign-in email and starting password. {addressLine}</li>
            <li>The client signs in and sets up its screen groups, promo slides and screens.</li>
          </ol>
        </Panel>
      )}
      <Panel
        title="Client dashboard address"
        subtitle="The web address clients sign in at. Give it to each client with its sign-in details."
        extra={
          <Button variant="secondary" size="small" disabled={address.data === undefined} onClick={() => open('dashboard-address')}>
            Edit
          </Button>
        }
      >
        {address.data === undefined && !address.error && <p className="ui3-muted">Loading the address. Edit is available when it is loaded.</p>}
        {address.error && <LoadMessage state={address} failText="Could not load the dashboard address." />}
        {address.data &&
          (savedAddress ? (
            <p>
              <a className="ui3-link" href={savedAddress} target="_blank" rel="noopener noreferrer">
                {savedAddress}
              </a>
            </p>
          ) : (
            <p className="ui3-muted">Not set yet. Set it before you send sign-in details to a client.</p>
          ))}
      </Panel>
      <ListCard
        title="Newest clients"
        extra={
          <Link to="/clients" className="ui3-btn ui3-btn--secondary ui3-btn--small">
            All clients
          </Link>
        }
        columns={columns}
        rows={newest}
        rowKey={(c) => String(c.id)}
        onRowClick={(c) => navigate(`/clients/${c.id}`)}
        emptyText={clients.error ? '' : clients.data === undefined ? 'Loading…' : 'No clients yet. Add one under Clients.'}
      />
      {dialog === 'dashboard-address' && address.data && (
        <DashboardAddressDialog
          key="dashboard-address"
          current={savedAddress}
          onSaved={() => {
            close();
            address.reload();
          }}
          onClose={close}
        />
      )}
    </div>
  );
}
