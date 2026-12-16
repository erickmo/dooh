import { useState } from 'react'
import { useNavigate, useParams } from 'react-router'
import { Plus } from 'lucide-react'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import type { Column } from '../components/DataTable'
import PagedTable from '../components/PagedTable'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { sectionsOf } from '../data/sections'
import { count, dash, money } from '../format'
import type { Content, Group, Section, Station, Template } from '../types'
import ContentDialog from './ContentDialog'
import GroupDialog from './GroupDialog'
import SectionDialog from './SectionDialog'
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

// One station group: its layout and timing, its sections and promo slides (add, edit, delete), its screens, and delete.
// Each dialog has its own address, for example ?dialog=edit-content&item=5 (see data/dialogUrl.ts).
export default function GroupDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { dialog, item, open, close } = useDialogUrl()
  const group = useLoad<Group>(`/admin/groups/${id}`)
  const stations = useLoad<Station[]>('/admin/stations')
  const templates = useLoad<Template[]>('/admin/templates')
  const contents = useLoad<Content[]>(`/admin/groups/${id}/contents`)
  const sections = useLoad<Section[]>(`/admin/groups/${id}/sections`)
  const [sectionDeleteBusy, setSectionDeleteBusy] = useState(false)
  const [sectionDeleteError, setSectionDeleteError] = useState<string>()
  const [contentDeleteBusy, setContentDeleteBusy] = useState(false)
  const [contentDeleteError, setContentDeleteError] = useState<string>()
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState<string>()

  const g = group.data
  const groupStations = (stations.data ?? []).filter((s) => s.group_id === Number(id))
  const hasScreens = groupStations.length > 0
  const templateName = (templateID: string) => dash(templates.data?.find((t) => t.id === templateID)?.name ?? templateID)
  const stationColumns: Column<Station>[] = [
    { key: 'name', header: 'Name', render: (s) => s.name },
    { key: 'template', header: 'Template', render: (s) => templateName(s.template) },
    { key: 'settings', header: 'Settings', nowrap: true, render: (s) => (s.use_group_settings ? 'Group' : 'Own') },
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

  async function removeContent(target: Content | undefined) {
    if (!target) return
    setContentDeleteBusy(true)
    setContentDeleteError(undefined)
    try {
      await api('DELETE', `/admin/contents/${target.id}`)
      close()
      contents.reload()
    } catch (err) {
      setContentDeleteError(errorText(err))
    } finally {
      setContentDeleteBusy(false)
    }
  }

  // Its promo slides move to "No section", and a screen that showed only this section shows all of them again.
  async function removeSection(target: Section | undefined) {
    if (!target) return
    setSectionDeleteBusy(true)
    setSectionDeleteError(undefined)
    try {
      await api('DELETE', `/admin/sections/${target.id}`)
      close()
      sections.reload()
      contents.reload()
    } catch (err) {
      setSectionDeleteError(errorText(err))
    } finally {
      setSectionDeleteBusy(false)
    }
  }

  const allContents = contents.data ?? []
  const sectionList = sections.data ?? []
  const sectionName = (id: number) => dash(sectionList.find((sec) => sec.id === id)?.name)
  const inSection = (sectionID: number) => allContents.filter((c) => c.section_id === sectionID)
  const withoutSection = allContents.filter((c) => c.section_id === 0)
  const emptyNoSection = sectionList.length > 0 ? 'No promo slides without a section.' : 'No promo slides yet.'
  // The slide or section named in the address. Undefined until the list has loaded, or when the address names none.
  const editingContent = dialog === 'edit-content' ? allContents.find((c) => c.id === item) : undefined
  const renamingSection = dialog === 'rename-section' ? sectionList.find((s) => s.id === item) : undefined
  // A delete confirm opens only for a row in this group's list, so a crafted address cannot name another row.
  const deletingContent = dialog === 'delete-content' ? allContents.find((c) => c.id === item) : undefined
  const deletingSection = dialog === 'delete-section' ? sectionList.find((s) => s.id === item) : undefined

  return (
    <>
      <Breadcrumbs items={[{ label: 'Station groups', to: '/groups' }, { label: g?.name ?? 'Station group' }]} />
      <PageHeader
        title={g?.name ?? 'Station group'}
        subtitle={stations.data && count(groupStations.length, 'screen', 'screens')}
        actions={
          g && (
            <button type="button" className="btn-primary" onClick={() => open('edit-group')}>
              Edit
            </button>
          )
        }
      />
      {!g && <LoadMessage state={group} failText="Could not load this station group." />}
      {g && (
        <>
          <div className="detail-cards">
            <Card title="Branding" subtitle="The logo and news show on every screen in this group, whatever the screen’s settings. The background colour shows on Classic, Grid and Two grids only.">
              <dl className="detail-grid">
                <dt>Logo</dt>
                <dd>{g.logo ? `On, at the ${g.logo_side} of the footer` : 'Off'}</dd>
                <dt>Accent color</dt>
                <dd>
                  <span className="brand-swatch" style={{ background: g.color }} aria-hidden="true" />
                  {dash(g.color)}
                </dd>
                <dt>Background color</dt>
                <dd>
                  <span className="brand-swatch" style={{ background: g.background_color }} aria-hidden="true" />
                  {dash(g.background_color)}
                </dd>
                <dt>Footer text color</dt>
                <dd>
                  <span className="brand-swatch" style={{ background: g.footer_text_color }} aria-hidden="true" />
                  {g.footer_text_color || 'White (default)'}
                </dd>
                <dt>News</dt>
                <dd>{dash(g.news.split('\n').map((t) => t.trim()).filter((t) => t !== '').join(' • '))}</dd>
                {sectionsOf(templates.data, g.template) > 1 && (
                  <>
                    <dt>Grid sections</dt>
                    <dd>{[g.split_left, g.split_right, g.split_third].slice(0, sectionsOf(templates.data, g.template)).map((id) => sectionName(id)).join(', ')}</dd>
                  </>
                )}
              </dl>
            </Card>
            <Card title="Layout and timing" subtitle="Screens that use group settings show these.">
              <dl className="detail-grid">
                <dt>Template</dt>
                <dd>{templateName(g.template)}</dd>
                <dt>Seconds per slide</dt>
                <dd>{g.slide_seconds} seconds</dd>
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
              subtitle="Every screen in this group can show these slides. Sections group them, for example Product promo or Membership invitation."
              action={
                <div className="promo-actions">
                  <button type="button" className="btn-outline" onClick={() => open('new-section')}>
                    <Plus size={16} aria-hidden="true" /> New section
                  </button>
                  <button type="button" className="btn-primary" onClick={() => open('new-content')}>
                    <Plus size={16} aria-hidden="true" /> New promo slide
                  </button>
                </div>
              }
            >
              {contents.error && <LoadMessage state={contents} failText="Could not load the promo slides." />}
              {contents.data?.length === 0 && (
                <p className="alert alert-warning">No promo slides yet. Until you add one, screens in this group show “No promos right now.” Add one with New promo slide.</p>
              )}
              {sections.error && <LoadMessage state={sections} failText="Could not load the sections." />}
              {sectionList.map((sec) => (
                <div className="section-block" key={sec.id}>
                  <div className="section-head">
                    <h3>{sec.name}</h3>
                    <span className="muted small">{count(inSection(sec.id).length, 'promo slide', 'promo slides')}</span>
                    <div className="section-actions">
                      <button type="button" className="btn-outline" onClick={() => open('rename-section', sec.id)}>Rename</button>
                      <button type="button" className="btn-outline" onClick={() => open('delete-section', sec.id)}>Delete</button>
                    </div>
                  </div>
                  <PagedTable
                    rows={inSection(sec.id)}
                    columns={contentColumns}
                    onRowClick={(c) => open('edit-content', c.id)}
                    loading={contents.loading && contents.data === undefined}
                    empty={contents.error ? null : 'No promo slides in this section yet.'}
                  />
                </div>
              ))}
              <div className="section-block">
                {sectionList.length > 0 && (
                  <div className="section-head">
                    <h3>No section</h3>
                    <span className="muted small">{count(withoutSection.length, 'promo slide', 'promo slides')}</span>
                  </div>
                )}
                <PagedTable
                  rows={withoutSection}
                  columns={contentColumns}
                  onRowClick={(c) => open('edit-content', c.id)}
                  loading={contents.loading && contents.data === undefined}
                  empty={contents.error ? null : emptyNoSection}
                />
              </div>
            </Card>
            <Card
              title="Screens in this group"
              span="full"
              action={
                <button type="button" className="btn-primary" onClick={() => open('new-station')}>
                  <Plus size={16} aria-hidden="true" /> New screen
                </button>
              }
            >
              {stations.error && <LoadMessage state={stations} failText="Could not load the screens." />}
              <PagedTable
                rows={groupStations}
                columns={stationColumns}
                onRowClick={(s) => navigate(`/stations/${s.id}`)}
                loading={stations.loading && stations.data === undefined}
                empty={stations.error ? null : 'No screens in this group yet. Add one with New screen.'}
              />
            </Card>
          </div>
          {hasScreens && (
            <p className="muted">
              This group has {count(groupStations.length, 'screen', 'screens')}. Move or delete them before you delete the group.
            </p>
          )}
          <div className="promo-danger">
            <button type="button" className="btn-danger" disabled={hasScreens} onClick={() => open('delete-group')}>
              Delete
            </button>
          </div>
        </>
      )}

      {dialog === 'edit-group' && g && (
        <GroupDialog
          group={g}
          onSaved={() => {
            close()
            group.reload()
          }}
          onClose={close}
        />
      )}
      {dialog === 'new-station' && (
        <StationDialog
          groupId={Number(id)}
          onSaved={() => {
            close()
            stations.reload()
          }}
          onClose={close}
        />
      )}
      {g && (dialog === 'new-content' || editingContent) && (
        <ContentDialog
          groupId={Number(id)}
          sections={sectionList}
          content={editingContent}
          onSaved={() => {
            close()
            contents.reload()
          }}
          onDelete={editingContent ? () => open('delete-content', editingContent.id) : undefined}
          onClose={close}
        />
      )}

      {(dialog === 'new-section' || renamingSection) && (
        <SectionDialog
          groupId={Number(id)}
          section={renamingSection}
          onSaved={() => {
            close()
            sections.reload()
          }}
          onClose={close}
        />
      )}
      <ConfirmDialog
        open={!!deletingSection}
        title={`Delete section "${deletingSection?.name ?? ''}"?`}
        message="Its promo slides stay in this group with no section. Screens that showed only this section show every section again."
        confirmLabel="Delete"
        danger
        busy={sectionDeleteBusy}
        error={sectionDeleteError}
        onConfirm={() => removeSection(deletingSection)}
        onCancel={() => {
          close()
          setSectionDeleteError(undefined)
        }}
      />
      <ConfirmDialog
        open={!!deletingContent}
        title={`Delete promo slide "${deletingContent?.name ?? ''}"?`}
        message="The slide and its picture are removed from every screen in this group. This cannot be undone."
        confirmLabel="Delete"
        danger
        busy={contentDeleteBusy}
        error={contentDeleteError}
        onConfirm={() => removeContent(deletingContent)}
        onCancel={() => {
          close()
          setContentDeleteError(undefined)
        }}
      />
      <ConfirmDialog
        open={dialog === 'delete-group'}
        title="Delete this station group?"
        message="The group, its promo slides and their pictures are removed. This cannot be undone."
        confirmLabel="Delete"
        danger
        busy={deleteBusy}
        error={deleteError}
        onConfirm={remove}
        onCancel={() => {
          close()
          setDeleteError(undefined)
        }}
      />
    </>
  )
}
