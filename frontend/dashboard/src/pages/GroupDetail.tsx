import { useState } from 'react'
import { useNavigate, useParams } from 'react-router'
import { Plus } from 'lucide-react'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import DataTable, { type Column } from '../components/DataTable'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { count, dash } from '../format'
import type { Group, Station, Template } from '../types'
import GroupDialog from './GroupDialog'
import StationDialog from './StationDialog'

// One station group: its name (edit), delete (only when it has no screens), and the screens in it.
export default function GroupDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const group = useLoad<Group>(`/admin/groups/${id}`)
  const stations = useLoad<Station[]>('/admin/stations')
  const templates = useLoad<Template[]>('/admin/templates')
  const [editing, setEditing] = useState(false)
  const [creating, setCreating] = useState(false)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState<string>()

  const g = group.data
  const groupStations = (stations.data ?? []).filter((s) => s.group_id === Number(id))
  const hasScreens = groupStations.length > 0
  const templateName = (s: Station) => dash(templates.data?.find((t) => t.id === s.template)?.name ?? s.template)
  const columns: Column<Station>[] = [
    { key: 'name', header: 'Name', render: (s) => s.name },
    { key: 'template', header: 'Template', render: templateName },
    { key: 'size', header: 'Screen size', nowrap: true, render: (s) => `${s.width} × ${s.height}` },
  ]

  async function remove() {
    setDeleteBusy(true)
    setDeleteError(undefined)
    try {
      await api('DELETE', `/admin/groups/${id}`)
      navigate('/groups', { replace: true })
    } catch (err) {
      setDeleteError(errorText(err)) // 409: a screen still uses this group
      setDeleteBusy(false)
    }
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'Station groups', to: '/groups' }, { label: g?.name ?? 'Station group' }]} />
      <PageHeader
        title={g?.name ?? 'Station group'}
        subtitle={stations.data && count(groupStations.length, 'screen', 'screens')}
        actions={
          g && (
            <button type="button" className="btn-primary" onClick={() => setEditing(true)}>
              Edit
            </button>
          )
        }
      />
      {!g && <LoadMessage state={group} failText="Could not load this station group." />}
      {g && (
        <>
          <div className="detail-cards">
            <Card
              title="Stations in this group"
              span="full"
              action={
                <button type="button" className="btn-primary" onClick={() => setCreating(true)}>
                  <Plus size={16} aria-hidden="true" /> New station
                </button>
              }
            >
              {stations.error && <LoadMessage state={stations} failText="Could not load the screens." />}
              <DataTable
                rows={groupStations}
                columns={columns}
                onRowClick={(s) => navigate(`/stations/${s.id}`)}
                loading={stations.loading && stations.data === undefined}
                empty={stations.error ? null : 'No screens in this group yet. Add one with New station.'}
              />
            </Card>
          </div>
          {hasScreens && (
            <p className="muted">
              This group has {count(groupStations.length, 'screen', 'screens')}. Move or delete them before you delete the group.
            </p>
          )}
          <div className="promo-danger">
            <button type="button" className="btn-danger" disabled={hasScreens} onClick={() => setDeleteOpen(true)}>
              Delete
            </button>
          </div>
        </>
      )}

      {editing && g && (
        <GroupDialog
          group={g}
          onSaved={() => {
            setEditing(false)
            group.reload()
          }}
          onClose={() => setEditing(false)}
        />
      )}
      {creating && (
        <StationDialog
          groupId={Number(id)}
          onSaved={() => {
            setCreating(false)
            stations.reload()
          }}
          onClose={() => setCreating(false)}
        />
      )}

      <ConfirmDialog
        open={deleteOpen}
        title="Delete this station group?"
        message="The group is removed. This cannot be undone."
        confirmLabel="Delete"
        danger
        busy={deleteBusy}
        error={deleteError}
        onConfirm={remove}
        onCancel={() => {
          setDeleteOpen(false)
          setDeleteError(undefined)
        }}
      />
    </>
  )
}
