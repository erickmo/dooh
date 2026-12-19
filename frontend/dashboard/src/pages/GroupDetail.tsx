import { useState, type DragEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { useGroupsContext } from '../data/groupsContext'
import { ChevronRight, Clock, Images, LayoutTemplate, Monitor, Pencil, Plus, RefreshCw, Trash2 } from 'lucide-react'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import GrpPaged from '../components/GrpPaged'
import GrpSlideCard from '../components/GrpSlideCard'
import ScreenGroupInfo from '../components/ScreenGroupInfo'
import { LoadMessage } from '../components/AsyncCard'
import { Card, EmptyState } from '../components/ui'
import { api, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { sectionsOf } from '../data/sections'
import { EVENTS } from '../data/events'
import { count, dash } from '../format'
import type { Content, Group, Section, Screen, Template } from '../types'
import ContentDialog from './ContentDialog'
import GroupDialog from './GroupDialog'
import SectionDialog from './SectionDialog'
import ScreenDialog from './ScreenDialog'
import '../styles/grp-detail.css'
import { t } from '../i18n'

// One screen group: its layout and timing, its sections and promo slides (add, edit, delete), its screens, and delete.
// Each dialog has its own address, for example ?dialog=edit-content&item=5 (see data/dialogUrl.ts).
export default function GroupDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const groupsList = useGroupsContext()
  const { dialog, item, open, close } = useDialogUrl()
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
  const [today] = useState(() => new Date().toLocaleDateString('en-CA')) // "YYYY-MM-DD" in local time, read once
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
              today={today}
              onOpen={() => open('edit-content', c.id)}
              dragging={dragId === c.id}
              {...dragSlide(c)}
            />
          ))}
        </div>
      )}
    </GrpPaged>
  )
  const colours = g
    ? [
        { label: t('Accent'), value: g.color, text: dash(g.color) },
        { label: t('Background'), value: g.background_color, text: dash(g.background_color) },
        { label: t('Footer text'), value: g.footer_text_color || '#ffffff', text: g.footer_text_color || t('White (default)') },
      ]
    : []

  return (
    <div className="grp-page">
      <Breadcrumbs items={[{ label: t('Screen groups'), to: '/groups' }, { label: g?.name ?? t('Screen group') }]} />
      <header className="grp-hero" style={g?.color ? { ['--grp-accent' as string]: g.color } : undefined}>
        <div className="grp-hero-main">
          <span className="grp-hero-icon" aria-hidden="true">
            <Monitor size={24} />
          </span>
          <div className="grp-hero-text">
            <p className="grp-eyebrow">{t('Screen group')}</p>
            <div className="sgi-title">
              <h1>{g?.name ?? t('Screen group')}</h1>
              <ScreenGroupInfo />
            </div>
            {g && (
              <ul className="grp-chips" aria-label={t('About this group')}>
                {screens.data && (
                  <li>
                    <Monitor size={14} aria-hidden="true" /> {count(groupScreens.length, 'screen', 'screens')}
                  </li>
                )}
                {contents.data && (
                  <li>
                    <Images size={14} aria-hidden="true" /> {count(allContents.length, 'promo slide', 'promo slides')}
                  </li>
                )}
                <li>
                  <LayoutTemplate size={14} aria-hidden="true" /> {templateName(g.template)}
                </li>
              </ul>
            )}
          </div>
        </div>
        {g && (
          <div className="head-actions">
            <button type="button" className="btn-primary" onClick={() => open('edit-group')}>
              <Pencil size={16} aria-hidden="true" /> {t('Edit group')}
            </button>
          </div>
        )}
      </header>
      {!g && <LoadMessage state={group} failText={t('Could not load this screen group.')} />}
      {g && (
        <>
          <div className="grp-summary">
            <Card title={t('Layout and timing')} subtitle={t('Screens that use group settings show these.')}>
              <dl className="grp-stats">
                <div>
                  <dt>{t('Template')}</dt>
                  <dd>{templateName(g.template)}</dd>
                </div>
                <div>
                  <dt>
                    <Clock size={14} aria-hidden="true" /> {t('Each slide shows for')}
                  </dt>
                  <dd>{t('{n} seconds', { n: g.slide_seconds })}</dd>
                </div>
                <div>
                  <dt>
                    <RefreshCw size={14} aria-hidden="true" /> {t('Screens check for changes every')}
                  </dt>
                  <dd>{t('{n} seconds', { n: g.refresh_seconds })}</dd>
                </div>
                {g.template === 'grid' && (
                  <div>
                    <dt>{t('Slides on each page')}</dt>
                    <dd>{g.items_per_page}</dd>
                  </div>
                )}
              </dl>
            </Card>
            <Card title={t('Branding')} subtitle={t('The logo and news show on every screen in this group, whatever the screen’s settings. The background colour shows on Classic, Grid and Two grids only.')}>
              <div className="grp-swatches">
                {colours.map((c) => (
                  <div className="grp-swatch" key={c.label}>
                    <span className="grp-swatch-chip" style={{ background: c.value }} aria-hidden="true" />
                    <span className="grp-swatch-text">
                      <span className="muted small">{c.label}</span>
                      <span className="grp-mono">{c.text}</span>
                    </span>
                  </div>
                ))}
              </div>
              <dl className="grp-rows">
                <div>
                  <dt>{t('Logo')}</dt>
                  <dd>{g.logo ? (g.logo_side === 'right' ? t('On, at the right of the footer') : t('On, at the left of the footer')) : t('Off')}</dd>
                </div>
                <div>
                  <dt>{t('QR code')}</dt>
                  <dd>{g.qr_enabled ? t('On. It opens {url}', { url: g.qr_url }) : t('Off')}</dd>
                </div>
                <div>
                  <dt>{t('Special event')}</dt>
                  <dd>{EVENTS.find((e) => e.value === g.event)?.label ?? t('None')}</dd>
                </div>
                <div>
                  <dt>{t('News')}</dt>
                  <dd>
                    {news.length === 0 ? (
                      '—'
                    ) : (
                      <ul className="grp-news">
                        {news.map((t, i) => (
                          <li key={i}>{t}</li>
                        ))}
                      </ul>
                    )}
                  </dd>
                </div>
                {gridSections > 1 && (
                  <div>
                    <dt>{t('Grid sections')}</dt>
                    <dd>{[g.split_left, g.split_right, g.split_third].slice(0, gridSections).map((id) => sectionName(id)).join(', ')}</dd>
                  </div>
                )}
              </dl>
            </Card>
          </div>

          <Card
            className="grp-block"
            title={t('Promo slides')}
            subtitle={t('Every screen in this group can show these slides. Sections group them, for example Product promo or Membership invitation. Drag a slide onto a section to move it there.')}
            action={
              <div className="grp-actions">
                <button type="button" className="btn-outline" onClick={() => open('new-section')}>
                  <Plus size={16} aria-hidden="true" /> {t('New section')}
                </button>
                <button type="button" className="btn-primary" onClick={() => open('new-content')}>
                  <Plus size={16} aria-hidden="true" /> {t('New slide')}
                </button>
              </div>
            }
          >
            {contents.data === undefined && <LoadMessage state={contents} failText={t('Could not load the promo slides.')} />}
            {sections.error && <LoadMessage state={sections} failText={t('Could not load the sections.')} />}
            {moveError && <p className="error" role="alert">{moveError}</p>}
            {contents.data?.length === 0 && (
              <EmptyState
                size="sm"
                icon={<Images size={28} />}
                title={t('No promo slides yet')}
                description={<p className="muted">{t('Until you add one, screens in this group show “No promos right now.”')}</p>}
                action={
                  <button type="button" className="btn-primary" onClick={() => open('new-content')}>
                    <Plus size={16} aria-hidden="true" /> {t('New slide')}
                  </button>
                }
              />
            )}
            {contents.data && (
              <>
                {sectionList.map((sec) => (
                  <section className={`grp-section${dropId === sec.id ? ' is-drop' : ''}`} key={sec.id} aria-label={sec.name} {...dropOn(sec.id)}>
                    <div className="grp-section-head">
                      <h3>{sec.name}</h3>
                      <span className="grp-count">{count(inSection(sec.id).length, 'slide', 'slides')}</span>
                      <div className="grp-section-actions">
                        <button type="button" className="btn-small" onClick={() => open('rename-section', sec.id)}>
                          <Pencil size={14} aria-hidden="true" /> {t('Rename')}
                        </button>
                        <button type="button" className="btn-small" onClick={() => open('delete-section', sec.id)}>
                          <Trash2 size={14} aria-hidden="true" /> {t('Delete')}
                        </button>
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
          </Card>

          <Card
            className="grp-block"
            title={t('Screens in this group')}
            action={
              <button type="button" className="btn-primary" onClick={() => open('new-screen')}>
                <Plus size={16} aria-hidden="true" /> {t('New screen')}
              </button>
            }
          >
            {screens.data === undefined && <LoadMessage state={screens} failText={t('Could not load the screens.')} />}
            {screens.data && !hasScreens && (
              <EmptyState
                size="sm"
                icon={<Monitor size={28} />}
                title={t('No screens yet')}
                description={<p className="muted">{t('Add one with New screen. It then shows this group’s promo slides.')}</p>}
              />
            )}
            {hasScreens && (
              <GrpPaged rows={groupScreens}>
                {(page) => (
                  <ul className="grp-screens">
                    {page.map((s) => (
                      <li key={s.id}>
                        <Link className="grp-screen" to={`/screens/${s.id}`}>
                          <span className="grp-screen-icon" aria-hidden="true">
                            <Monitor size={20} />
                          </span>
                          <span className="grp-screen-text">
                            <span className="grp-screen-name">{s.name}</span>
                            <span className="muted small">
                              {templateName(s.template)} · {s.width} × {s.height}
                            </span>
                            <span className={s.use_group_settings ? 'grp-tag grp-tag-on' : 'grp-tag'}>{s.use_group_settings ? t('Uses group settings') : t('Uses its own settings')}</span>
                          </span>
                          <ChevronRight size={18} className="grp-screen-go" aria-hidden="true" />
                        </Link>
                      </li>
                    ))}
                  </ul>
                )}
              </GrpPaged>
            )}
          </Card>

          <section className="grp-danger" aria-label={t('Delete this screen group')}>
            <div>
              <h2>{t('Delete this screen group')}</h2>
              <p className="muted small">
                {hasScreens
                  ? t('This group has {screens}. Move or delete them before you delete the group.', { screens: count(groupScreens.length, 'screen', 'screens') })
                  : t('The group, its promo slides and their pictures are removed. This cannot be undone.')}
              </p>
            </div>
            <button type="button" className="btn-danger" disabled={hasScreens} onClick={() => open('delete-group')}>
              <Trash2 size={16} aria-hidden="true" /> {t('Delete group')}
            </button>
          </section>
        </>
      )}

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
