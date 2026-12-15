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
import { count, dash, money } from '../format'
import type { Content, Group, Station, Template } from '../types'
import ContentDialog from './ContentDialog'
import GroupDialog from './GroupDialog'
import StationDialog from './StationDialog'

// "2026-12-01 to 2026-12-31", or an em dash when neither date is set.
function dateRange(c: Content): string {
  return c.promo_start || c.promo_end ? `${dash(c.promo_start)} to ${dash(c.promo_end)}` : '—'
}

const contentColumns: Column<Content>[] = [
  { key: 'name', header: 'Name', render: (c) => c.name },
  { key: 'promo_title', header: 'Promo title', render: (c) => dash(c.promo_title) },
  { key: 'price', header: 'Price', align: 'end', nowrap: true, render: (c) => money(c.price, c.currency) },
  { key: 'old_price', header: 'Old price', align: 'end', nowrap: true, render: (c) => (Number(c.old_price) > 0 ? money(c.old_price, c.currency) : '—') },
  { key: 'dates', header: 'Dates', nowrap: true, render: dateRange },
]

// One station group: its layout and timing, its promo slides (add, edit, delete), its screens, and delete.
export default function GroupDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const group = useLoad<Group>(`/admin/groups/${id}`)
  const stations = useLoad<Station[]>('/admin/stations')
  const templates = useLoad<Template[]>('/admin/templates')
  const contents = useLoad<Content[]>(`/admin/groups/${id}/contents`)
  const [editing, setEditing] = useState(false)
  const [creating, setCreating] = useState(false)
  // undefined content: a new promo slide; a content: that slide's edit dialog
  const [contentDialog, setContentDialog] = useState<{ content?: Content } | null>(null)
  const [contentDelete, setContentDelete] = useState<Content>()
  const [contentDeleteBusy, setContentDeleteBusy] = useState(false)
  const [contentDeleteError, setContentDeleteError] = useState<string>()
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState<string>()

  const g = group.data
  const groupStations = (stations.data ?? []).filter((s) => s.group_id === Number(id))
  const hasScreens = groupStations.length > 0
  const templateName = (templateID: string) => dash(templates.data?.find((t) => t.id === templateID)?.name ?? templateID)
  const stationColumns: Column<Station>[] = [
    { key: 'name', header: 'Name', render: (s) => s.name },
    { key: 'template', header: 'Template', render: (s) => templateName(s.template) },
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

  async function removeContent() {
    if (!contentDelete) return
    setContentDeleteBusy(true)
    setContentDeleteError(undefined)
    try {
      await api('DELETE', `/admin/contents/${contentDelete.id}`)
      setContentDelete(undefined)
      contents.reload()
    } catch (err) {
      setContentDeleteError(errorText(err))
    } finally {
      setContentDeleteBusy(false)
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
            <Card title="Layout and timing" subtitle="Screens that use group settings show these.">
              <dl className="detail-grid">
                <dt>Template</dt>
                <dd>{templateName(g.template)}</dd>
                <dt>Seconds per slide</dt>
                <dd>{g.slide_seconds}</dd>
                <dt>Refresh every</dt>
                <dd>{g.refresh_seconds} seconds</dd>
                {g.template === 'grid' && (
                  <>
                    <dt>Items per page</dt>
                    <dd>{g.items_per_page}</dd>
                  </>
                )}
              </dl>
            </Card>
            <Card
              title="Promo slides"
              span="full"
              subtitle="Every screen in this group shows these slides."
              action={
                <button type="button" className="btn-primary" onClick={() => setContentDialog({})}>
                  <Plus size={16} aria-hidden="true" /> New promo slide
                </button>
              }
            >
              {contents.error && <LoadMessage state={contents} failText="Could not load the promo slides." />}
              <DataTable
                rows={contents.data ?? []}
                columns={contentColumns}
                onRowClick={(c) => setContentDialog({ content: c })}
                loading={contents.loading && contents.data === undefined}
                empty={contents.error ? null : 'No promo slides yet. Add one with New promo slide.'}
              />
            </Card>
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
                columns={stationColumns}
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
      {contentDialog && g && (
        <ContentDialog
          groupId={Number(id)}
          content={contentDialog.content}
          onSaved={() => {
            setContentDialog(null)
            contents.reload()
          }}
          onDelete={contentDialog.content ? () => {
            setContentDelete(contentDialog.content)
            setContentDialog(null)
          } : undefined}
          onClose={() => setContentDialog(null)}
        />
      )}

      <ConfirmDialog
        open={!!contentDelete}
        title="Delete this promo slide?"
        message="The slide and its picture are removed from every screen in this group. This cannot be undone."
        confirmLabel="Delete"
        danger
        busy={contentDeleteBusy}
        error={contentDeleteError}
        onConfirm={removeContent}
        onCancel={() => {
          setContentDelete(undefined)
          setContentDeleteError(undefined)
        }}
      />
      <ConfirmDialog
        open={deleteOpen}
        title="Delete this station group?"
        message="The group, its promo slides and their pictures are removed. This cannot be undone."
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
