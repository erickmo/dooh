import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import DataTable, { type Column } from '../components/DataTable'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { dash, money } from '../format'
import type { Content, Station, Template } from '../types'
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

export default function StationDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const station = useLoad<Station>(`/admin/stations/${id}`)
  const templates = useLoad<Template[]>('/admin/templates')
  const contents = useLoad<Content[]>(`/admin/stations/${id}/contents`)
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
              title="Contents"
              span="full"
              subtitle={<>Contents are added through the API. See <Link to="/api-access">API access</Link>.</>}
            >
              {contents.error && <LoadMessage state={contents} failText="Could not load the contents." />}
              <DataTable
                rows={contents.data ?? []}
                columns={contentColumns}
                loading={contents.loading && contents.data === undefined}
                empty={contents.error ? null : 'No contents yet.'}
              />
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
