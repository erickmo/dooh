import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { dash } from '../format'
import type { Station, Template } from '../types'
import StationDialog from './StationDialog'

export default function StationDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const station = useLoad<Station>(`/admin/stations/${id}`)
  const templates = useLoad<Template[]>('/admin/templates')
  const [copied, setCopied] = useState(false)
  const [keyOpen, setKeyOpen] = useState(false)
  const [keyBusy, setKeyBusy] = useState(false)
  const [keyError, setKeyError] = useState<string>()
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [editing, setEditing] = useState(false)
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState<string>()

  const s = station.data
  const templateName = s ? dash(templates.data?.find((t) => t.id === s.template)?.name ?? s.template) : '—'
  const screenUrl = s ? `${window.location.origin}${s.screen_path}` : ''

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(screenUrl)
      setCopied(true)
    } catch {
      setCopied(false) // clipboard blocked: the link is still shown on the page
    }
  }

  async function makeNewKey() {
    setKeyBusy(true)
    setKeyError(undefined)
    try {
      await api('POST', `/admin/stations/${id}/new-key`)
      setKeyOpen(false)
      setCopied(false)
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
    <>
      <Breadcrumbs items={[{ label: 'Stations', to: '/stations' }, { label: s?.name ?? 'Screen' }]} />
      <PageHeader
        title={s?.name ?? 'Screen'}
        subtitle={s && `Screens · ${dash(s.group_name)}`}
        actions={
          s && (
            <button type="button" className="btn-primary" onClick={() => setEditing(true)}>
              Edit
            </button>
          )
        }
      />
      {!s && <LoadMessage state={station} failText="Could not load this screen." />}
      {s && (
        <>
          <div className="detail-cards">
            <Card title="Screen">
              <dl className="detail-grid">
                <dt>Name</dt>
                <dd>{s.name}</dd>
                <dt>Group</dt>
                <dd>{dash(s.group_name)}</dd>
                <dt>Settings</dt>
                <dd>{s.use_group_settings ? `From the group “${s.group_name}”` : 'This screen’s own'}</dd>
                <dt>Template</dt>
                <dd>{templateName}</dd>
                <dt>Screen size</dt>
                <dd>{s.width} × {s.height}</dd>
                <dt>Seconds per slide</dt>
                <dd>{s.slide_seconds}</dd>
                <dt>Refresh every</dt>
                <dd>{s.refresh_seconds} seconds</dd>
                {s.template === 'grid' && (
                  <>
                    <dt>Items per page</dt>
                    <dd>{s.items_per_page}</dd>
                  </>
                )}
              </dl>
            </Card>
            <Card
              title="Screen link"
              footer={
                <div className="promo-actions">
                  <button type="button" className="btn-outline" onClick={copyLink}>{copied ? 'Copied' : 'Copy'}</button>
                  <a className="btn-outline" href={s.screen_path} target="_blank" rel="noopener noreferrer">Open screen</a>
                  <button type="button" className="btn-outline" onClick={() => setKeyOpen(true)}>New key</button>
                </div>
              }
            >
              <p className="muted small">
                No app to install. Open this address in any web browser on the screen (Chrome, Edge or Safari). Press F11 to show it full screen.
              </p>
              <dl className="detail-grid">
                <dt>Screen key</dt>
                <dd>{dash(s.station_key)}</dd>
                <dt>Screen link</dt>
                <dd>{screenUrl}</dd>
              </dl>
            </Card>
            <Card
              title="Promo slides"
              span="full"
              subtitle={`The promo slides belong to the group “${dash(s.group_name)}” and show on every screen in it.`}
              action={<Link className="btn-outline" to={`/groups/${s.group_id}`}>Open the group</Link>}
            >
              <p className="muted small">Add, change and delete promo slides on the group page. The API works the same way. See <Link to="/api-access">API access</Link>.</p>
            </Card>
          </div>
          <div className="promo-danger">
            <button type="button" className="btn-danger" onClick={() => setDeleteOpen(true)}>Delete</button>
          </div>
        </>
      )}

      {editing && s && (
        <StationDialog
          station={s}
          onSaved={() => {
            setEditing(false)
            station.reload()
          }}
          onClose={() => setEditing(false)}
        />
      )}

      <ConfirmDialog
        open={keyOpen}
        title="Make a new screen key?"
        message="The old screen link stops working straight away. Open the new screen link on the screen to show slides again."
        confirmLabel="New key"
        danger
        busy={keyBusy}
        error={keyError}
        onConfirm={makeNewKey}
        onCancel={() => {
          setKeyOpen(false)
          setKeyError(undefined)
        }}
      />
      <ConfirmDialog
        open={deleteOpen}
        title="Delete this screen?"
        message="The screen and its screen link are removed. This cannot be undone."
        confirmLabel="Delete"
        danger
        busy={deleteBusy}
        error={deleteError}
        onConfirm={removeStation}
        onCancel={() => {
          setDeleteOpen(false)
          setDeleteError(undefined)
        }}
      />
    </>
  )
}
