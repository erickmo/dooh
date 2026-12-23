import { useState, type FormEvent } from 'react';
import { Link, Outlet, useLocation, useOutletContext, useParams } from 'react-router';
import { ApiError, api, errorText } from '../api';
import Breadcrumbs from '../components/Breadcrumbs';
import { AsyncPanel } from '../components/AsyncPanel';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import MoneyInput from '../components/MoneyInput';
import { Button, Dialog, DockedMenu, FormField, Icon, NumberInput, type MenuEntry, SelectInput, StatusBadge, TextInput } from '../kit';
import { SplitPanes } from '../kit/SplitPanes';
import { useDialogUrl } from '../data/dialogUrl';
import { useLoad } from '../data/useLoad';
import { zoneNames } from '../data/zones';
import { count, dash } from '../format';
import type { Client, ClientGroup, ClientToken, DashboardAddress, PromoSummary } from '../types';

// The client page is the UI3 split view: the client's sections on the left, the open section on the right.
// Each sub-page has its own address: /clients/:id, /access, /billing, /share.
// This parent loads the client once and hands it to the sub-page through the outlet context.
// Forms live in popups. Each popup has its own address: ?dialog=edit-client, change-sign-in or turn-off.
export type ClientPaneContext = {
  client: Client;
  open: (name: string) => void;
  setActive: (active: boolean) => void;
  busy: boolean;
};

// The sections of one client. Each section is a route, so the open one is the address.
// Overview sits on top. The other sections sit in groups that fold like an accordion: one group open at a time.
const sectionsOf = (id: string) => ({
  top: { to: `/clients/${id}`, end: true, label: 'Overview' },
  groups: [
    {
      key: 'settings',
      label: 'Settings',
      items: [
        { to: `/clients/${id}/access`, end: false, label: 'Sign-in and access' },
        { to: `/clients/${id}/billing`, end: false, label: 'Billing' },
        { to: `/clients/${id}/share`, end: false, label: 'Share with client' },
      ],
    },
  ],
});

// The left pane of the split view: the client's title, then the sections. It is the shared DockedMenu, the same as Settings.
function ClientSections({ id, name, active }: { id: string; name: string; active?: boolean }) {
  const { top, groups } = sectionsOf(id);
  const { pathname } = useLocation();
  const head = (
    <div className="flex items-center gap-3">
      <span className="ui3-avatar" aria-hidden="true">
        {name.trim().charAt(0).toUpperCase() || '?'}
      </span>
      <div className="grid min-w-0 gap-1">
        <h2 className="text-[20px] leading-7">{name}</h2>
        {active !== undefined && <StatusBadge label={active ? 'On' : 'Turned off'} tone={active ? 'success' : 'danger'} />}
      </div>
    </div>
  );
  const entries: MenuEntry[] = [
    { key: 'top', label: top.label, to: top.to, end: top.end, active: pathname === top.to },
    ...groups.map((g) => ({
      key: g.key,
      label: g.label,
      rows: g.items.map((s) => ({ key: s.label, label: s.label, to: s.to, end: s.end, active: pathname === s.to })),
    })),
  ];
  return <DockedMenu head={head} entries={entries} label="Client menu" />;
}

