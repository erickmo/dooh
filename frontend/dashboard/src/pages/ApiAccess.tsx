import { useState, type FormEvent } from 'react'
import { Plus } from 'lucide-react'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import Dialog from '../components/Dialog'
import DataTable, { Pager, type Column } from '../components/DataTable'
import { LoadMessage } from '../components/AsyncCard'
import { Card, Field, PageHeader } from '../components/ui'
import { api, ApiError, errorText } from '../api'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { dateTime } from '../format'
import type { ApiToken, CreatedApiToken } from '../types'

// API access: tokens that let this client's own system add contents to a screen.
// A new token is shown once, in the card under the heading. Its value is never shown again.
export default function ApiAccess() {
  const tokens = useLoad<ApiToken[]>('/admin/api-tokens')
  const [creating, setCreating] = useState(false)
  const [created, setCreated] = useState<CreatedApiToken>()
  const [copied, setCopied] = useState(false)
  const [revoking, setRevoking] = useState<ApiToken>()
  const [revokeBusy, setRevokeBusy] = useState(false)
  const [revokeError, setRevokeError] = useState<string>()

  const columns: Column<ApiToken>[] = [
    { key: 'name', header: 'Name', sortBy: (t) => t.name, render: (t) => t.name },
    { key: 'created', header: 'Created', nowrap: true, sortBy: (t) => t.created_at, render: (t) => dateTime(t.created_at) },
    { key: 'used', header: 'Last used', nowrap: true, sortBy: (t) => t.last_used_at ?? '', render: (t) => dateTime(t.last_used_at) },
    {
      key: 'revoke',
      header: <span className="sr-only">Revoke</span>,
      align: 'end',
      render: (t) => (
        <button type="button" className="btn-outline danger" onClick={() => setRevoking(t)}>
          Revoke
        </button>
      ),
    },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(tokens.data, columns)

  // The example runs against the same address as this dashboard, so the host is filled in here.
  const example = [
    `curl -X POST ${window.location.origin}/api/v1/stations/STATION_ID/contents \\`,
    '  -H "Authorization: Bearer YOUR_TOKEN" \\',
    '  -F "name=Rice 5 kg" \\',
    '  -F "promo_title=Weekend deal" \\',
    '  -F "price=65000" \\',
    '  -F "old_price=75000" \\',
    '  -F "picture=@photo.jpg"',
  ].join('\n')

  async function copyToken() {
    if (!created) return
    try {
      await navigator.clipboard.writeText(created.token)
      setCopied(true)
    } catch {
      // clipboard blocked: the token stays on the page, so it can be selected by hand
    }
  }

  async function revoke() {
    if (!revoking) return
    setRevokeBusy(true)
    setRevokeError(undefined)
    try {
      await api('DELETE', `/admin/api-tokens/${revoking.id}`)
      setRevoking(undefined)
      tokens.reload()
    } catch (err) {
      setRevokeError(errorText(err))
    } finally {
      setRevokeBusy(false)
    }
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'API access' }]} />
      <PageHeader
        title="API access"
        subtitle="Tokens let your own system add contents to a screen."
        actions={
          <button type="button" className="btn-primary" onClick={() => setCreating(true)}>
            <Plus size={16} aria-hidden="true" /> New token
          </button>
        }
      />
      <div className="stack">
        {created && (
          <Card
            title="Your new token"
            footer={
              <div className="promo-actions">
                <button type="button" className="btn-outline" onClick={copyToken}>
                  {copied ? 'Copied' : 'Copy'}
                </button>
                <button
                  type="button"
                  className="btn-primary"
                  onClick={() => {
                    setCreated(undefined)
                    setCopied(false)
                  }}
                >
                  Done
                </button>
              </div>
            }
          >
            <div className="alert alert-warning">
              <p className="alert-title">Copy it now. You cannot see it again.</p>
            </div>
            <pre className="erp-pre">{created.token}</pre>
          </Card>
        )}
        {tokens.error && <LoadMessage state={tokens} failText="Could not load the API tokens." />}
        <section className="card">
          <DataTable
            rows={page}
            columns={columns}
            sortBy={sortKey}
            sortOrder={sortOrder}
            onSort={list.toggleSort}
            loading={tokens.loading && tokens.data === undefined}
            empty={tokens.error ? null : 'No tokens yet. Add one with New token.'}
          />
          <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
        </section>
        <Card title="Example request" subtitle="Adds one content to a screen. STATION_ID is the number in the screen's page address (/stations/number).">
          <pre className="erp-pre">{example}</pre>
        </Card>
      </div>

      {creating && (
        <NewTokenDialog
          onCreated={(t) => {
            setCreating(false)
            setCreated(t)
            setCopied(false)
            tokens.reload()
          }}
          onClose={() => setCreating(false)}
        />
      )}
      <ConfirmDialog
        open={!!revoking}
        title="Revoke this token?"
        message={`${revoking?.name ?? 'This token'} stops working straight away. Any system that uses it must get a new token.`}
        confirmLabel="Revoke"
        danger
        busy={revokeBusy}
        error={revokeError}
        onConfirm={revoke}
        onCancel={() => {
          setRevoking(undefined)
          setRevokeError(undefined)
        }}
      />
    </>
  )
}

// New token: only a name. The reply carries the token value once; the page shows it.
function NewTokenDialog({ onCreated, onClose }: { onCreated: (t: CreatedApiToken) => void; onClose: () => void }) {
  const [name, setName] = useState('')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    setFormError(undefined)
    try {
      const t = await api<CreatedApiToken>('POST', '/admin/api-tokens', { name: name.trim() })
      onCreated(t)
    } catch (err) {
      if (err instanceof ApiError && Object.keys(err.fields).length > 0) setErrors(err.fields)
      else setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog open title="New token" onDismiss={onClose}>
      <p className="muted">A token works for this client only. Give it a name you will know later.</p>
      <form id="token-form" onSubmit={onSubmit} noValidate>
        <div className="form-fields">
          <Field label="Name" required error={errors.name} hint="For example: Shop system">
            <input
              className="ctl"
              value={name}
              onChange={(e) => {
                setName(e.target.value)
                setErrors({})
                setFormError(undefined)
              }}
            />
          </Field>
        </div>
        {formError && <p className="error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="token-form" className="btn-primary" disabled={busy}>Create token</button>
      </div>
    </Dialog>
  )
}
