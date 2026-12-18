import { useState } from 'react'
import { Clock, Layers, LayoutTemplate, Monitor, Pencil, RefreshCw, Ruler, Trash2 } from 'lucide-react'
import { Link, useNavigate, useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import { LoadMessage } from '../components/AsyncCard'
import Select from '../components/Select'
import { Card, Field } from '../components/ui'
import { api, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { sectionsOf } from '../data/sections'
import { dash } from '../format'
import type { Section, Station, Template } from '../types'
import StationDialog from './StationDialog'
import '../styles/grp-detail.css'
import '../styles/station-detail.css'

// One screen: its link for the TV, the sections it shows, its settings, its group's promo slides, and delete.
// Each dialog has its own address: ?dialog=edit-station, new-key or delete-station (see data/dialogUrl.ts).
export default function StationDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { dialog, open, close } = useDialogUrl()
  const station = useLoad<Station>(`/admin/stations/${id}`)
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

  const s = station.data
  const sections = useLoad<Section[]>(s ? `/admin/groups/${s.group_id}/sections` : null)
  const templateName = s ? dash(templates.data?.find((t) => t.id === s.template)?.name ?? s.template) : '—'
  const screenUrl = s ? `${window.location.origin}${s.screen_path}` : ''

  // 0 means every section of the group; any other value is one section of it
  async function pickSection(value: string) {
    setShownError(undefined)
    setSavedFor(undefined)
    try {
      await api('PUT', `/admin/stations/${id}/shown-section`, { section_id: Number(value) })
      setSavedFor(id)
      station.reload()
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
      await api('POST', `/admin/stations/${id}/new-key`)
      close()
      setCopied(false)
      setCopyFailed(false)
      station.reload()
    } catch (err) {
      setKeyError(errorText(err))
    } finally {
      setKeyBusy(false)
    }
  }

  async function removeStation() {
    setDeleteBusy(true)
    setDeleteError(undefined)
    try {
      await api('DELETE', `/admin/stations/${id}`)
      navigate('/stations', { replace: true })
    } catch (err) {
      setDeleteError(errorText(err))
      setDeleteBusy(false)
    }
  }

  return (
    <div className="grp-page">
      <Breadcrumbs items={[{ label: 'Screens', to: '/stations' }, { label: s?.name ?? 'Screen' }]} />
      <header className="grp-hero">
        <div className="grp-hero-main">
          <span className="grp-hero-icon" aria-hidden="true">
            <Monitor size={24} />
          </span>
          <div className="grp-hero-text">
            <p className="grp-eyebrow">Screen</p>
            <h1>{s?.name ?? 'Screen'}</h1>
            {s && (
              <ul className="grp-chips" aria-label="About this screen">
                <li>
                  <Layers size={14} aria-hidden="true" /> Group: <Link to={`/groups/${s.group_id}`}>{dash(s.group_name)}</Link>
                </li>
                <li>
                  <Ruler size={14} aria-hidden="true" /> {s.width} × {s.height}
                </li>
                <li>
                  <LayoutTemplate size={14} aria-hidden="true" /> {templateName}
                </li>
                <li>{s.use_group_settings ? 'Uses group settings' : 'Uses its own settings'}</li>
              </ul>
            )}
          </div>
        </div>
        {s && (
          <div className="head-actions">
            <button type="button" className="btn-primary" onClick={() => open('edit-station')}>
              <Pencil size={16} aria-hidden="true" /> Edit screen
            </button>
          </div>
        )}
      </header>
      {!s && <LoadMessage state={station} failText="Could not load this screen." />}
      {s && (
        <>
          <div className="grp-summary">
            <Card title="Screen link" subtitle="No app to install. Open this link in the TV’s web browser.">
              {copyFailed && <p className="alert alert-warning" role="alert">Copy did not work. Select the link below and copy it by hand.</p>}
              <div className="st-link">
                <span className="st-link-url">{screenUrl}</span>
              </div>
              <div className="st-link-actions">
                <button type="button" className="btn-outline" onClick={copyLink}>{copied ? 'Copied' : 'Copy link'}</button>
                <a className="btn-outline" href={s.screen_path} target="_blank" rel="noopener noreferrer">Preview here</a>
                <button type="button" className="btn-outline" onClick={() => open('new-key')}>New key</button>
              </div>
              <p className="muted small">
                On the TV, open this link in Chrome, Edge or Safari, then press F11 for full screen. Preview here opens the screen on this computer only. New key makes the old link stop working, so give the TV the new link.
              </p>
              <dl className="grp-rows st-key">
                <div>
                  <dt>Screen key</dt>
                  <dd>{dash(s.station_key)}</dd>
                </div>
              </dl>
            </Card>
            <Card title="Show on this screen" subtitle="A screen shows every section of its group, or just one of them.">
              {sections.error && <LoadMessage state={sections} failText="Could not load the sections." />}
              <Field
                label="Show on this screen"
                hint={
                  sectionsOf(templates.data, s.template) > 1
                    ? 'This look shows the sections the group picks, so this choice has no effect.'
                    : sections.data?.length === 0
                      ? 'This group has no sections yet. Add sections on the group page.'
                      : 'The screen changes at its next refresh.'
                }
              >
                <Select
                  options={[{ value: '0', label: 'All sections' }, ...(sections.data ?? []).map((sec) => ({ value: String(sec.id), label: sec.name }))]}
                  value={String(s.shown_section_id)}
                  onChange={pickSection}
                  searchable={false}
                  ariaLabel="Show on this screen"
                />
              </Field>
              {shownError && <p className="error" role="alert">{shownError}</p>}
              {savedFor === id && sectionsOf(templates.data, s.template) === 1 && <p className="saved-note" role="status">Saved. The screen changes at its next refresh.</p>}
            </Card>
          </div>

          <Card
            className="grp-block"
            title="Settings"
            subtitle={
              s.use_group_settings
                ? `These come from the group “${dash(s.group_name)}”. Logo, colours and news always come from the group.`
                : 'These are this screen’s own settings. Logo, colours and news always come from the group.'
            }
          >
            <dl className="grp-stats">
              <div>
                <dt>Template</dt>
                <dd>{templateName}</dd>
              </div>
              <div>
                <dt>Screen size</dt>
                <dd>
                  {s.width} × {s.height}
                </dd>
              </div>
              <div>
                <dt>
                  <Clock size={14} aria-hidden="true" /> Each slide shows for
                </dt>
                <dd>{s.slide_seconds} seconds</dd>
              </div>
              <div>
                <dt>
                  <RefreshCw size={14} aria-hidden="true" /> Screen checks for changes every
                </dt>
                <dd>{s.refresh_seconds} seconds</dd>
              </div>
              {s.template === 'grid' && (
                <div>
                  <dt>Slides on each page</dt>
                  <dd>{s.items_per_page}</dd>
                </div>
              )}
            </dl>
          </Card>

          <Card
            className="grp-block"
            title="Promo slides"
            subtitle={`The group “${dash(s.group_name)}” has ${s.content_count === 1 ? '1 promo slide' : `${s.content_count} promo slides`}. Every screen of the group can show them.`}
            action={<Link className="btn-outline" to={`/groups/${s.group_id}`}>Open the group</Link>}
          >
            {s.content_count === 0 && (
              <p className="alert alert-warning">This group has no promo slides yet. This screen shows “No promos right now” until you add one on the group page.</p>
            )}
            <p className="muted small">Add, change and delete promo slides on the group page. The API works the same way. See <Link to="/api-access">API access</Link>.</p>
          </Card>

          <section className="grp-danger" aria-label="Delete this screen">
            <div>
              <h2>Delete this screen</h2>
              <p className="muted small">The screen and its screen link are removed. This cannot be undone.</p>
            </div>
            <button type="button" className="btn-danger" onClick={() => open('delete-station')}>
              <Trash2 size={16} aria-hidden="true" /> Delete screen
            </button>
          </section>
        </>
      )}

      {dialog === 'edit-station' && s && (
        <StationDialog
          station={s}
          onSaved={() => {
            close()
            station.reload()
          }}
          onClose={close}
        />
      )}

      <ConfirmDialog
        open={dialog === 'new-key'}
        title="Make a new screen key?"
        message="The old screen link stops working straight away. Open the new screen link on the screen to show slides again."
        confirmLabel="New key"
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
        open={dialog === 'delete-station'}
        title="Delete this screen?"
        message="The screen and its screen link are removed. This cannot be undone."
        confirmLabel="Delete"
        danger
        busy={deleteBusy}
        error={deleteError}
        onConfirm={removeStation}
        onCancel={() => {
          close()
          setDeleteError(undefined)
        }}
      />
    </div>
  )
}
