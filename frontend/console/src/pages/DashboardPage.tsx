import { Link } from 'react-router';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, ButtonLink, Icon, StatusBadge, StatCard } from '../kit';
import { useDialogUrl } from '../data/dialogUrl';
import { useLoad } from '../data/useLoad';
import type { Client, DashboardAddress } from '../types';
import DashboardAddressDialog from './DashboardAddressDialog';

// Overview for the developer: how many clients there are, how many can sign in, and the newest clients.
export default function DashboardPage() {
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
  const today = new Date().toLocaleDateString('en-GB', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });

  return (
    <div className="ui3-page">
      <section className="ui3-welcome" aria-label="Welcome">
        <div className="ui3-welcome__text">
          <p className="ui3-welcome__date">{today}</p>
          <h1>Dashboard</h1>
          <p className="ui3-muted">All clients, their screen groups and their screens.</p>
        </div>
        <div className="ui3-welcome__actions">
          <ButtonLink to="/clients?dialog=new-client">
            <Icon name="plus" size={14} /> New client
          </ButtonLink>
        </div>
      </section>
      <div className="ui3-grid dash-stats">
        <StatCard error={clients.error} label="Clients" value={clients.data && list.length} hint="All clients on record" icon="users" span={4} to="/clients" />
        <StatCard error={clients.error} label="Can sign in" value={clients.data && on} hint="Active, with a sign-in email" icon="check" span={4} to="/clients" />
        <StatCard error={clients.error} label="Turned off" value={clients.data && off} hint="Clients that cannot sign in" icon="x" span={4} to="/clients" />
        <StatCard error={clients.error} label="Screen groups" value={clients.data && sum((c) => c.group_count)} hint="Across all clients" icon="components" span={6} to="/clients" />
        <StatCard error={clients.error} label="Screens" value={clients.data && sum((c) => c.screen_count)} hint="Across all clients" icon="layout" span={6} to="/clients" />
      </div>
      {clients.error && <LoadMessage state={clients} failText="Could not load the dashboard." />}
      {clients.data && list.length === 0 && (
        <Panel
          title="Start here"
          extra={
            <ButtonLink to="/clients?dialog=new-client">
              New client
            </ButtonLink>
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
      <Panel
        title="Newest clients"
        extra={
          <ButtonLink to="/clients" variant="secondary" size="small">
            All clients
          </ButtonLink>
        }
      >
        {clients.data === undefined && !clients.error && <p className="ui3-muted">Loading…</p>}
        {clients.data && newest.length === 0 && <p className="ui3-muted">No clients yet. Add one under Clients.</p>}
        {newest.length > 0 && (
          <div className="ui3-list">
            {newest.map((c) => (
              <Link key={c.id} to={`/clients/${c.id}`} className="ui3-list__item">
                <span className="ui3-list__main">
                  <strong>{c.name}</strong>
                  <small>{c.email === '' ? '—' : c.email}</small>
                </span>
                <span className="ui3-list__side">
                  <StatusBadge label={c.active ? 'On' : 'Turned off'} tone={c.active ? 'success' : 'danger'} />
                </span>
              </Link>
            ))}
          </div>
        )}
      </Panel>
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
