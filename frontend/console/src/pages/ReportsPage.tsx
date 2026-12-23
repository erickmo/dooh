import { useState, type FormEvent, type ReactNode } from 'react';
import { Link, useNavigate } from 'react-router';
import { api, errorText } from '../api';
import { ChargingBadge } from '../components/Charging';
import { ListCard } from '../components/ListCard';
import { LoadMessage, type LoadState } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { SectionPage, type Section } from '../components/SectionPage';
import { useListPage } from '../data/useListPage';
import { useLoad } from '../data/useLoad';
import { count, dash, dayOf, monthOf, rupiah, when } from '../format';
import { Button, type Column, DetailList, Dialog, FormField, PageHeader, StatCard, StatusBadge, TextArea } from '../kit';
import type { Call, ClientReport, Money, MoneyReport, PaymentRow, PaymentsReport, SourceCount, Steps, StepsReport, Summary } from '../types';

// The business reports. Each section loads one report; the server works out every number (internal/store/reports.go).
// Small numbers show as counts, never as percentages: with a handful of clients a percentage misleads.

// The frame of one report: title, then the loading or failure line, then the report.
function Report<T>({ title, subtitle, state, children }: { title: string; subtitle: string; state: LoadState<T>; children: (data: T) => ReactNode }) {
  return (
    <div className="ui3-page">
      <PageHeader title={title} subtitle={subtitle} />
      {state.data === undefined || state.error ? (
        <Panel>
          <LoadMessage state={state} failText="Could not load the report." />
        </Panel>
      ) : (
        children(state.data)
      )}
    </div>
  );
}

const useReport = <T,>(name: string) => useLoad<T>(`/console/reports/${name}`);

// "+2 since last week". Nothing to compare with until a week has been recorded.
function change(now: number, before: number | undefined, show: (n: number) => string = String) {
  if (before === undefined) return 'Change shows after one week';
  const d = now - before;
  return d === 0 ? 'Same as a week ago' : `${d > 0 ? '+' : ''}${show(d)} since a week ago`;
}

const cash = (m: Money) => m.cash_online + m.cash_hand;
const earned = (m: Money) => m.screens + m.storage - m.refunds;

function SummaryReport() {
  const state = useReport<Summary>('summary');
  return (
    <Report title="Summary" subtitle="How the business stands today" state={state}>
      {({ now, week_ago, new_week, month, last_month, calls }) => (
        <>
          <div className="ui3-grid dash-stats">
            <StatCard label="Paying clients" value={now.paying_clients} hint={change(now.paying_clients, week_ago?.paying_clients)} icon="users" span={4} to="/reports?s=clients" />
            <StatCard label="Income a month" value={rupiah(now.run_rate)} hint={week_ago ? change(now.run_rate, week_ago.run_rate, rupiah) : 'If nothing changes'} icon="up" span={4} to="/reports?s=clients" />
            <StatCard label="Clients in use this week" value={`${now.live_clients} of ${now.clients}`} hint={`Had a TV on. ${count(new_week, 'new client', 'new clients')} this week`} icon="eye" span={4} to="/reports?s=steps" />
            <StatCard label="Money in, this month" value={rupiah(cash(month))} hint={`Last month ${rupiah(cash(last_month))}`} icon="down" span={4} to="/reports?s=money" />
            <StatCard label="Earned, this month" value={rupiah(earned(month))} hint={`Last month ${rupiah(earned(last_month))}`} icon="invoice" span={4} to="/reports?s=money" />
            <StatCard label="Clients to call" value={calls} hint={calls ? 'Open the call list' : 'Nobody to call now'} icon="bell" span={4} to="/reports?s=calls" />
          </div>
          <Panel title="What these mean">
            <DetailList
              look="rows"
              items={[
                { label: 'Paying clients', value: 'Clients who paid you real money and have a paid screen or storage now. Income a month is what those cost.' },
                { label: 'Money in', value: 'What clients paid you. Gifts and test payments do not count.' },
                { label: 'Earned', value: 'What clients spent from their wallets on screens and storage, less refunds.' },
                { label: 'Still in the wallets', value: `${rupiah(now.wallet_owed)}. You owe this to clients until they spend it.` },
                { label: 'Screens', value: `${now.screens} in all, ${now.paid_screens} paid, ${now.seen_screens} seen on a TV in the last 24 hours` },
              ]}
            />
          </Panel>
        </>
      )}
    </Report>
  );
}

