import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { dash } from '../format'
import type { Design, Station } from '../types'

export default function StationDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const station = useLoad<Station>(`/admin/stations/${id}`)
  const designs = useLoad<Design[]>('/admin/designs')
  const [copied, setCopied] = useState(false)
  const [keyOpen, setKeyOpen] = useState(false)
  const [keyBusy, setKeyBusy] = useState(false)
  const [keyError, setKeyError] = useState<string>()
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState<string>()

  const s = station.data
  const designName = s ? dash(designs.data?.find((d) => d.id === s.design)?.name ?? s.design) : '—'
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
        subtitle={s && `Screens · ${designName}`}
        actions={
          s && (
            <Link to={`/stations/${s.id}/edit`} className="btn-primary">
              Edit
            </Link>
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
                <dt>Design</dt>
                <dd>{designName}</dd>
                <dt>Screen size</dt>
                <dd>{s.width} × {s.height}</dd>
                <dt>Data connection</dt>
                <dd>{dash(s.connection_name)}</dd>
                <dt>Seconds per slide</dt>
                <dd>{s.slide_seconds}</dd>
                <dt>Refresh every</dt>
                <dd>{s.refresh_seconds} seconds</dd>
                {s.design === 'grid' && (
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
              <dl className="detail-grid">
                <dt>Screen key</dt>
                <dd>{dash(s.station_key)}</dd>
                <dt>Screen link</dt>
                <dd>{screenUrl}</dd>
              </dl>
            </Card>
          </div>
          <div className="promo-danger">
            <button type="button" className="btn-danger" onClick={() => setDeleteOpen(true)}>Delete</button>
          </div>
        </>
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
