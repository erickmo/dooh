import { useState, type DragEvent } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router'
import { useGroupsContext } from '../data/groupsContext'
import { ChartColumn, Clock, Eye, Images, LayoutTemplate, Monitor, Pencil, Plus, RefreshCw, Trash2 } from 'lucide-react'
import ConfirmDialog from '../components/ConfirmDialog'
import GroupPreviewDialog from '../components/GroupPreviewDialog'
import GrpPaged from '../components/GrpPaged'
import GrpSlideCard from '../components/GrpSlideCard'
import GroupReport from '../components/GroupReport'
import QrScans from '../components/QrScans'
import ScheduleTimeline, { useZoneNow } from '../components/ScheduleTimeline'
import ScreenGroupInfo from '../components/ScreenGroupInfo'
import { LoadMessage } from '../components/LoadMessage'
import { Panel } from '../components/Panel'
import { ListCard, type ListPaging } from '../components/ListCard'
import { api, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { sectionsOf } from '../data/sections'
import { stateAt } from '../data/schedule'
import { EVENTS } from '../data/events'
import { count, dash } from '../format'
import type { Content, Group, Section, Screen, Template } from '../types'
import { Button, Card, type Column, DetailList } from '../kit'
import ContentDialog, { type BannerPlace } from './ContentDialog'
import GroupDialog from './GroupDialog'
import SectionDialog from './SectionDialog'
import ScreenDialog from './ScreenDialog'
import '../styles/grp-detail.css'
import { t } from '../i18n'

// Paging for one list card: the pager under the card, and the page the rows start on.
function pagingOf(total: number, start: number, pageLength: number, setStart: (n: number) => void, setPageLength: (n: number) => void): ListPaging {
  return {
    page: Math.floor(Math.min(start, Math.max(0, total - 1)) / pageLength) + 1,
    pages: Math.max(1, Math.ceil(total / pageLength)),
    total,
    pageSize: pageLength,
    onPage: (n) => setStart((n - 1) * pageLength),
    onPageSize: (n) => setPageLength(n),
  }
}

// One screen group: its layout and timing, its sections and promo slides (add, edit, delete), its screens, and delete.
// Each dialog has its own address, for example ?dialog=edit-content&item=5 (see data/dialogUrl.ts).
export default function GroupDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const groupsList = useGroupsContext()
  const { dialog, item, open, close } = useDialogUrl()
  const [search, setSearch] = useSearchParams()
  const report = search.get('tab') === 'report'
  const showTab = (tab: string) => setSearch(tab ? { tab } : {})
  const group = useLoad<Group>(`/admin/groups/${id}`)
  const screens = useLoad<Screen[]>('/admin/screens')
  const templates = useLoad<Template[]>('/admin/templates')
  const contents = useLoad<Content[]>(`/admin/groups/${id}/contents`)
  const sections = useLoad<Section[]>(`/admin/groups/${id}/sections`)
  const [sectionDeleteBusy, setSectionDeleteBusy] = useState(false)
  const [sectionDeleteError, setSectionDeleteError] = useState<string>()
  const [contentDeleteBusy, setContentDeleteBusy] = useState(false)
  const [contentDeleteError, setContentDeleteError] = useState<string>()
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState<string>()
  // Drag and drop: the slide being dragged, and the section it is over (0 means No section)
  const [dragId, setDragId] = useState<number>()
  const [dropId, setDropId] = useState<number>()
  const [moveError, setMoveError] = useState<string>()
  // "Save and fill the top half": the place the next new banner starts in. n makes each new form start fresh.
  const [nextPlace, setNextPlace] = useState<{ place: BannerPlace; n: number }>()
  const [screenStart, setScreenStart] = useState(0)
  const [screenPageLength, setScreenPageLength] = useState(10)

  const now = useZoneNow()

  const g = group.data
  const groupScreens = (screens.data ?? []).filter((s) => s.group_id === Number(id))
  const hasScreens = groupScreens.length > 0
  const templateName = (templateID: string) => dash(templates.data?.find((t) => t.id === templateID)?.name ?? templateID)

  async function remove() {
    setDeleteBusy(true)
    setDeleteError(undefined)
    try {
      await api('DELETE', `/admin/groups/${id}`)
      groupsList?.reloadGroups()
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

  // Moves one slide to a section (0 for No section). Only the section changes; the server keeps the rest.
  async function moveSlide(id: number, sectionID: number) {
    setMoveError(undefined)
    const form = new FormData()
    form.append('section_id', String(sectionID))
    try {
      await api('PUT', `/admin/contents/${id}`, form)
      contents.reload()
    } catch (err) {
      setMoveError(errorText(err))
    }
  }

  const allContents = contents.data ?? []
  const sectionList = sections.data ?? []
  const sectionName = (id: number) => dash(sectionList.find((sec) => sec.id === id)?.name)
  const inSection = (sectionID: number) => allContents.filter((c) => c.section_id === sectionID)
  const withoutSection = allContents.filter((c) => c.section_id === 0)
  // The slide or section named in the address. Undefined until the list has loaded, or when the address names none.
  const editingContent = dialog === 'edit-content' ? allContents.find((c) => c.id === item) : undefined
  const renamingSection = dialog === 'rename-section' ? sectionList.find((s) => s.id === item) : undefined
  // A delete confirm opens only for a row in this group's list, so a crafted address cannot name another row.
  const deletingContent = dialog === 'delete-content' ? allContents.find((c) => c.id === item) : undefined
  const deletingSection = dialog === 'delete-section' ? sectionList.find((s) => s.id === item) : undefined

  const news = g ? g.news.split('\n').map((t) => t.trim()).filter((t) => t !== '') : []
  const gridSections = g ? sectionsOf(templates.data, g.template) : 1
  // Pictures come through a screen of this group, so there is none to show until the group has a screen.
  const pictureKey = groupScreens[0]?.screen_key
  const pictureOf = (c: Content) => (pictureKey ? `/screen/${encodeURIComponent(pictureKey)}/picture/${c.id}` : '')
  // A section (or No section) accepts a dropped slide. It lights up while a slide is over it.
  const dropOn = (sectionID: number) => ({
    onDragOver: (e: DragEvent<HTMLElement>) => {
      if (dragId === undefined) return // not one of our slides (for example a file)
      e.preventDefault()
      setDropId(sectionID)
    },
    onDragLeave: (e: DragEvent<HTMLElement>) => {
      if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setDropId(undefined)
    },
    onDrop: (e: DragEvent<HTMLElement>) => {
      e.preventDefault()
      setDropId(undefined)
      const moving = allContents.find((c) => c.id === dragId)
      if (moving && moving.section_id !== sectionID) moveSlide(moving.id, sectionID)
    },
  })
  const dragSlide = (c: Content) => ({
    onDragStart: (e: DragEvent<HTMLButtonElement>) => {
      e.dataTransfer.setData('text/plain', String(c.id)) // Firefox does not start a drag without data
      e.dataTransfer.effectAllowed = 'move'
      setDragId(c.id)
    },
    onDragEnd: () => {
      setDragId(undefined)
      setDropId(undefined)
    },
  })
  const colours = g
    ? [
        { label: t('Accent'), value: g.color, text: dash(g.color) },
        { label: t('Background'), value: g.background_color, text: dash(g.background_color) },
        { label: t('Footer text'), value: g.footer_text_color || '#ffffff', text: g.footer_text_color || t('White (default)') },
      ]
    : []

  const slideGrid = (list: Content[]) => (
    <GrpPaged rows={list}>
      {(page) => (
        <div className="grp-slide-grid">
          {page.map((c) => (
            <GrpSlideCard
              key={c.id}
              content={c}
              picture={pictureOf(c)}
              seconds={g?.slide_seconds ?? 0}
              now={now}
              onOpen={() => open('edit-content', c.id)}
              dragging={dragId === c.id}
              {...dragSlide(c)}
            />
          ))}
        </div>
      )}
    </GrpPaged>
  )
  const screenFirst = Math.min(screenStart, Math.max(0, Math.floor((groupScreens.length - 1) / screenPageLength) * screenPageLength))
  const pagedScreens = groupScreens.slice(screenFirst, screenFirst + screenPageLength)
  const screenColumns: Column<Screen>[] = [
    { key: 'name', label: t('Name'), primary: true, render: (s) => s.name },
    { key: 'template', label: t('Template'), render: (s) => templateName(s.template) },
    { key: 'size', label: t('Screen size'), render: (s) => `${s.width} × ${s.height}` },
    { key: 'settings', label: t('Settings'), render: (s) => (s.use_group_settings ? t('Uses group settings') : t('Uses its own settings')) },
  ]

  return (
    <div className="ui3-page">
      <div className="ui3-page-head">
        <div>
          <p className="ui3-muted text-xs">{t('Screen group')}</p>
          <h1 className="flex items-center gap-2">
            {g?.name ?? t('Screen group')}
            <ScreenGroupInfo />
          </h1>
          {g && (
            <ul className="mt-2 flex flex-wrap gap-2" aria-label={t('About this group')}>
              {screens.data && (
                <li className="ui3-chip">
                  <Monitor size={14} aria-hidden="true" /> {count(groupScreens.length, 'screen', 'screens')}
                </li>
              )}
              {contents.data && (
                <li className="ui3-chip">
                  <Images size={14} aria-hidden="true" /> {count(allContents.length, 'promo slide', 'promo slides')}
                </li>
              )}
              <li className="ui3-chip">
                <LayoutTemplate size={14} aria-hidden="true" /> {templateName(g.template)}
              </li>
            </ul>
          )}
        </div>
        {g && (
          <div className="ui3-page-head__actions">
            <Button variant="secondary" onClick={() => open('preview')}>
              <Eye size={14} aria-hidden="true" /> {t('Preview')}
            </Button>
            <Button onClick={() => open('edit-group')}>
              <Pencil size={14} aria-hidden="true" /> {t('Edit group')}
            </Button>
          </div>
        )}
      </div>
      {!g && (
        <Card>
          <LoadMessage state={group} failText={t('Could not load this screen group.')} />
        </Card>
      )}
      {g && (
        <div className="grp-tabs" role="tablist" aria-label={t('Screen group')}>
          <button type="button" role="tab" id="grp-tab-group" aria-selected={!report} onClick={() => showTab('')}>
            <LayoutTemplate size={15} aria-hidden="true" /> {t('Slides and screens')}
          </button>
          <button type="button" role="tab" id="grp-tab-report" aria-selected={report} onClick={() => showTab('report')}>
            <ChartColumn size={15} aria-hidden="true" /> {t('Showing report')}
          </button>
        </div>
      )}
      {g && report && <GroupReport key={id} groupId={id ?? ''} />}
      {g && !report && (
        <>
          <div className="grid items-start gap-5 xl:grid-cols-2">
            <Panel title={t('Layout and timing')} subtitle={t('Screens that use group settings show these.')}>
              <DetailList
                items={[
                  { label: t('Template'), value: templateName(g.template) },
                  { label: <><Clock size={14} aria-hidden="true" /> {t('Each slide shows for')}</>, value: t('{n} seconds', { n: g.slide_seconds }) },
                  { label: <><RefreshCw size={14} aria-hidden="true" /> {t('Screens check for changes every')}</>, value: t('{n} seconds', { n: g.refresh_seconds }) },
                  g.template === 'grid' && { label: t('Slides on each page'), value: g.items_per_page },
                ]}
              />
            </Panel>
            <Panel title={t('Branding')} subtitle={t('The logo and news show on every screen in this group, whatever the screen’s settings. The background colour shows on Classic, Grid and Two grids only.')}>
              <div className="grp-swatches">
                {colours.map((c) => (
                  <div className="grp-swatch" key={c.label}>
                    <span className="grp-swatch-chip" style={{ background: c.value }} aria-hidden="true" />
                    <span className="grp-swatch-text">
                      <span className="ui3-muted text-xs">{c.label}</span>
                      <span className="grp-mono">{c.text}</span>
                    </span>
                  </div>
                ))}
              </div>
              <DetailList
                className="mt-4"
                items={[
                  { label: t('Logo'), value: g.logo ? (g.logo_side === 'right' ? t('On, at the right of the footer') : t('On, at the left of the footer')) : t('Off') },
                  { label: t('QR code'), value: g.qr_enabled ? t('On. It opens {url}', { url: g.qr_url }) : t('Off') },
                  { label: t('Special event'), value: EVENTS.find((e) => e.value === g.event)?.label ?? t('None') },
                  { label: t('News'), value: news.length === 0 ? '—' : <ul className="grid gap-1">{news.map((line, i) => <li key={i}>{line}</li>)}</ul> },
                  gridSections > 1 && { label: t('Grid sections'), value: [g.split_left, g.split_right, g.split_third].slice(0, gridSections).map((sid) => sectionName(sid)).join(', ') },
                ]}
              />
            </Panel>
          </div>

          <Panel
            title={t('Promo slides')}
            subtitle={t('Every screen in this group can show these slides. Sections group them, for example Product promo or Membership invitation. Drag a slide onto a section to move it there.')}
            extra={
              <div className="flex flex-wrap gap-2">
                <Button variant="secondary" size="small" onClick={() => open('new-section')}>
                  <Plus size={14} aria-hidden="true" /> {t('New section')}
                </Button>
                <Button size="small" onClick={() => open('new-content')}>
                  <Plus size={14} aria-hidden="true" /> {t('New slide')}
                </Button>
              </div>
            }
          >
            {contents.data === undefined && <LoadMessage state={contents} failText={t('Could not load the promo slides.')} />}
            {sections.error && <LoadMessage state={sections} failText={t('Could not load the sections.')} />}
            {moveError && (
              <p className="ui3-error-box mb-3" role="alert">
                {moveError}
              </p>
            )}
            {contents.data?.length === 0 && (
              <div className="ui3-empty">
                <span className="ui3-empty__icon">
                  <Images size={22} />
                </span>
                <strong>{t('No promo slides yet')}</strong>
                <span>{t('Until you add one, screens in this group show “No promos right now.”')}</span>
                <div>
                  <Button size="small" onClick={() => open('new-content')}>
                    <Plus size={14} aria-hidden="true" /> {t('New slide')}
                  </Button>
                </div>
              </div>
            )}
            {contents.data && (
              <>
                {sectionList.map((sec) => (
                  <section className={`grp-section${dropId === sec.id ? ' is-drop' : ''}`} key={sec.id} aria-label={sec.name} {...dropOn(sec.id)}>
                    <div className="grp-section-head">
                      <h3>{sec.name}</h3>
                      <span className="grp-count">{count(inSection(sec.id).length, 'slide', 'slides')}</span>
                      <div className="grp-section-actions">
                        <Button variant="secondary" size="small" onClick={() => open('rename-section', sec.id)}>
                          <Pencil size={14} aria-hidden="true" /> {t('Rename')}
                        </Button>
                        <Button variant="secondary" size="small" onClick={() => open('delete-section', sec.id)}>
                          <Trash2 size={14} aria-hidden="true" /> {t('Delete')}
                        </Button>
                      </div>
                    </div>
                    {inSection(sec.id).length > 0 ? slideGrid(inSection(sec.id)) : <p className="grp-section-empty">{t('No promo slides in this section yet.')}</p>}
                  </section>
                ))}
                {withoutSection.length > 0 && (
                  <section className={`grp-section${dropId === 0 ? ' is-drop' : ''}`} aria-label={t('No section')} {...dropOn(0)}>
                    {sectionList.length > 0 && (
                      <div className="grp-section-head">
                        <h3>{t('No section')}</h3>
                        <span className="grp-count">{count(withoutSection.length, 'slide', 'slides')}</span>
                      </div>
                    )}
                    {slideGrid(withoutSection)}
                  </section>
                )}
              </>
            )}
          </Panel>

          {allContents.length > 0 && (
            <Panel title={t('Schedule')} subtitle={t('When each slide and banner shows, to the minute. Click a row to change its times.')}>
              <GrpPaged rows={allContents}>
                {(page) => <ScheduleTimeline rows={page.map((c) => ({ ...c, name: c.name || t('Banner') }))} onOpen={(cid) => open('edit-content', cid)} />}
              </GrpPaged>
            </Panel>
          )}

          <QrScans groupId={id ?? ''} on={g.qr_enabled} />

          {screens.data === undefined ? (
            <Card>
              <LoadMessage state={screens} failText={t('Could not load the screens.')} />
            </Card>
          ) : (
            <ListCard
              title={t('Screens in this group')}
              extra={
                <Button size="small" onClick={() => open('new-screen')}>
                  <Plus size={14} aria-hidden="true" /> {t('New screen')}
                </Button>
              }
              columns={screenColumns}
              rows={pagedScreens}
              rowKey={(s) => String(s.id)}
              onRowClick={(s) => navigate(`/screens/${s.id}`)}
              emptyText={t('No screens yet')}
              emptyHint={t('Add one with New screen. It then shows this group’s promo slides.')}
              paging={pagingOf(groupScreens.length, screenStart, screenPageLength, setScreenStart, (n) => {
                setScreenPageLength(n)
                setScreenStart(0)
              })}
            />
          )}

          <section className="ui3-card flex flex-wrap items-center justify-between gap-4 p-5" aria-label={t('Delete this screen group')}>
            <div className="grid gap-1">
              <h2 className="text-sm font-semibold text-ink">{t('Delete this screen group')}</h2>
              <p className="ui3-muted text-xs">
                {hasScreens
                  ? t('This group has {screens}. Move or delete them before you delete the group.', { screens: count(groupScreens.length, 'screen', 'screens') })
                  : t('The group, its promo slides and their pictures are removed. This cannot be undone.')}
              </p>
            </div>
            <Button variant="danger" disabled={hasScreens} onClick={() => open('delete-group')}>
              <Trash2 size={14} aria-hidden="true" /> {t('Delete group')}
            </Button>
          </section>
        </>
      )}

      {dialog === 'preview' && g && screens.data && <GroupPreviewDialog name={g.name} screens={groupScreens} onAddScreen={() => open('new-screen')} onClose={close} />}
      {dialog === 'edit-group' && g && (
        <GroupDialog
          group={g}
          onSaved={() => {
            close()
            group.reload()
            groupsList?.reloadGroups()
          }}
          onClose={close}
        />
      )}
      {dialog === 'new-screen' && (
        <ScreenDialog
          groupId={Number(id)}
          onSaved={() => {
            close()
            screens.reload()
          }}
          onClose={close}
        />
      )}
      {g && (dialog === 'new-content' || editingContent) && (
        <ContentDialog
          key={editingContent?.id ?? `new-${nextPlace?.n ?? 0}`}
          groupId={Number(id)}
          sections={sectionList}
          content={editingContent}
          others={allContents.filter((c) => c.kind === 'banner' && c.id !== editingContent?.id && stateAt(c, now) !== 'ended')}
          place={nextPlace?.place}
          onSaved={(_, place) => {
            contents.reload()
            setNextPlace(place && { place, n: (nextPlace?.n ?? 0) + 1 })
            if (place) open('new-content')
            else close()
          }}
          onDelete={editingContent ? () => open('delete-content', editingContent.id) : undefined}
          onClose={() => {
            setNextPlace(undefined)
            close()
          }}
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
        title={t('Delete section "{name}"?', { name: deletingSection?.name ?? '' })}
        message={t('Its promo slides stay in this group with no section. Screens that showed only this section show every section again.')}
        confirmLabel={t('Delete')}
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
        title={deletingContent?.kind === 'banner' ? t('Delete banner "{name}"?', { name: deletingContent?.name ?? '' }) : t('Delete promo slide "{name}"?', { name: deletingContent?.name ?? '' })}
        message={
          deletingContent?.kind === 'banner'
            ? t('The banner is removed from every screen in this group. This cannot be undone.')
            : t('The slide and its picture are removed from every screen in this group. This cannot be undone.')
        }
        confirmLabel={t('Delete')}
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
        title={t('Delete this screen group?')}
        message={t('The group, its promo slides and their pictures are removed. This cannot be undone.')}
        confirmLabel={t('Delete')}
        danger
        busy={deleteBusy}
        error={deleteError}
        onConfirm={remove}
        onCancel={() => {
          close()
          setDeleteError(undefined)
        }}
      />
    </div>
  )
}
