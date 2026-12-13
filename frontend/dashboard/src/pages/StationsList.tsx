import { useState } from 'react'
import { useNavigate } from 'react-router'
import { Plus } from 'lucide-react'
import DataTable, { Pager, type Column } from '../components/DataTable'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { PageHeader } from '../components/ui'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { count, dash } from '../format'
import type { Station, Template } from '../types'
import StationDialog from './StationDialog'

export default function StationsList() {
  const navigate = useNavigate()
  const stations = useLoad<Station[]>('/admin/stations')
  const templates = useLoad<Template[]>('/admin/templates')
  const [creating, setCreating] = useState(false)

  const templateName = (s: Station) => dash(templates.data?.find((t) => t.id === s.template)?.name ?? s.template)
  const columns: Column<Station>[] = [
    { key: 'name', header: 'Name', sortBy: (s) => s.name, render: (s) => s.name },
    { key: 'group', header: 'Group', sortBy: (s) => s.group_name, render: (s) => dash(s.group_name) },
    { key: 'template', header: 'Template', sortBy: templateName, render: templateName },
    { key: 'size', header: 'Screen size', nowrap: true, render: (s) => `${s.width} × ${s.height}` },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(stations.data, columns)

  return (
    <>
      <Breadcrumbs items={[{ label: 'Stations' }]} />
      <PageHeader
        title="Stations"
        subtitle={stations.data && count(stations.data.length, 'screen', 'screens')}
        actions={
          <button type="button" className="btn-primary" onClick={() => setCreating(true)}>
            <Plus size={16} aria-hidden="true" /> New station
          </button>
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
          empty={stations.error ? null : 'No screens yet. Add one with New station.'}
        />
        <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
      </section>
      {creating && (
        <StationDialog
          onSaved={(s) => {
            setCreating(false)
            navigate(`/stations/${s.id}`)
          }}
          onClose={() => setCreating(false)}
        />
      )}
    </>
  )
}
