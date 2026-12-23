import { useNavigate } from 'react-router';
import { ChargingBadge } from '../components/Charging';
import Breadcrumbs from '../components/Breadcrumbs';
import { ListCard } from '../components/ListCard';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, Icon, PageHeader, StatusBadge, type Column } from '../kit';
import NewClientDialog from './ClientNew';
import { useDialogUrl } from '../data/dialogUrl';
import { useListPage } from '../data/useListPage';
import { useLoad } from '../data/useLoad';
import { dash, dayOf, rupiah } from '../format';
import type { Client, ClientReport } from '../types';

// New client has its own address: ?dialog=new-client.
export default function ClientsList() {
  const navigate = useNavigate();
  const clients = useLoad<Client[]>('/console/clients');
  // How each client is charged comes from the report. The list opens without it; the cells show a dash until it is there.
  const report = useLoad<ClientReport[]>('/console/reports/clients');
  const { dialog, open, close } = useDialogUrl();
  const byId = new Map(report.data?.map((r) => [r.id, r]));
  const charge = (c: Client) => byId.get(c.id);

  const columns: Column<Client>[] = [
    {
      key: 'name',
      label: 'Client',
      primary: true,
      sortable: true,
      render: (c) => (
        <span className="ui3-cell-main">
          <strong>{c.name}</strong>
          <small>{dash(c.email)}</small>
        </span>
      ),
    },
    {
      key: 'status',
      label: 'Status',
      kind: 'badge',
      sortable: true,
      render: (c) => <StatusBadge label={c.active ? 'On' : 'Turned off'} tone={c.active ? 'success' : 'danger'} />,
    },
    { key: 'groups', label: 'Screen groups', kind: 'number', sortable: true, render: (c) => c.group_count },
    { key: 'screens', label: 'Screens', kind: 'number', sortable: true, render: (c) => c.screen_count },
    {
      key: 'charging',
      label: 'Charging',
      sortable: true,
      render: (c) => {
        const r = charge(c);
        return r ? <ChargingBadge billed={r.billed} off={r.off} billable={r.billable_screens} /> : '—';
      },
    },
    { key: 'month', label: 'Pays a month', kind: 'number', sortable: true, render: (c) => (charge(c) ? rupiah(charge(c)!.monthly_spend) : '—') },
    { key: 'wallet', label: 'Wallet', kind: 'number', sortable: true, render: (c) => (charge(c) ? rupiah(charge(c)!.balance) : '—') },
    { key: 'until', label: 'Paid until', sortable: true, render: (c) => dayOf(charge(c)?.next_end) },
  ];
  const list = useListPage(
    clients.data,
    {
      name: (c) => c.name,
      status: (c) => (c.active ? 'On' : 'Off'),
      groups: (c) => c.group_count,
      screens: (c) => c.screen_count,
      charging: (c) => (charge(c)?.billed ? 1 + (charge(c)?.off ?? 0) : 0),
      month: (c) => charge(c)?.monthly_spend ?? 0,
      wallet: (c) => charge(c)?.balance ?? 0,
      until: (c) => charge(c)?.next_end ?? '9999',
    },
    [['name', 'asc']],
  );

  return (
    <div className="ui3-page clients-page">
      <Breadcrumbs items={[{ label: 'Clients' }]} />
      <PageHeader
        title="Clients"
        count={clients.data?.length}
        subtitle="A client is one customer. It signs in to its own dashboard and sees only its own screen groups and screens."
        actions={
          <Button onClick={() => open('new-client')}>
            <Icon name="plus" size={14} /> New client
          </Button>
        }
      />
      {clients.data === undefined ? (
        <Panel>
          <LoadMessage state={clients} failText="Could not load clients." />
        </Panel>
      ) : (
        <ListCard
          columns={columns}
          rows={list.rows}
          rowKey={(c) => String(c.id)}
          sort={list.sort}
          onSort={list.onSort}
          onRowClick={(c) => navigate(`/clients/${c.id}`)}
          emptyText="No clients yet. Add one with New client."
          paging={list.paging}
        />
      )}
      {dialog === 'new-client' && <NewClientDialog onCreated={(c) => navigate(`/clients/${c.id}`, { replace: true })} onClose={close} />}
    </div>
  );
}
