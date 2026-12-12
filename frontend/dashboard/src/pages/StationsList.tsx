import { Link, useNavigate } from 'react-router'
import { Plus } from 'lucide-react'
import DataTable, { Pager, type Column } from '../components/DataTable'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { PageHeader } from '../components/ui'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { count, dash } from '../format'
import type { Design, Station } from '../types'

export default function StationsList() {
  const navigate = useNavigate()
  const stations = useLoad<Station[]>('/admin/stations')
  const designs = useLoad<Design[]>('/admin/designs')

  const designName = (s: Station) => dash(designs.data?.find((d) => d.id === s.design)?.name ?? s.design)
  const columns: Column<Station>[] = [
    { key: 'name', header: 'Name', sortBy: (s) => s.name, render: (s) => s.name },
    { key: 'design', header: 'Design', sortBy: designName, render: designName },
    { key: 'size', header: 'Screen size', nowrap: true, render: (s) => `${s.width} × ${s.height}` },
    { key: 'connection', header: 'Data connection', sortBy: (s) => s.connection_name ?? '', render: (s) => dash(s.connection_name) },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(stations.data, columns)

  return (
    <>
      <Breadcrumbs items={[{ label: 'Stations' }]} />
      <PageHeader
        title="Stations"
        subtitle={stations.data && count(stations.data.length, 'screen', 'screens')}
        actions={
          <Link to="/stations/new" className="btn-primary">
            <Plus size={16} aria-hidden="true" /> New station
          </Link>
        }
      />
      {stations.error && <LoadMessage state={stations} failText="Could not load screens." />}
      <section className="card">
        <DataTable
          rows={page}
          columns={columns}
          sortBy={sortKey}
          sortOrder={sortOrder}
          onSort={list.toggleSort}
          onRowClick={(s) => navigate(`/stations/${s.id}`)}
          loading={stations.loading && stations.data === undefined}
          empty="No screens yet. Add one with New station."
        />
        <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
      </section>
    </>
  )
}
