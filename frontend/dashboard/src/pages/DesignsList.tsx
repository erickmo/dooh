import DataTable, { Pager, type Column } from '../components/DataTable'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { PageHeader } from '../components/ui'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Design } from '../types'

// Read only: designs are files on the server. No row click, no actions.
export default function DesignsList() {
  const designs = useLoad<Design[]>('/admin/designs')
  const columns: Column<Design>[] = [
    { key: 'name', header: 'Name', sortBy: (d) => d.name, render: (d) => d.name },
    { key: 'screens', header: 'Screens using it', align: 'end', sortBy: (d) => d.station_count, render: (d) => d.station_count },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(designs.data, columns)

  return (
    <>
      <Breadcrumbs items={[{ label: 'Designs' }]} />
      <PageHeader title="Designs" subtitle={designs.data && count(designs.data.length, 'design', 'designs')} />
      {designs.error && <LoadMessage state={designs} failText="Could not load designs." />}
      <section className="card">
        <DataTable
          rows={page}
          columns={columns}
          sortBy={sortKey}
          sortOrder={sortOrder}
          onSort={list.toggleSort}
          loading={designs.loading && designs.data === undefined}
          empty="No designs found."
        />
        <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
      </section>
    </>
  )
}
