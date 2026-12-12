import { Link, useNavigate } from 'react-router'
import { Plus } from 'lucide-react'
import DataTable, { Pager, type Column } from '../components/DataTable'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { PageHeader } from '../components/ui'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { count, dash } from '../format'
import { TYPE_LABEL } from '../connectionTypes'
import type { Connection } from '../types'

export default function ConnectionsList() {
  const navigate = useNavigate()
  const connections = useLoad<Connection[]>('/admin/connections')
  const columns: Column<Connection>[] = [
    { key: 'name', header: 'Name', sortBy: (c) => c.name, render: (c) => c.name },
    { key: 'type', header: 'Type', sortBy: (c) => TYPE_LABEL[c.type] ?? c.type, render: (c) => dash(TYPE_LABEL[c.type] ?? c.type) },
    { key: 'base_url', header: 'Address', sortBy: (c) => c.base_url, render: (c) => dash(c.base_url) },
    { key: 'price_list', header: 'Price list', sortBy: (c) => c.price_list ?? '', render: (c) => dash(c.price_list) },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(connections.data, columns)

  return (
    <>
      <Breadcrumbs items={[{ label: 'Connections' }]} />
      <PageHeader
        title="Connections"
        subtitle={connections.data && count(connections.data.length, 'connection', 'connections')}
        actions={
          <Link to="/connections/new" className="btn-primary">
            <Plus size={16} aria-hidden="true" /> New connection
          </Link>
        }
      />
      {connections.error && <LoadMessage state={connections} failText="Could not load connections." />}
      <section className="card">
        <DataTable
          rows={page}
          columns={columns}
          sortBy={sortKey}
          sortOrder={sortOrder}
          onSort={list.toggleSort}
          onRowClick={(c) => navigate(`/connections/${c.id}`)}
          loading={connections.loading && connections.data === undefined}
          empty="No connections yet. Add one with New connection."
        />
        <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
      </section>
    </>
  )
}