export default function ClientDetail() {
  const { id } = useParams();
  const client = useLoad<Client>(`/console/clients/${id}`);
  const c = client.data;
  const { dialog, open, close } = useDialogUrl();
  const [toggleError, setToggleError] = useState<string>();
  const [busy, setBusy] = useState(false);

  // Turning a client off stops its sign-in and its screens at once.
  async function setActive(active: boolean) {
    if (!c) return;
    setBusy(true);
    setToggleError(undefined);
    try {
      await api('PUT', `/console/clients/${c.id}`, { active });
      close();
      client.reload();
    } catch (err) {
      setToggleError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  const saved = () => {
    close();
    client.reload();
  };

  const context: ClientPaneContext | undefined = c ? { client: c, open, setActive, busy } : undefined;

  return (
    <SplitPanes
      listLabel="Sections"
      detailLabel={c?.name ?? 'Client'}
      list={<ClientSections id={id ?? ''} name={c?.name ?? 'Client'} active={c?.active} />}
      detail={
        <div className="ui3-page">
      <Breadcrumbs items={[{ label: 'Clients', to: '/clients' }, { label: c?.name ?? 'Client' }]} />
      <div className="ui3-record-head">
        <span className="ui3-record-head__icon"><Icon name="users" size={20} /></span>
        <div className="ui3-record-head__text">
          {c && <span className="ui3-record-head__kind">Client · {c.id}</span>}
          <h1>
            {c?.name ?? 'Client'}
            {c && <StatusBadge label={c.active ? 'On' : 'Turned off'} tone={c.active ? 'success' : 'danger'} />}
          </h1>
        </div>
      </div>
      {dialog !== 'turn-off' && toggleError && (
        <p role="alert" className="ui3-error-box">
          {toggleError}
        </p>
      )}
      {!c && (
        <p className="ui3-muted">
          {client.error ? `This client could not be loaded: ${client.error}` : 'Loading…'}{' '}
          {client.error && (
            <>
              <Button variant="secondary" size="small" onClick={client.reload}>
                Try again
              </Button>{' '}
              <Link to="/clients" className="ui3-link">
                Back to clients
              </Link>
            </>
          )}
        </p>
      )}
      {c && context && (
        <>
          <div className="pane-main">
            <Outlet context={context} />
          </div>
        </>
      )}

      {c && dialog === 'edit-client' && <ClientDialog client={c} onSaved={saved} onClose={close} />}
      {c && dialog === 'change-sign-in' && <SignInDialog client={c} onSaved={saved} onClose={close} />}
      {c && dialog === 'turn-off' && (
        <ConfirmDialog
          title="Turn this client off?"
          message="The client cannot sign in, and its screens show the waiting message right away. You can turn it on again later."
          confirmLabel="Turn off"
          danger
          busy={busy}
          error={toggleError}
          onConfirm={() => setActive(false)}
          onClose={() => {
            close();
            setToggleError(undefined);
          }}
        />
      )}
        </div>
      }
    />
  );
}

function useClientPane() {
  return useOutletContext<ClientPaneContext>();
}

// A date from the server in the reader's own format. A value that is not a date shows a dash.
function when(value: string) {
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? '—' : d.toLocaleString();
}

export function ClientOverview() {
  const { client, open } = useClientPane();
  const promos = useLoad<PromoSummary>(`/console/clients/${client.id}/promo-summary`);
  const groups = useLoad<ClientGroup[]>(`/console/clients/${client.id}/groups`);
  const tokens = useLoad<ClientToken[]>(`/console/clients/${client.id}/api-tokens`);
  return (
    <div className="ui3-detail">
      <Panel
        title="Client"
        extra={
          <Button variant="secondary" size="small" onClick={() => open('edit-client')}>
            Edit client
          </Button>
        }
      >
        <dl className="ui3-dl">
          <div>
            <dt>Name</dt>
            <dd>{client.name}</dd>
          </div>
          <div>
            <dt>Status</dt>
            <dd>
              <StatusBadge label={client.active ? 'On' : 'Turned off'} tone={client.active ? 'success' : 'danger'} />
            </dd>
          </div>
          <div>
            <dt>Time zone</dt>
            <dd>{dash(client.time_zone)}</dd>
          </div>
          <div className="ui3-span-2">
            <dt>Sign-in email</dt>
            <dd>{dash(client.email)}</dd>
          </div>
          <div>
            <dt>Screen groups</dt>
            <dd>{client.group_count}</dd>
          </div>
          <div>
            <dt>Screens</dt>
            <dd>{client.screen_count}</dd>
          </div>
          <div>
            <dt>Created</dt>
            <dd>{when(client.created_at)}</dd>
          </div>
          <div>
            <dt>Last changed</dt>
            <dd>{when(client.updated_at)}</dd>
          </div>
        </dl>
      </Panel>
      <AsyncPanel title="Promos" state={promos} failText="Could not load the promos.">
        {(p) => (
          <div className="ui3-keys">
            <div>
              <span>All promo slides</span>
              <strong>{p.total}</strong>
            </div>
            <div>
              <span>Running now</span>
              <strong>{p.running}</strong>
            </div>
            <div>
              <span>Starting in the next 14 days</span>
              <strong>{p.starting_soon}</strong>
            </div>
            <div>
              <span>Ended</span>
              <strong>{p.ended}</strong>
            </div>
            <div>
              <span>Newest promo added</span>
              <span>{p.newest_at ? when(p.newest_at) : 'No promos yet'}</span>
            </div>
          </div>
        )}
      </AsyncPanel>
      <AsyncPanel
        title="Screen groups"
        state={groups}
        failText="Could not load the screen groups."
        isEmpty={(list) => list.length === 0}
        emptyText="No screen groups yet."
      >
        {(list) => (
          <div className="ui3-keys">
            {list.map((g) => (
              <div key={g.id}>
                <span>{g.name}</span>
                <span className="ui3-list__side">
                  <span>{count(g.screen_count, 'screen', 'screens')}</span>
                  {g.screen_count === 0 && <StatusBadge label="No screens" tone="danger" />}
                </span>
              </div>
            ))}
          </div>
        )}
      </AsyncPanel>
      <AsyncPanel title="API tokens" state={tokens} failText="Could not load the API tokens.">
        {(list) => {
          const lastUsed = list.reduce<string | null>((latest, t) => (t.last_used_at && (!latest || t.last_used_at > latest) ? t.last_used_at : latest), null);
          return (
            <div className="ui3-keys">
              <div>
                <span>Tokens</span>
                <strong>{list.length}</strong>
              </div>
              <div>
                <span>Last used</span>
                <span>{lastUsed ? when(lastUsed) : 'Never'}</span>
              </div>
            </div>
          );
        }}
      </AsyncPanel>
    </div>
  );
}

export function ClientAccess() {
  const { client, open, setActive, busy } = useClientPane();
  return (
    <div className="ui3-detail">
      <Panel
        title="Sign-in"
        extra={
          <Button variant="secondary" size="small" onClick={() => open('change-sign-in')}>
            Change sign-in
          </Button>
        }
      >
        <dl className="ui3-dl">
          <div className="ui3-span-2">
            <dt>Sign-in email</dt>
            <dd>{dash(client.email)}</dd>
          </div>
        </dl>
        <p className="ui3-muted mt-3">Changing the sign-in sets a new password. The client's old password stops working.</p>
      </Panel>
      <Panel
        title="Status"
        extra={
          client.active ? (
            <Button variant="danger" size="small" onClick={() => open('turn-off')}>
              Turn off
            </Button>
          ) : (
            <Button size="small" onClick={() => setActive(true)} disabled={busy}>
              Turn on
            </Button>
          )
        }
      >
        <p className="ui3-muted">
          {client.active
            ? 'This client can sign in and its screens show promos. Turning it off stops both at once.'
            : 'This client cannot sign in. Its screens show the waiting message.'}
        </p>
      </Panel>
    </div>
  );
}

type Billing = {
  billed: boolean;
  balance: number;
  screens: number;
  off: number;
  price_per_month: number;
  next_end: string | null;
  free_screens: number;
  billable_screens: number;
  storage_extra_mb: number;
  default_free_screens: number;
  client_free_screens: number;
  default_free_storage_mb: number;
  client_free_storage_mb: number;
};

// Extra free screens and extra free storage for this client, added on top of the default for every client.
// Blank counts as 0. The oldest screens are the free ones, up to the free number (default plus extra).
function ClientFreeCard({ clientId, b, onSaved }: { clientId: number; b: Billing; onSaved: () => void }) {
  const [screensDraft, setScreensDraft] = useState<string>();
  const [storageDraft, setStorageDraft] = useState<string>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();
  const screensShown = screensDraft ?? String(b.client_free_screens);
  const storageShown = storageDraft ?? String(b.client_free_storage_mb);
  const screensExtra = screensShown === '' ? 0 : Number(screensShown);
  const storageExtra = storageShown === '' ? 0 : Number(storageShown);
  const freeNow = b.default_free_screens + screensExtra;

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const screens = screensExtra;
    const storage = storageExtra;
    if (!Number.isInteger(screens) || screens < 0 || screens > 1000) {
      setError('Enter extra free screens from 0 to 1000.');
      return;
    }
    if (!Number.isInteger(storage) || storage < 0 || storage > 10000) {
      setError('Enter extra free storage from 0 to 10000 MB.');
      return;
    }
    setBusy(true);
    setError(undefined);
    try {
      await api('PUT', `/console/clients/${clientId}/free`, { free_screens: screens, free_storage_mb: storage });
      setScreensDraft(undefined);
      setStorageDraft(undefined);
      onSaved();
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel title="Free screens and storage" subtitle="Extra free numbers for this client only. They add to the default for every client. Nothing is charged for them.">
      <div className="ui3-keys">
        <div>
          <span>Free screens now</span>
          <strong>{b.free_screens}</strong>
        </div>
        <div>
          <span>Screens paid monthly</span>
          <strong>{b.billable_screens}</strong>
        </div>
        <div>
          <span>Storage packs bought</span>
          <strong>{b.storage_extra_mb} MB</strong>
        </div>
      </div>
      <form id="client-free-form" onSubmit={onSubmit} noValidate className="ui3-stack">
        <FormField id="client-free-screens" label="Extra free screens" help={`On top of the default ${b.default_free_screens}. Blank means 0.`}>
          <NumberInput id="client-free-screens" min={0} max={1000} value={screensShown} onChange={(v) => { setScreensDraft(v); setError(undefined); }} />
        </FormField>
        <FormField id="client-free-storage" label="Extra free storage, in MB" help={`On top of the default ${b.default_free_storage_mb} MB. Blank means 0.`}>
          <NumberInput id="client-free-storage" min={0} max={10000} value={storageShown} onChange={(v) => { setStorageDraft(v); setError(undefined); }} />
        </FormField>
        <p className="ui3-muted">
          The oldest {freeNow} screens stay on at no charge. Other screens need a paid month.
        </p>
        <p className="ui3-muted">
          Breakdown: {count(b.screens, 'screen', 'screens')} in total, {b.free_screens} free, {b.billable_screens} paid monthly, {b.off} off now. A screen that stops being free stays on for one month at no charge.
        </p>
        <p className="ui3-muted">
          Storage this client may keep: {b.default_free_storage_mb + storageExtra + b.storage_extra_mb} MB ({b.default_free_storage_mb} default + {storageExtra} extra free + {b.storage_extra_mb} packs).
        </p>
        {error && (
          <p role="alert" className="ui3-error-box">
            {error}
          </p>
        )}
        <div className="ui3-form-actions">
          <Button type="submit" busy={busy}>
            Save free screens and storage
          </Button>
        </div>
      </form>
    </Panel>
  );
}

// Billing for this client: whether its screens need paid months, its wallet, and adding credit.
export function ClientBilling() {
  const { client } = useClientPane();
  const billing = useLoad<Billing>(`/console/clients/${client.id}/billing`);
  const b = billing.data;
  const [amount, setAmount] = useState('');
  const [note, setNote] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();

  async function run(action: () => Promise<unknown>) {
    setBusy(true);
    setError(undefined);
    try {
      await action();
      billing.reload();
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  function addCredit(e: FormEvent) {
    e.preventDefault();
    run(async () => {
      await api('POST', `/console/clients/${client.id}/credit`, { amount: Number(amount), note });
      setAmount('');
      setNote('');
    });
  }

  return (
    <div className="ui3-detail">
      {!b && (
        <Panel>
          <LoadMessage state={billing} failText="Could not load the billing." />
        </Panel>
      )}
      {b && (
        <>
          <Panel
            title="Billing"
            subtitle="When this is off, the screens stay on and nothing is charged."
            extra={
              <Button variant="secondary" size="small" busy={busy} onClick={() => run(() => api('PUT', `/console/clients/${client.id}/billing`, { billed: !b.billed }))}>
                {b.billed ? 'Turn off charging' : 'Turn on charging'}
              </Button>
            }
          >
            <div className="ui3-keys">
              <div>
                <span>Charging</span>
                <StatusBadge label={b.billed ? 'On' : 'Off'} tone={b.billed ? 'success' : 'neutral'} />
              </div>
              <div>
                <span>Wallet balance</span>
                <strong>IDR {b.balance.toLocaleString('en-US')}</strong>
              </div>
              <div>
                <span>Price per paid screen a month</span>
                {b.price_per_month ? <strong>IDR {b.price_per_month.toLocaleString('en-US')}</strong> : <span>No price set</span>}
              </div>
              <div>
                <span>Screens</span>
                <strong>{count(b.screens, 'screen', 'screens')}</strong>
              </div>
              <div>
                <span>Screens off now</span>
                <strong>{b.off}</strong>
              </div>
              <div>
                <span>Next paid month ends</span>
                <span>{b.next_end ? when(b.next_end) : '—'}</span>
              </div>
            </div>
            {error && (
              <p role="alert" className="ui3-error-box mt-4">
                {error}
              </p>
            )}
          </Panel>
          <ClientFreeCard clientId={client.id} b={b} onSaved={billing.reload} />
          <Panel title="Add credit" subtitle="Record money this client has paid you. It goes into the wallet. Nothing is charged for it.">
            <form onSubmit={addCredit} noValidate className="ui3-stack">
              <FormField id="credit-amount" label="Amount in rupiah" required>
                <span className="ui3-money" data-cur="IDR">
                  <MoneyInput id="credit-amount" value={Number(amount) || 0} onChange={(n) => setAmount(n ? String(n) : '')} />
                </span>
              </FormField>
              <FormField id="credit-note" label="Note" help="For example, the bank transfer reference.">
                <TextInput id="credit-note" maxLength={200} value={note} onChange={(e) => setNote(e.target.value)} />
              </FormField>
              <div className="ui3-form-actions">
                <Button type="submit" disabled={busy || !amount}>
                  Add credit
                </Button>
              </div>
            </form>
          </Panel>
        </>
      )}
    </div>
  );
}

export function ClientShare() {
  const { client } = useClientPane();
  const address = useLoad<DashboardAddress>('/console/dashboard-address');
  const [copied, setCopied] = useState<'ok' | 'fail'>();
  const link = address.data?.address ?? '';
  const note = `Sign in at ${link} with the email ${client.email}. Use the password we gave you.`;

  async function copy() {
    try {
      await navigator.clipboard.writeText(note);
      setCopied('ok');
    } catch {
      setCopied('fail');
    }
  }

  return (
    <div className="ui3-detail">
      <Panel title="Share with client" subtitle="Copy this note and send it to the client.">
        {address.data === undefined && <LoadMessage state={address} failText="Could not load the dashboard address." />}
        {address.data !== undefined && !link && (
          <p className="ui3-muted">
            No dashboard address is saved yet.{' '}
            <Link to="/dashboard?dialog=dashboard-address" className="ui3-link">
              Set it on the Dashboard page
            </Link>{' '}
            first.
          </p>
        )}
        {address.data !== undefined && link && (
          <>
            {client.email ? (
              <p className="rounded-md border border-line bg-sunken p-3 text-sm">{note}</p>
            ) : (
              <p className="ui3-muted">This client has no sign-in email yet. Set one under Sign-in and access first.</p>
            )}
            <div className="mt-4 flex flex-wrap items-center gap-3">
              <Button onClick={copy} disabled={!client.email}>
                Copy note
              </Button>
              <span role="status" className="ui3-muted text-sm">
                {copied === 'ok' ? 'Copied.' : copied === 'fail' ? 'Could not copy. Select the note above and copy it by hand.' : ''}
              </span>
            </div>
          </>
        )}
      </Panel>
    </div>
  );
}

// The client's name, sign-in email and time zone. Saving the email keeps the password; Change sign-in sets a new one.
// A client with no sign-in yet has no email here, so the email is not sent.
type ClientErrors = { name?: string; email?: string };

function ClientDialog({ client, onSaved, onClose }: { client: Client; onSaved: () => void; onClose: () => void }) {
  const hasSignIn = client.email !== '';
  const [name, setName] = useState(client.name);
  const [email, setEmail] = useState(client.email);
  const [zone, setZone] = useState(client.time_zone);
  const [errors, setErrors] = useState<ClientErrors>({});
  const [formError, setFormError] = useState<string>();
  const [busy, setBusy] = useState(false);

  const names = zoneNames();
  const zones = zone && !names.includes(zone) ? [zone, ...names] : names;

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const next: ClientErrors = {};
    if (!name.trim()) next.name = 'Give the client a name.';
    if (hasSignIn && !email.trim()) next.email = 'Enter the sign-in email.';
    if (next.name || next.email) {
      setErrors(next);
      return;
    }
    const body: { name: string; time_zone: string; email?: string } = { name: name.trim(), time_zone: zone };
    if (hasSignIn) body.email = email.trim();
    setBusy(true);
    setErrors({});
    setFormError(undefined);
    try {
      await api('PUT', `/console/clients/${client.id}`, body);
      onSaved();
    } catch (err) {
      // 409 means another sign-in already uses this email, so it is an email problem.
      if (err instanceof ApiError && err.status === 409) setErrors({ email: errorText(err) });
      else setFormError(errorText(err));
      setBusy(false);
    }
  }

  return (
    <Dialog
      open
      title="Edit client"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" data-cancel onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="client-form" busy={busy}>
            Save client
          </Button>
        </>
      }
    >
      <p className="ui3-muted">Changing the email does not change the password. Change sign-in sets a new password.</p>
      {formError && (
        <p role="alert" className="ui3-error-box mt-3">
          {formError}
        </p>
      )}
      <form id="client-form" onSubmit={onSubmit} noValidate className="mt-3 grid gap-4">
        <FormField id="client-name" label="Name" error={errors.name}>
          <TextInput
            id="client-name"
            invalid={!!errors.name}
            value={name}
            onChange={(e) => {
              setName(e.target.value);
              setErrors({});
              setFormError(undefined);
            }}
          />
        </FormField>
        <FormField
          id="client-email"
          label="Sign-in email"
          error={errors.email}
          help={hasSignIn ? undefined : 'This client has no sign-in yet. Create one under Sign-in and access.'}
        >
          <TextInput
            id="client-email"
            type="email"
            autoComplete="off"
            disabled={!hasSignIn}
            invalid={!!errors.email}
            value={email}
            onChange={(e) => {
              setEmail(e.target.value);
              setErrors({});
              setFormError(undefined);
            }}
          />
        </FormField>
        <FormField
          id="client-zone"
          label="Time zone"
          help="Changing the time zone moves this client's screen dates and the 'today' count."
        >
          <SelectInput id="client-zone" value={zone} onChange={(e) => setZone(e.target.value)}>
            {zones.map((z) => (
              <option key={z} value={z}>
                {z}
              </option>
            ))}
          </SelectInput>
        </FormField>
      </form>
    </Dialog>
  );
}

// Each field shows its own problem. A problem that is not about one field (for example a server failure) shows at the top of the form.
type SignInErrors = { email?: string; password?: string };

function SignInDialog({ client, onSaved, onClose }: { client: Client; onSaved: () => void; onClose: () => void }) {
  const [email, setEmail] = useState(client.email);
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState<SignInErrors>({});
  const [formError, setFormError] = useState<string>();
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const next: SignInErrors = {};
    if (!email.trim()) next.email = 'Enter the sign-in email.';
    if (password.length < 8) next.password = 'The password must be at least 8 characters.';
    if (next.email || next.password) {
      setErrors(next);
      return;
    }
    setBusy(true);
    setErrors({});
    setFormError(undefined);
    try {
      await api('POST', `/console/clients/${client.id}/reset-password`, { email: email.trim(), password });
      onSaved();
    } catch (err) {
      // 409 means another sign-in already uses this email, so it is an email problem.
      if (err instanceof ApiError && err.status === 409) setErrors({ email: errorText(err) });
      else setFormError(errorText(err));
      setBusy(false);
    }
  }

  return (
    <Dialog
      open
      title="Change sign-in"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" data-cancel onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="signin-form" busy={busy}>
            Save sign-in
          </Button>
        </>
      }
    >
      <p className="ui3-muted">Set the sign-in email and a new password. The client's old password stops working.</p>
      <form id="signin-form" onSubmit={onSubmit} noValidate className="mt-3 grid gap-4">
        <FormField id="signin-email" label="Sign-in email" error={errors.email}>
          <TextInput
            id="signin-email"
            type="email"
            autoComplete="off"
            value={email}
            onChange={(e) => {
              setEmail(e.target.value);
              setErrors({});
              setFormError(undefined);
            }}
          />
        </FormField>
        <FormField id="signin-password" label="New password" error={errors.password ?? formError} help="At least 8 characters. Give it to the client.">
          <TextInput
            id="signin-password"
            type="text"
            autoComplete="off"
            value={password}
            onChange={(e) => {
              setPassword(e.target.value);
              setErrors({});
              setFormError(undefined);
            }}
          />
        </FormField>
      </form>
    </Dialog>
  );
}
