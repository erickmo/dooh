import { useNavigate } from 'react-router';
import Breadcrumbs from '../components/Breadcrumbs';
import { ListCard } from '../components/ListCard';
import { LoadMessage } from '../components/LoadMessage';
import { Panel } from '../components/Panel';
import { Button, Icon, PageHeader, StatusBadge, type Column } from '../kit';
import NewClientDialog from './ClientNew';
import { useDialogUrl } from '../data/dialogUrl';
import { useListPage } from '../data/useListPage';
import { useLoad } from '../data/useLoad';
import { count, dash } from '../format';
import type { Client } from '../types';

// New client has its own address: ?dialog=new-client.
export default function ClientsList() {
  const navigate = useNavigate();
  const clients = useLoad<Client[]>('/console/clients');
  const { dialog, open, close } = useDialogUrl();

  const columns: Column<Client>[] = [
    { key: 'name', label: 'Name', primary: true, sortable: true, render: (c) => c.name },
    { key: 'email', label: 'Sign-in email', sortable: true, render: (c) => dash(c.email) },
    {
      key: 'status',
      label: 'Status',
      kind: 'badge',
      sortable: true,
      render: (c) => <StatusBadge label={c.active ? 'On' : 'Turned off'} tone={c.active ? 'success' : 'danger'} />,
    },
    { key: 'groups', label: 'Screen groups', kind: 'number', sortable: true, render: (c) => c.group_count },
    { key: 'screens', label: 'Screens', kind: 'number', sortable: true, render: (c) => c.screen_count },
  ];
  const list = useListPage(
    clients.data,
    {
      name: (c) => c.name,
      email: (c) => c.email,
      status: (c) => (c.active ? 'On' : 'Off'),
      groups: (c) => c.group_count,
      screens: (c) => c.screen_count,
    },
    [['name', 'asc']],
  );

  return (
    <div className="ui3-page">
      <Breadcrumbs items={[{ label: 'Clients' }]} />
      <PageHeader
        title="Clients"
        subtitle={clients.data ? count(clients.data.length, 'client', 'clients') : undefined}
        actions={
          <Button onClick={() => open('new-client')}>
            <Icon name="plus" size={14} /> New client
          </Button>
        }
      />
      <p className="ui3-muted">A client is one customer. It signs in to its own dashboard and sees only its own screen groups and screens.</p>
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
