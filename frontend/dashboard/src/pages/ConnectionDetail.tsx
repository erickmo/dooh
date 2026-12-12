import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { count, dash } from '../format'
import { TYPE_LABEL } from '../connectionTypes'
import type { Connection, TestResult } from '../types'

export default function ConnectionDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const connection = useLoad<Connection>(`/admin/connections/${id}`)
  const [testing, setTesting] = useState(false)
  const [result, setResult] = useState<{ ok: boolean; text: string }>()
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState<string>()

  const c = connection.data
  const typeName = c ? dash(TYPE_LABEL[c.type] ?? c.type) : '—'

  async function test() {
    setTesting(true)
    setResult(undefined)
    try {
      const r = await api<TestResult>('POST', `/admin/connections/${id}/test`)
      setResult(r.ok ? { ok: true, text: `Connected. ${count(r.promo_count, 'promo', 'promos')} found.` } : { ok: false, text: 'Could not connect.' })
    } catch (err) {
      setResult({ ok: false, text: errorText(err) })
    } finally {
      setTesting(false)
    }
  }

  async function remove() {
    setDeleteBusy(true)
    setDeleteError(undefined)
    try {
      await api('DELETE', `/admin/connections/${id}`)
      navigate('/connections', { replace: true })
    } catch (err) {
      setDeleteError(errorText(err)) // 409: a screen still uses this connection
      setDeleteBusy(false)
    }
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'Connections', to: '/connections' }, { label: c?.name ?? 'Connection' }]} />
      <PageHeader
        title={c?.name ?? 'Connection'}
        subtitle={c && `Data sources · ${typeName}`}
        actions={
          c && (
            <Link to={`/connections/${c.id}/edit`} className="btn-primary">
              Edit
            </Link>
          )
        }
      />
      {!c && <LoadMessage state={connection} failText="Could not load this connection." />}
      {c && (
        <>
          <div className="detail-cards">
            <Card title="Connection">
              <dl className="detail-grid">
                <dt>Name</dt>
                <dd>{c.name}</dd>
                <dt>Type</dt>
                <dd>{typeName}</dd>
                <dt>Address</dt>
                <dd>{dash(c.base_url)}</dd>
              </dl>
            </Card>
            <Card title="Access">
              <dl className="detail-grid">
                <dt>API key</dt>
                <dd>{c.has_key ? 'Saved' : '—'}</dd>
                <dt>API secret</dt>
                <dd>{c.has_key ? 'Saved' : '—'}</dd>
              </dl>
            </Card>
            <Card title="Data">
              <dl className="detail-grid">
                <dt>Price list</dt>
                <dd>{dash(c.price_list)}</dd>
                <dt>Company</dt>
                <dd>{dash(c.company)}</dd>
              </dl>
            </Card>
            <Card title="Check connection" subtitle="Asks the ERPNext server for the active promos.">
              <div className="promo-actions">
                <button type="button" className="btn-outline" onClick={test} disabled={testing}>Test connection</button>
              </div>
              {result && (
                <p className={result.ok ? 'muted' : 'error'} role="status">
                  {result.text}
                </p>
              )}
            </Card>
          </div>
          <div className="promo-danger">
            <button type="button" className="btn-danger" onClick={() => setDeleteOpen(true)}>Delete</button>
          </div>
        </>
      )}

      <ConfirmDialog
        open={deleteOpen}
        title="Delete this connection?"
        message="The connection and its saved key are removed. This cannot be undone."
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
