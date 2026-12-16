import { useNavigate } from 'react-router'
import { Plus } from 'lucide-react'
import DataTable, { Pager, type Column } from '../components/DataTable'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { PageHeader } from '../components/ui'
import { useDialogUrl } from '../data/dialogUrl'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { count, dash } from '../format'
import type { Station, Template } from '../types'
import StationDialog from './StationDialog'

// New screen has its own address: ?dialog=new-station.
export default function StationsList() {
  const navigate = useNavigate()
  const stations = useLoad<Station[]>('/admin/stations')
  const templates = useLoad<Template[]>('/admin/templates')
  const { dialog, open, close } = useDialogUrl()

  const templateName = (s: Station) => dash(templates.data?.find((t) => t.id === s.template)?.name ?? s.template)
  const columns: Column<Station>[] = [
    { key: 'name', header: 'Name', sortBy: (s) => s.name, render: (s) => s.name },
    { key: 'group', header: 'Group', sortBy: (s) => s.group_name, render: (s) => dash(s.group_name) },
    { key: 'template', header: 'Template', sortBy: templateName, render: templateName },
    { key: 'size', header: 'Screen size', nowrap: true, render: (s) => `${s.width} × ${s.height}` },
    { key: 'slides', header: 'Group promo slides', nowrap: true, sortBy: (s) => s.content_count, render: (s) => s.content_count },
    { key: 'settings', header: 'Settings', nowrap: true, render: (s) => (s.use_group_settings ? 'Group' : 'Own') },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(stations.data, columns)

  return (
    <>
      <Breadcrumbs items={[{ label: 'Screens' }]} />
      <PageHeader
        title="Screens"
        subtitle={stations.data && count(stations.data.length, 'screen', 'screens')}
        actions={
          <button type="button" className="btn-primary" onClick={() => open('new-station')}>
            <Plus size={16} aria-hidden="true" /> New screen
          </button>
        }
      />
      <p className="muted">A screen is one TV. It belongs to one station group and shows that group’s promo slides.</p>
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
          empty={stations.error ? null : 'No screens yet. Add one with New screen.'}
        />
        <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
      </section>
      {dialog === 'new-station' && (
        <StationDialog
          onSaved={(s) => navigate(`/stations/${s.id}`, { replace: true })}
          onClose={close}
        />
      )}
    </>
  )
}
