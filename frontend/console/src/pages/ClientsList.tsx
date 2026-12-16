import { useNavigate } from 'react-router'
import { Plus } from 'lucide-react'
import DataTable, { Pager, type Column } from '../components/DataTable'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { Badge, PageHeader } from '../components/ui'
import NewClientDialog from './ClientNew'
import { useDialogUrl } from '../data/dialogUrl'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { count, dash } from '../format'
import type { Client } from '../types'

// New client has its own address: ?dialog=new-client.
export default function ClientsList() {
  const navigate = useNavigate()
  const clients = useLoad<Client[]>('/console/clients')
  const { dialog, open, close } = useDialogUrl()

  const columns: Column<Client>[] = [
    { key: 'name', header: 'Name', sortBy: (c) => c.name, render: (c) => c.name },
    { key: 'email', header: 'Sign-in email', sortBy: (c) => c.email, render: (c) => dash(c.email) },
    {
      key: 'status',
      header: 'Status',
      nowrap: true,
      sortBy: (c) => (c.active ? 'On' : 'Off'),
      render: (c) => <Badge tone={c.active ? 'ok' : 'danger'}>{c.active ? 'On' : 'Turned off'}</Badge>,
    },
    { key: 'groups', header: 'Station groups', align: 'end', sortBy: (c) => c.group_count, render: (c) => c.group_count },
    { key: 'screens', header: 'Screens', align: 'end', sortBy: (c) => c.screen_count, render: (c) => c.screen_count },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(clients.data, columns)

  return (
    <>
      <Breadcrumbs items={[{ label: 'Clients' }]} />
      <PageHeader
        title="Clients"
        subtitle={clients.data && count(clients.data.length, 'client', 'clients')}
        actions={
          <button type="button" className="btn-primary" onClick={() => open('new-client')}>
            <Plus size={16} aria-hidden="true" /> New client
          </button>
        }
      />
      <p className="muted">A client is one customer. It signs in to its own dashboard and sees only its own station groups and screens.</p>
      {clients.error && <LoadMessage state={clients} failText="Could not load clients." />}
      <section className="card">
        <DataTable
          rows={page}
          columns={columns}
          sortBy={sortKey}
          sortOrder={sortOrder}
          onSort={list.toggleSort}
          onRowClick={(c) => navigate(`/clients/${c.id}`)}
          loading={clients.loading && clients.data === undefined}
          empty={clients.error ? null : 'No clients yet. Add one with New client.'}
        />
        <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
      </section>
      {dialog === 'new-client' && (
        <NewClientDialog
          onCreated={(c) => navigate(`/clients/${c.id}`, { replace: true })}
          onClose={close}
        />
      )}
    </>
  )
}
