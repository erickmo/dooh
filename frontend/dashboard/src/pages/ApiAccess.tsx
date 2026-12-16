import { Fragment, useState, type FormEvent } from 'react'
import { Plus } from 'lucide-react'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import Dialog from '../components/Dialog'
import DataTable, { Pager, type Column } from '../components/DataTable'
import { LoadMessage } from '../components/AsyncCard'
import { Card, Field, PageHeader } from '../components/ui'
import { api, ApiError, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { dateTime } from '../format'
import type { ApiToken, CreatedApiToken, Group } from '../types'

// API access: tokens that let this client's own system add promo slides to a group.
// A new token is shown once, in the card under the heading. Its value is never shown again.
// Dialogs have their own addresses: ?dialog=new-token, or ?dialog=revoke-token&item=<id>. The token value never goes in the address.
export default function ApiAccess() {
  const tokens = useLoad<ApiToken[]>('/admin/api-tokens')
  const groups = useLoad<Group[]>('/admin/groups')
  const { dialog, item, open, close } = useDialogUrl()
  const [created, setCreated] = useState<CreatedApiToken>()
  const [copied, setCopied] = useState(false)
  const [copyFailed, setCopyFailed] = useState(false)
  const [revokeBusy, setRevokeBusy] = useState(false)
  const [revokeError, setRevokeError] = useState<string>()
  const revoking = dialog === 'revoke-token' ? tokens.data?.find((t) => t.id === item) : undefined

  const columns: Column<ApiToken>[] = [
    { key: 'name', header: 'Name', sortBy: (t) => t.name, render: (t) => t.name },
    { key: 'created', header: 'Created', nowrap: true, sortBy: (t) => t.created_at, render: (t) => dateTime(t.created_at) },
    { key: 'used', header: 'Last used', nowrap: true, sortBy: (t) => t.last_used_at ?? '', render: (t) => dateTime(t.last_used_at) },
    {
      key: 'revoke',
      header: <span className="sr-only">Action</span>,
      align: 'end',
      render: (t) => (
        <button type="button" className="btn-outline danger" onClick={() => open('revoke-token', t.id)}>
          Delete
        </button>
      ),
    },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(tokens.data, columns)

  // The example runs against the same address as this dashboard, so the host is filled in here.
  const example = [
    `curl -X POST ${window.location.origin}/api/v1/groups/GROUP_ID/contents \\`,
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
      setCopyFailed(false)
    } catch {
      // clipboard blocked: say so, and the token stays on the page so it can be selected by hand
      setCopyFailed(true)
    }
  }

  async function revoke() {
    if (!revoking) return
    setRevokeBusy(true)
    setRevokeError(undefined)
    try {
      await api('DELETE', `/admin/api-tokens/${revoking.id}`)
      close()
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
        subtitle="A token lets your own system add promo slides to a group. A token works like a password, so keep it secret. Tokens are optional: you can also add promo slides by hand on the group page."
        actions={
          <button type="button" className="btn-primary" onClick={() => open('new-token')}>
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
                    setCopyFailed(false)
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
            {copyFailed && <p className="alert alert-warning" role="alert">Copy did not work. Select the token below and copy it by hand.</p>}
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
        <Card title="Example request" subtitle="Adds one promo slide to a group. Replace GROUP_ID with the ID of one of your groups below.">
          {(groups.error || groups.data === undefined) && <LoadMessage state={groups} failText="Could not load your groups." />}
          {groups.data?.length === 0 && <p className="muted small">No station groups yet. Add one first.</p>}
          {groups.data && groups.data.length > 0 && (
            <dl className="detail-grid">
              {groups.data.map((g) => (
                <Fragment key={g.id}>
                  <dt>{g.name}</dt>
                  <dd>ID {g.id}</dd>
                </Fragment>
              ))}
            </dl>
          )}
          <pre className="erp-pre">{example}</pre>
          <p className="muted small">Replace YOUR_TOKEN with your token, and GROUP_ID with the ID of one group above. Each -F line is one field of the promo slide.</p>
        </Card>
      </div>

      {dialog === 'new-token' && (
        <NewTokenDialog
          onCreated={(t) => {
            close()
            setCreated(t)
            setCopied(false)
            setCopyFailed(false)
            tokens.reload()
          }}
          onClose={close}
        />
      )}
      <ConfirmDialog
        open={!!revoking}
        title="Delete this token?"
        message={`${revoking?.name ?? 'This token'} stops working straight away. Any system that uses it must get a new token. This cannot be undone.`}
        confirmLabel="Delete"
        danger
        busy={revokeBusy}
        error={revokeError}
        onConfirm={revoke}
        onCancel={() => {
          close()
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
