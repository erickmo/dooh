import { useState, type FormEvent } from 'react'
import { Check, Code2, Copy, KeyRound, Layers, Link2, Plus, TriangleAlert } from 'lucide-react'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import Dialog from '../components/Dialog'
import DataTable, { Pager, type Column } from '../components/DataTable'
import { LoadMessage } from '../components/AsyncCard'
import { Field, PageHeader } from '../components/ui'
import { api, ApiError, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { dateTime } from '../format'
import type { ApiToken, CreatedApiToken, Group } from '../types'
import '../styles/api-access.css'

// API access: tokens that let this client's own system add promo slides to a group.
// A new token is shown once, in the card under the heading. The page calls a token a "key" in plain words. Its value is never shown again.
// Dialogs have their own addresses: ?dialog=new-token, or ?dialog=revoke-token&item=<id>. The token value never goes in the address.
export default function ApiAccess() {
  const tokens = useLoad<ApiToken[]>('/admin/api-tokens')
  const groups = useLoad<Group[]>('/admin/groups')
  const { dialog, item, open, close } = useDialogUrl()
  const [created, setCreated] = useState<CreatedApiToken>()
  const [copied, setCopied] = useState<string>()
  const [copyFailed, setCopyFailed] = useState<string>()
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
  const address = `${window.location.origin}/api/v1/groups/GROUP_ID/contents`
  const example = [
    `curl -X POST ${address} \\`,
    '  -H "Authorization: Bearer YOUR_TOKEN" \\',
    '  -F "name=Rice 5 kg" \\',
    '  -F "promo_title=Weekend deal" \\',
    '  -F "price=65000" \\',
    '  -F "old_price=75000" \\',
    '  -F "picture=@photo.jpg"',
  ].join('\n')

  // One copy helper for every copy button. `copied` / `copyFailed` hold the key of the last button used.
  async function copy(key: string, text: string) {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(key)
      setCopyFailed(undefined)
    } catch {
      // clipboard blocked: say so, and the text stays on the page so it can be selected by hand
      setCopied(undefined)
      setCopyFailed(key)
    }
  }

  const copyProps = { copied, copyFailed, onCopy: copy }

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
        subtitle="Let your own shop system add promo slides for you. This is optional: you can always add promo slides by hand on the group page."
        actions={
          <button type="button" className="btn-primary" onClick={() => open('new-token')}>
            <Plus size={16} aria-hidden="true" /> New key
          </button>
        }
      />
      <div className="api-page">
        {created && (
          <section className="api-new-key" aria-labelledby="api-new-key-title">
            <div className="api-new-key-head">
              <span className="api-icon api-icon-gold" aria-hidden="true"><KeyRound size={20} /></span>
              <div>
                <h2 id="api-new-key-title">Your new key: {created.name}</h2>
                <p className="api-new-key-warn"><TriangleAlert size={15} aria-hidden="true" /> Copy it now and keep it somewhere safe. You will not see it again.</p>
              </div>
            </div>
            <CopyRow id="token" label="Key" value={created.token} {...copyProps} />
            <div className="api-new-key-foot">
              <button
                type="button"
                className="btn-primary"
                onClick={() => {
                  setCreated(undefined)
                  setCopied(undefined)
                  setCopyFailed(undefined)
                }}
              >
                I saved it
              </button>
            </div>
          </section>
        )}

        <section className="api-card" aria-labelledby="api-steps-title">
          <h2 id="api-steps-title" className="api-card-title">How it works</h2>
          <ol className="api-steps">
            <li>
              <span className="api-step-num" aria-hidden="true">1</span>
              <div>
                <strong>Make a key</strong>
                <p>Press New key and give it a name, for example the name of your shop system.</p>
              </div>
            </li>
            <li>
              <span className="api-step-num" aria-hidden="true">2</span>
              <div>
                <strong>Save the key</strong>
                <p>The key is shown only once. It works like a password, so keep it secret.</p>
              </div>
            </li>
            <li>
              <span className="api-step-num" aria-hidden="true">3</span>
              <div>
                <strong>Pick a group</strong>
                <p>Copy the number of the group whose screens should show the slides.</p>
              </div>
            </li>
            <li>
              <span className="api-step-num" aria-hidden="true">4</span>
              <div>
                <strong>Send promo slides</strong>
                <p>Give the key, the group number and the address below to the person who runs your shop system.</p>
              </div>
            </li>
          </ol>
        </section>

        <section className="api-card api-card-flush" aria-labelledby="api-keys-title">
          <header className="api-card-head">
            <span className="api-icon" aria-hidden="true"><KeyRound size={18} /></span>
            <div>
              <h2 id="api-keys-title" className="api-card-title">Your keys</h2>
              <p className="api-card-sub">Delete a key when a system should stop adding slides.</p>
            </div>
          </header>
          {tokens.error && <div className="api-pad"><LoadMessage state={tokens} failText="Could not load your keys." /></div>}
          <DataTable
            rows={page}
            columns={columns}
            sortBy={sortKey}
            sortOrder={sortOrder}
            onSort={list.toggleSort}
            loading={tokens.loading && tokens.data === undefined}
            empty={tokens.error ? null : 'No keys yet. Make one with New key.'}
          />
          <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
        </section>

        <section className="api-card" aria-labelledby="api-groups-title">
          <header className="api-card-head">
            <span className="api-icon" aria-hidden="true"><Layers size={18} /></span>
            <div>
              <h2 id="api-groups-title" className="api-card-title">Group numbers</h2>
              <p className="api-card-sub">Each group has its own number. Use it in place of GROUP_ID.</p>
            </div>
          </header>
          {(groups.error || groups.data === undefined) && <LoadMessage state={groups} failText="Could not load your groups." />}
          {groups.data?.length === 0 && <p className="muted small">No station groups yet. Add one first.</p>}
          {groups.data && groups.data.length > 0 && (
            <ul className="api-group-list">
              {groups.data.map((g) => (
                <li key={g.id}>
                  <CopyRow id={`group-${g.id}`} label={g.name} value={String(g.id)} {...copyProps} />
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="api-card" aria-labelledby="api-address-title">
          <header className="api-card-head">
            <span className="api-icon" aria-hidden="true"><Link2 size={18} /></span>
            <div>
              <h2 id="api-address-title" className="api-card-title">Where to send slides</h2>
              <p className="api-card-sub">Your system sends each promo slide to this address.</p>
            </div>
          </header>
          <CopyRow id="address" label="Address" value={address} {...copyProps} />
          <p className="api-note">Put the group number in place of GROUP_ID. Send the key with every request.</p>
        </section>

        <section className="api-card" aria-labelledby="api-example-title">
          <header className="api-card-head">
            <span className="api-icon" aria-hidden="true"><Code2 size={18} /></span>
            <div>
              <h2 id="api-example-title" className="api-card-title">Example for your developer</h2>
              <p className="api-card-sub">Adds one promo slide to a group.</p>
            </div>
          </header>
          <div className="api-code">
            <div className="api-code-bar">
              <span>Example request</span>
              <CopyButton id="example" text={example} label="Copy example" {...copyProps} />
            </div>
            <pre tabIndex={0} aria-label="Example request">{example}</pre>
          </div>
          {copyFailed === 'example' && <CopyFailed />}
          <p className="api-note">Replace YOUR_TOKEN with your key, and GROUP_ID with a group number. Each -F line is one detail of the promo slide: its name, title, price, old price and picture.</p>
        </section>
      </div>

      {dialog === 'new-token' && (
        <NewTokenDialog
          onCreated={(t) => {
            close()
            setCreated(t)
            setCopied(undefined)
            setCopyFailed(undefined)
            tokens.reload()
          }}
          onClose={close}
        />
      )}
      <ConfirmDialog
        open={!!revoking}
        title="Delete this key?"
        message={`${revoking?.name ?? 'This key'} stops working straight away. Any system that uses it needs a new key. This cannot be undone.`}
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
    <Dialog open title="New key" onDismiss={onClose}>
      <p className="muted">Give the key a name you will know later, for example the name of the system that will use it.</p>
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
        <button type="submit" form="token-form" className="btn-primary" disabled={busy}>Make key</button>
      </div>
    </Dialog>
  )
}

type CopyProps = { copied?: string; copyFailed?: string; onCopy: (key: string, text: string) => void }

function CopyFailed() {
  return <p className="api-copy-failed" role="alert">Copy did not work. Select the text and copy it by hand.</p>
}

// Copy button that turns into "Copied" with a tick. The live region reads the change out.
function CopyButton({ id, text, label = 'Copy', copied, onCopy }: CopyProps & { id: string; text: string; label?: string }) {
  const done = copied === id
  return (
    <button type="button" className={`btn-small api-copy${done ? ' is-done' : ''}`} onClick={() => onCopy(id, text)}>
      {done ? <Check size={14} aria-hidden="true" /> : <Copy size={14} aria-hidden="true" />}
      <span aria-live="polite">{done ? 'Copied' : label}</span>
    </button>
  )
}

// A label, a value in a box that can be selected, and a copy button next to it.
function CopyRow({ id, label, value, ...copy }: CopyProps & { id: string; label: string; value: string }) {
  return (
    <div className="api-copy-row">
      <span className="api-copy-label">{label}</span>
      <div className="api-copy-line">
        <code className="api-value">{value}</code>
        <CopyButton id={id} text={value} {...copy} />
      </div>
      {copy.copyFailed === id && <CopyFailed />}
    </div>
  )
}