const REASONS: Record<string, { label: string; tone: 'danger' | 'warning' | 'info' | 'success' }> = {
  stuck_payment: { label: 'Payment problem', tone: 'danger' },
  going_dark: { label: 'Going dark soon', tone: 'danger' },
  dark: { label: 'Went dark', tone: 'danger' },
  not_charged: { label: 'Not charged', tone: 'warning' },
  quiet_payer: { label: 'Paid, but TV is off', tone: 'warning' },
  ready_to_buy: { label: 'Ready to buy', tone: 'success' },
  stuck_sign_up: { label: 'Stuck at the start', tone: 'info' },
};

function CallsReport() {
  const state = useReport<Call[]>('calls');
  const [doing, setDoing] = useState<Call>();
  const columns: Column<Call>[] = [
    {
      key: 'client',
      label: 'Client',
      primary: true,
      render: (c) => (
        <span className="ui3-cell-main">
          <Link className="ui3-link" to={`/clients/${c.client_id}`}>{c.name}</Link>
          {c.email && <a className="ui3-muted" href={`mailto:${c.email}`}>{c.email}</a>}
        </span>
      ),
    },
    { key: 'reason', label: 'Reason', kind: 'badge', render: (c) => <StatusBadge label={REASONS[c.reason]?.label ?? c.reason} tone={REASONS[c.reason]?.tone} /> },
    { key: 'detail', label: 'Why', render: (c) => c.detail },
    { key: 'note', label: 'Last note', render: (c) => dash(c.last_note) },
    { key: 'done', label: 'Action', render: (c) => <Button variant="secondary" size="small" onClick={() => setDoing(c)}>Mark as done</Button> },
  ];
  return (
    <Report title="Call list" subtitle="Who to contact now, most urgent first. A client you mark as done stays off the list for that reason for 14 days." state={state}>
      {(list) => (
        <>
          <ListCard columns={columns} rows={list} rowKey={(c) => `${c.client_id}-${c.reason}`} emptyText="Nobody to call now." emptyHint="Clients show here when a payment fails, a screen is about to go off, or they look ready to buy more." />
          {doing && (
            <FollowUpDialog
              call={doing}
              onClose={() => setDoing(undefined)}
              onSaved={() => {
                setDoing(undefined);
                state.reload();
              }}
            />
          )}
        </>
      )}
    </Report>
  );
}

function FollowUpDialog({ call, onSaved, onClose }: { call: Call; onSaved: () => void; onClose: () => void }) {
  const [note, setNote] = useState('');
  const [error, setError] = useState<string>();
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(undefined);
    try {
      await api('POST', '/console/follow-ups', { client_id: call.client_id, reason: call.reason, note });
      onSaved();
    } catch (err) {
      setError(errorText(err));
      setBusy(false);
    }
  }

  return (
    <Dialog
      open
      title={`Done with ${call.name}?`}
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" data-cancel onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" form="follow-up-form" busy={busy}>
            Mark as done
          </Button>
        </>
      }
    >
      <p className="ui3-muted">{call.detail}</p>
      <form id="follow-up-form" onSubmit={onSubmit} noValidate className="grid gap-4">
        <FormField id="follow-up-note" label="What did the client say?" help="For example why they stopped. It shows beside the client next time.">
          <TextArea id="follow-up-note" maxLength={500} value={note} onChange={(e) => setNote(e.target.value)} />
        </FormField>
        {error && (
          <p role="alert" className="ui3-error-box">
            {error}
          </p>
        )}
      </form>
    </Dialog>
  );
}

const num = <T,>(key: string, label: string, get: (row: T) => ReactNode, sortable = false): Column<T> => ({ key, label, kind: 'number', sortable, render: get });

const STEP_COLUMNS: Column<Steps>[] = [
  { key: 'month', label: 'Joined in', primary: true, render: (s) => (s.month ? monthOf(s.month) : 'All time') },
  num('joined', 'Joined', (s) => s.joined),
  num('verified', 'Confirmed', (s) => s.verified),
  num('content', 'Added promo', (s) => s.content),
  num('screen', 'Made screen', (s) => s.screen),
  num('seen', 'On a TV', (s) => s.seen),
  num('topped', 'Paid in', (s) => s.topped_up),
  num('bought', 'Bought a screen', (s) => s.bought),
];

