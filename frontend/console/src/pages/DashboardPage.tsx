import { Link } from 'react-router';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, Icon, StatusBadge } from '../kit';
import { useDialogUrl } from '../data/dialogUrl';
import { useLoad } from '../data/useLoad';
import type { Client, DashboardAddress } from '../types';
import DashboardAddressDialog from './DashboardAddressDialog';

// One number card, drawn as the UI3 stat card (title, icon, number, hint). The number is a link to the clients list.
function Stat({ label, value, hint, icon, span, to }: { label: string; value: number | undefined; hint: string; icon: string; span: number; to: string }) {
  return (
    <section className="ui3-widget" style={{ gridColumn: `span ${span}` }} aria-label={label}>
      <div className="ui3-card">
        <div className="ui3-card__head">
          <div className="ui3-card__titles">
            <h2>{label}</h2>
          </div>
          <div className="ui3-card__extra">
            <span className="ui3-stat__icon">
              <Icon name={icon} size={16} />
            </span>
          </div>
        </div>
        <div className="ui3-stat">
          <div className="ui3-stat__body">
            <div className="ui3-stat__value">
              <Link to={to} className="text-ink no-underline">
                {value ?? '—'}
              </Link>
            </div>
          </div>
          <p className="ui3-stat__hint">
            <span>{hint}</span>
          </p>
        </div>
      </div>
    </section>
  );
}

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
          <Link to="/clients?dialog=new-client" className="ui3-btn">
            <Icon name="plus" size={14} /> New client
          </Link>
        </div>
      </section>
      <div className="ui3-grid dash-stats">
        <Stat label="Clients" value={clients.data && list.length} hint="All clients on record" icon="users" span={4} to="/clients" />
        <Stat label="Can sign in" value={clients.data && on} hint="Active, with a sign-in email" icon="check" span={4} to="/clients" />
        <Stat label="Turned off" value={clients.data && off} hint="Clients that cannot sign in" icon="x" span={4} to="/clients" />
        <Stat label="Screen groups" value={clients.data && sum((c) => c.group_count)} hint="Across all clients" icon="components" span={6} to="/clients" />
        <Stat label="Screens" value={clients.data && sum((c) => c.screen_count)} hint="Across all clients" icon="layout" span={6} to="/clients" />
      </div>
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
      <Panel
        title="Newest clients"
        extra={
          <Link to="/clients" className="ui3-btn ui3-btn--secondary ui3-btn--small">
            All clients
          </Link>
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
