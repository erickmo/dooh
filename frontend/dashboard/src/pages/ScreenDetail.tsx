import { useState } from 'react'
import { Clock, Layers, LayoutTemplate, Pencil, RefreshCw, Ruler, Trash2 } from 'lucide-react'
import { Link, useNavigate, useParams } from 'react-router'
import ConfirmDialog from '../components/ConfirmDialog'
import { LoadMessage } from '../components/LoadMessage'
import { Panel } from '../components/Panel'
import Pick from '../components/Pick'
import ConnectionBadge from '../components/ConnectionBadge'
import TvCode from '../components/TvCode'
import { Button, ButtonLink, Card } from '../kit'
import { api, errorText } from '../api'
import { getRole } from '../auth'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { sectionsOf } from '../data/sections'
import { dash, dateTime } from '../format'
import type { Section, Screen, Template } from '../types'
import ScreenDialog from './ScreenDialog'
import '../styles/screen-detail.css'
import { t } from '../i18n'

// One screen: its link for the TV, the sections it shows, its settings, its group's promo slides, and delete.
// Each dialog has its own address: ?dialog=edit-screen, new-key or delete-screen (see data/dialogUrl.ts).
export default function ScreenDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { dialog, open, close } = useDialogUrl()
  const screen = useLoad<Screen>(`/admin/screens/${id}`)
  const templates = useLoad<Template[]>('/admin/templates')
  const [copied, setCopied] = useState(false)
  const [copyFailed, setCopyFailed] = useState(false)
  const [keyBusy, setKeyBusy] = useState(false)
  const [keyError, setKeyError] = useState<string>()
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState<string>()
  const [shownError, setShownError] = useState<string>()
  // The "Saved" note names the screen it was shown for, so it never shows on another screen.
  const [savedFor, setSavedFor] = useState<string>()

  const s = screen.data
  const sections = useLoad<Section[]>(s ? `/admin/groups/${s.group_id}/sections` : null)
  const templateName = s ? dash(templates.data?.find((t) => t.id === s.template)?.name ?? s.template) : '—'
  const screenUrl = s ? `${window.location.origin}${s.screen_path}` : ''

  // 0 means every section of the group; any other value is one section of it
  async function pickSection(value: string) {
    setShownError(undefined)
    setSavedFor(undefined)
    try {
      await api('PUT', `/admin/screens/${id}/shown-section`, { section_id: Number(value) })
      setSavedFor(id)
      screen.reload()
    } catch (err) {
      setShownError(errorText(err))
    }
  }

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(screenUrl)
      setCopied(true)
      setCopyFailed(false)
    } catch {
      setCopied(false)
      setCopyFailed(true) // clipboard blocked: say so, and the link is still shown on the page
    }
  }

  async function makeNewKey() {
    setKeyBusy(true)
    setKeyError(undefined)
    try {
      await api('POST', `/admin/screens/${id}/new-key`)
      close()
      setCopied(false)
      setCopyFailed(false)
      screen.reload()
    } catch (err) {
      setKeyError(errorText(err))
    } finally {
      setKeyBusy(false)
    }
  }

  async function removeScreen() {
    setDeleteBusy(true)
    setDeleteError(undefined)
    try {
      await api('DELETE', `/admin/screens/${id}`)
      navigate('/screens', { replace: true })
    } catch (err) {
      setDeleteError(errorText(err))
      setDeleteBusy(false)
    }
  }

  return (
    <div className="ui3-page">
      <div className="ui3-page-head">
        <div>
          <p className="ui3-muted text-xs">{t('Screen')}</p>
          <h1>{s?.name ?? t('Screen')}</h1>
          {s && (
            <ul className="mt-2 flex flex-wrap gap-2" aria-label={t('About this screen')}>
              <li className="ui3-chip">
                <Layers size={14} aria-hidden="true" /> {t('Group:')} <Link to={`/groups/${s.group_id}`} className="ui3-link">{dash(s.group_name)}</Link>
              </li>
              <li className="ui3-chip">
                <Ruler size={14} aria-hidden="true" /> {s.width} × {s.height}
              </li>
              <li className="ui3-chip">
                <LayoutTemplate size={14} aria-hidden="true" /> {templateName}
              </li>
              <li className="ui3-chip">{s.use_group_settings ? t('Uses group settings') : t('Uses its own settings')}</li>
            </ul>
          )}
        </div>
        {s && (
          <div className="ui3-page-head__actions">
            <Button onClick={() => open('edit-screen')}>
              <Pencil size={14} aria-hidden="true" /> {t('Edit screen')}
            </Button>
          </div>
        )}
      </div>
      {!s && (
        <Card>
          <LoadMessage state={screen} failText={t('Could not load this screen.')} />
        </Card>
      )}
      {s && (
        <>
          <div className="grid items-start gap-5 xl:grid-cols-2">
            <Panel title={t('Screen link')} subtitle={t('No app to install. Open this link in the TV’s web browser.')}>
              {copyFailed && (
                <p className="mb-3 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900" role="alert">
                  {t('Copy did not work. Select the link below and copy it by hand.')}
                </p>
              )}
              <div className="st-link">
                <span className="st-link-url">{screenUrl}</span>
              </div>
              <div className="st-link-actions">
                <Button variant="secondary" onClick={copyLink}>
                  {copied ? t('Copied') : t('Copy link')}
                </Button>
                <ButtonLink variant="secondary" href={`${s.screen_path}?preview=1`} target="_blank" rel="noopener noreferrer">
                  {t('Preview here')}
                </ButtonLink>
                <Button variant="secondary" onClick={() => open('new-key')}>
                  {t('New key')}
                </Button>
              </div>
              <p className="ui3-muted text-xs">
                {t('On the TV, open this link in Chrome, Edge or Safari, then press F11 for full screen. Preview here opens the screen on this computer only. New key makes the old link stop working, so give the TV the new link.')}
              </p>
              {/* a viewer cannot make a code (the server refuses), so the block is not shown to one */}
              {getRole() !== 'viewer' && <TvCode key={s.id} screenId={s.id} />}
              <dl className="ui3-dl mt-4">
                <div>
                  <dt>{t('Screen key')}</dt>
                  <dd>{dash(s.screen_key)}</dd>
                </div>
                <div>
                  <dt>{t('Connection')}</dt>
                  <dd>
                    <ConnectionBadge connection={s.connection} />
                  </dd>
                </div>
                <div>
                  <dt>{t('Last seen')}</dt>
                  <dd>{dateTime(s.last_seen_at)}</dd>
                </div>
              </dl>
            </Panel>
            <Panel title={t('Show on this screen')} subtitle={t('A screen shows every section of its group, or just one of them.')}>
              {sections.error && <LoadMessage state={sections} failText={t('Could not load the sections.')} />}
              <div className="grid gap-1.5">
                <span className="text-xs font-medium text-body">{t('Show on this screen')}</span>
                <Pick
                  id="sd-shown"
                  label={t('Show on this screen')}
                  options={[{ value: '0', label: t('All sections') }, ...(sections.data ?? []).map((sec) => ({ value: String(sec.id), label: sec.name }))]}
                  value={String(s.shown_section_id)}
                  onChange={pickSection}
                />
                <span className="ui3-muted text-xs">
                  {sectionsOf(templates.data, s.template) > 1
                    ? t('This look shows the sections the group picks, so this choice has no effect.')
                    : sections.data?.length === 0
                      ? t('This group has no sections yet. Add sections on the group page.')
                      : t('The screen changes at its next refresh.')}
                </span>
              </div>
              {shownError && (
                <p className="ui3-error-box mt-3" role="alert">
                  {shownError}
                </p>
              )}
              {savedFor === id && sectionsOf(templates.data, s.template) === 1 && (
                <p className="mt-3 text-sm text-emerald-700" role="status">
                  {t('Saved. The screen changes at its next refresh.')}
                </p>
              )}
            </Panel>
          </div>

          <Panel
            title={t('Settings')}
            subtitle={
              s.use_group_settings
                ? t('These come from the group “{group}”. Logo, colours and news always come from the group.', { group: dash(s.group_name) })
                : t('These are this screen’s own settings. Logo, colours and news always come from the group.')
            }
          >
            <dl className="ui3-dl">
              <div>
                <dt>{t('Template')}</dt>
                <dd>{templateName}</dd>
              </div>
              <div>
                <dt>{t('Screen size')}</dt>
                <dd>
                  {s.width} × {s.height}
                </dd>
              </div>
              <div>
                <dt>
                  <Clock size={14} aria-hidden="true" /> {t('Each slide shows for')}
                </dt>
                <dd>{t('{n} seconds', { n: s.slide_seconds })}</dd>
              </div>
              <div>
                <dt>
                  <RefreshCw size={14} aria-hidden="true" /> {t('Screen checks for changes every')}
                </dt>
                <dd>{t('{n} seconds', { n: s.refresh_seconds })}</dd>
              </div>
              {s.template === 'grid' && (
                <div>
                  <dt>{t('Slides on each page')}</dt>
                  <dd>{s.items_per_page}</dd>
                </div>
              )}
            </dl>
          </Panel>

          <Panel
            title={t('Promo slides')}
            subtitle={t('The group “{group}” has {count}. Every screen of the group can show them.', { group: dash(s.group_name), count: s.content_count === 1 ? t('1 promo slide') : t('{n} promo slides', { n: s.content_count }) })}
            extra={
              <Link className="ui3-link" to={`/groups/${s.group_id}`}>
                {t('Open the group')}
              </Link>
            }
          >
            {s.content_count === 0 && (
              <p className="mb-3 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900">
                {t('This group has no promo slides yet. This screen shows “No promos right now” until you add one on the group page.')}
              </p>
            )}
            <p className="ui3-muted text-xs">
              {t('Add, change and delete promo slides on the group page. The API works the same way. See')} <Link to="/api-access" className="ui3-link">{t('API access')}</Link>.
            </p>
          </Panel>

          <section className="ui3-card flex flex-wrap items-center justify-between gap-4 p-5" aria-label={t('Delete this screen')}>
            <div className="grid gap-1">
              <h2 className="text-sm font-semibold text-ink">{t('Delete this screen')}</h2>
              <p className="ui3-muted text-xs">{t('The screen and its screen link are removed. This cannot be undone.')}</p>
            </div>
            <Button variant="danger" onClick={() => open('delete-screen')}>
              <Trash2 size={14} aria-hidden="true" /> {t('Delete screen')}
            </Button>
          </section>
        </>
      )}

      {dialog === 'edit-screen' && s && (
        <ScreenDialog
          screen={s}
          onSaved={() => {
            close()
            screen.reload()
          }}
          onClose={close}
        />
      )}

      <ConfirmDialog
        open={dialog === 'new-key'}
        title={t('Make a new screen key?')}
        message={t('The old screen link stops working straight away. Open the new screen link on the screen to show slides again.')}
        confirmLabel={t('New key')}
        danger
        busy={keyBusy}
        error={keyError}
        onConfirm={makeNewKey}
        onCancel={() => {
          close()
          setKeyError(undefined)
        }}
      />
      <ConfirmDialog
        open={dialog === 'delete-screen'}
        title={t('Delete this screen?')}
        message={t('The screen and its screen link are removed. This cannot be undone.')}
        confirmLabel={t('Delete')}
        danger
        busy={deleteBusy}
        error={deleteError}
        onConfirm={removeScreen}
        onCancel={() => {
          close()
          setDeleteError(undefined)
        }}
      />
    </div>
  )
}