const SOURCE_COLUMNS: Column<SourceCount>[] = [
  { key: 'source', label: 'Came from', primary: true, render: (s) => (s.source === 'added by you' ? 'Added by you' : s.source || 'Not known') },
  num('joined', 'Joined', (s) => s.joined),
  num('seen', 'Opened it on a TV', (s) => s.seen),
  num('bought', 'Bought a screen', (s) => s.bought),
];

function StepsSection() {
  return (
    <Report title="From sign-up to paying" subtitle="How many clients reached each step. The biggest drop between two steps is the one to fix first." state={useReport<StepsReport>('steps')}>
      {(r) => (
        <>
          <ListCard columns={STEP_COLUMNS} rows={r.total.joined ? [r.total, ...r.months] : []} rowKey={(s) => s.month || 'all'} emptyText="No clients yet." emptyHint="Share your sign-up link. Each step fills in by itself." />
          <ListCard title="Where clients came from" subtitle="Add ?ref=instagram (or any name) to the sign-up link you share, and clients from that link are counted here." columns={SOURCE_COLUMNS} rows={r.sources} rowKey={(s) => s.source} emptyText="No clients yet." />
        </>
      )}
    </Report>
  );
}

function ClientsReport() {
  const state = useReport<ClientReport[]>('clients');
  return (
    <Report title="Client health" subtitle="Who pays, who uses it, and who went quiet" state={state}>
      {(rows) => <ClientTable rows={rows} />}
    </Report>
  );
}

function ClientTable({ rows }: { rows: ClientReport[] }) {
  const navigate = useNavigate();
  const columns: Column<ClientReport>[] = [
    {
      key: 'name',
      label: 'Client',
      primary: true,
      sortable: true,
      render: (c) => (
        <span className="ui3-cell-main">
          <strong>{c.name}</strong>
          <small>{c.last_login_at ? `Signed in ${dayOf(c.last_login_at)}` : 'No sign-in yet'}</small>
        </span>
      ),
    },
    { key: 'charging', label: 'Charging', kind: 'badge', render: (c) => <ChargingBadge billed={c.billed} off={c.off} billable={c.billable_screens} /> },
    num('screens', 'Paid screens', (c) => `${c.paid_screens} of ${c.screens}`, true),
    num('seen', 'TVs today', (c) => c.seen_24h, true),
    num('spend', 'A month', (c) => rupiah(c.monthly_spend), true),
    num('cash', 'Paid in', (c) => rupiah(c.cash_in), true),
    { key: 'end', label: 'Paid until', sortable: true, render: (c) => dayOf(c.next_end) },
  ];
  const list = useListPage(
    rows,
    {
      name: (c) => c.name.toLowerCase(),
      screens: (c) => c.paid_screens,
      seen: (c) => c.seen_24h,
      spend: (c) => c.monthly_spend,
      cash: (c) => c.cash_in,
      end: (c) => c.next_end ?? '9999',
    },
    [['end', 'asc']],
  );
  return <ListCard columns={columns} rows={list.rows} rowKey={(c) => String(c.id)} sort={list.sort} onSort={list.onSort} onRowClick={(c) => navigate(`/clients/${c.id}`)} emptyText="No clients yet." paging={list.paging} />;
}

const MONEY_COLUMNS: Column<Money>[] = [
  { key: 'month', label: 'Month', primary: true, render: (m) => monthOf(m.month) },
  num('opening', 'At start', (m) => rupiah(m.opening)),
  num('online', 'Paid online', (m) => rupiah(m.cash_online)),
  num('hand', 'By hand', (m) => rupiah(m.cash_hand)),
  num('gifts', 'Gifts, tests', (m) => rupiah(m.gifts)),
  num('screens', 'Screens', (m) => rupiah(m.screens)),
  num('storage', 'Storage', (m) => rupiah(m.storage)),
  num('refunds', 'Given back', (m) => rupiah(m.refunds)),
  num('closing', 'At end', (m) => <strong>{rupiah(m.closing)}</strong>),
];

