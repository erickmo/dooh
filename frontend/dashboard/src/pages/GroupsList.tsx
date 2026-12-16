import { useNavigate } from 'react-router'
import { Plus } from 'lucide-react'
import DataTable, { Pager, type Column } from '../components/DataTable'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { PageHeader } from '../components/ui'
import { useDialogUrl } from '../data/dialogUrl'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Group } from '../types'
import GroupDialog from './GroupDialog'

// Station groups: every screen belongs to one group. Row opens the group. New group has its own address: ?dialog=new-group.
export default function GroupsList() {
  const navigate = useNavigate()
  const groups = useLoad<Group[]>('/admin/groups')
  const { dialog, open, close } = useDialogUrl()
  const columns: Column<Group>[] = [
    { key: 'name', header: 'Name', sortBy: (g) => g.name, render: (g) => g.name },
    { key: 'screens', header: 'Screens', align: 'end', sortBy: (g) => g.station_count, render: (g) => g.station_count },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(groups.data, columns)

  return (
    <>
      <Breadcrumbs items={[{ label: 'Station groups' }]} />
      <PageHeader
        title="Station groups"
        subtitle={groups.data && count(groups.data.length, 'group', 'groups')}
        actions={
          <button type="button" className="btn-primary" onClick={() => open('new-group')}>
            <Plus size={16} aria-hidden="true" /> New station group
          </button>
        }
      />
      <p className="muted">A station group holds the look, timing, logo, colours, news and promo slides. Every screen belongs to one group.</p>
      {groups.error && <LoadMessage state={groups} failText="Could not load station groups." />}
      <section className="card">
        <DataTable
          rows={page}
          columns={columns}
          sortBy={sortKey}
          sortOrder={sortOrder}
          onSort={list.toggleSort}
          onRowClick={(g) => navigate(`/groups/${g.id}`)}
          loading={groups.loading && groups.data === undefined}
          empty={groups.error ? null : 'No station groups yet. Add one with New station group.'}
        />
        <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
      </section>
      {dialog === 'new-group' && (
        <GroupDialog
          onSaved={(g) => navigate(`/groups/${g.id}`, { replace: true })}
          onClose={close}
        />
      )}
    </>
  )
}