function MoneySection() {
  return (
    <Report title="Money by month" subtitle="What is in all wallets. Start + paid online + added by hand + gifts − screens − storage + given back = end." state={useReport<MoneyReport>('money')}>
      {(r) => (
        <>
          {!r.balanced && (
            <p role="alert" className="ui3-error-box">
              The records do not match the wallets: records say {rupiah(r.entries_total)}, wallets hold {rupiah(r.wallets_total)}. Ask your developer to check before you use these numbers.
            </p>
          )}
          <ListCard columns={MONEY_COLUMNS} rows={r.months} rowKey={(m) => m.month} emptyText="No money has moved yet." emptyHint="The first payment or credit starts this report." />
          {r.balanced && r.months.length > 0 && <p className="ui3-muted">Checked: the records match the wallets, {rupiah(r.wallets_total)}.</p>}
        </>
      )}
    </Report>
  );
}

const STATUSES: Record<PaymentRow['status'], { label: string; tone: 'neutral' | 'success' | 'warning' | 'danger' }> = {
  pending: { label: 'Waiting', tone: 'neutral' },
  paid: { label: 'Paid, not delivered', tone: 'warning' },
  done: { label: 'Paid', tone: 'success' },
  failed: { label: 'Not paid', tone: 'neutral' },
  review: { label: 'Wrong amount', tone: 'danger' },
};

function bought(p: PaymentRow) {
  return [p.months > 0 && `${count(p.months, 'month', 'months')} of screens`, p.pack_qty > 0 && count(p.pack_qty, 'storage pack', 'storage packs')].filter(Boolean).join(', ');
}

const PAYMENT_COLUMNS: Column<PaymentRow>[] = [
  { key: 'client', label: 'Client', primary: true, render: (p) => <Link className="ui3-link" to={`/clients/${p.client_id}/billing`}>{dash(p.client)}</Link> },
  { key: 'status', label: 'Status', kind: 'badge', render: (p) => <StatusBadge label={STATUSES[p.status].label + (p.test ? ' (test)' : '')} tone={p.problem && p.status === 'failed' ? 'warning' : STATUSES[p.status].tone} /> },
  num('amount', 'Amount', (p) => rupiah(p.amount)),
  { key: 'what', label: 'For', render: (p) => dash(bought(p)) },
  { key: 'at', label: 'Started', render: (p) => when(p.created_at) },
  { key: 'order', label: 'Order number in Midtrans', render: (p) => p.order_id },
];

function PaymentsSection() {
  const state = useReport<PaymentsReport>('payments');
  return (
    <Report title="Online payments" subtitle="The last 30 days. Test payments are listed but not counted." state={state}>
      {(r) => (
        <>
          {r.review > 0 && (
            <p role="alert" className="ui3-error-box">
              {count(r.review, 'payment has', 'payments have')} a wrong amount. Nothing was credited. Find the order in Midtrans, then add the credit by hand or refund it.
            </p>
          )}
          <div className="ui3-grid dash-stats">
            <StatCard label="Paid" value={rupiah(r.paid_amount)} hint={`${r.paid} of ${count(r.opened, 'order', 'orders')}`} icon="check" span={6} to="/reports?s=payments" />
            <StatCard label="Started but not paid" value={r.unfinished} hint="These clients are on the call list, if they did not pay later" icon="clock" span={6} to="/reports?s=calls" />
          </div>
          <PaymentTable rows={r.orders} />
        </>
      )}
    </Report>
  );
}

function PaymentTable({ rows }: { rows: PaymentRow[] }) {
  const list = useListPage(rows, {}, [['at', 'desc']]);
  return <ListCard columns={PAYMENT_COLUMNS} rows={list.rows} rowKey={(p) => String(p.id)} emptyText="No online payments in the last 30 days." paging={list.paging} />;
}

const sections: Section[] = [
  { key: 'summary', label: 'Summary', page: <SummaryReport /> },
  { key: 'calls', label: 'Call list', page: <CallsReport /> },
  { key: 'steps', label: 'From sign-up to paying', page: <StepsSection /> },
  { key: 'clients', label: 'Client health', page: <ClientsReport /> },
  { key: 'money', label: 'Money by month', page: <MoneySection /> },
  { key: 'payments', label: 'Online payments', page: <PaymentsSection /> },
];

export default function ReportsPage() {
  return <SectionPage title="Reports" sections={sections} />;
}
