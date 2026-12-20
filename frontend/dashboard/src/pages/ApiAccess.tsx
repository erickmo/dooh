import { useState, type FormEvent } from 'react'
import { Check, Copy, Plus } from 'lucide-react'
import ConfirmDialog from '../components/ConfirmDialog'
import { ListCard } from '../components/ListCard'
import { Panel } from '../components/Panel'
import { LoadMessage } from '../components/LoadMessage'
import { api, ApiError, errorText } from '../api'
import { useDialogUrl } from '../data/dialogUrl'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { dateTime } from '../format'
import type { ApiToken, CreatedApiToken, Group } from '../types'
import { Button, Dialog, FormField, Icon, PageHeader, TextInput, type Column } from '../kit'
import { t } from '../i18n'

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
    { key: 'name', label: t('Name'), primary: true, sortable: true, render: (k) => k.name },
    { key: 'created', label: t('Created'), sortable: true, render: (k) => dateTime(k.created_at) },
    { key: 'used', label: t('Last used'), sortable: true, render: (k) => dateTime(k.last_used_at) },
    {
      key: 'revoke',
      label: t('Action'),
      render: (k) => (
        <Button variant="danger" size="small" onClick={() => open('revoke-token', k.id)}>
          {t('Delete')}
        </Button>
      ),
    },
  ]
  const list = useListPage(tokens.data, { name: (k) => k.name, created: (k) => k.created_at, used: (k) => k.last_used_at ?? '' }, [['name', 'asc']])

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

  const steps: { title: string; text: string }[] = [
    { title: t('Make a key'), text: t('Press New key and give it a name, for example the name of your shop system.') },
    { title: t('Save the key'), text: t('The key is shown only once. It works like a password, so keep it secret.') },
    { title: t('Pick a group'), text: t('Copy the number of the group whose screens should show the slides.') },
    { title: t('Send promo slides'), text: t('Give the key, the group number and the address below to the person who runs your shop system.') },
  ]

  return (
    <div className="ui3-page">
      <PageHeader
        title={t('API access')}
        subtitle={t('Let your own shop system add promo slides for you. This is optional: you can always add promo slides by hand on the group page.')}
        actions={
          <Button onClick={() => open('new-token')}>
            <Plus size={14} aria-hidden="true" /> {t('New key')}
          </Button>
        }
      />
      {created && (
        <Panel title={t('Your new key: {name}', { name: created.name })} subtitle={t('Copy it now and keep it somewhere safe. You will not see it again.')}>
          <CopyRow id="token" label={t('Key')} value={created.token} {...copyProps} />
          <div className="mt-4">
            <Button
              onClick={() => {
                setCreated(undefined)
                setCopied(undefined)
                setCopyFailed(undefined)
              }}
            >
              {t('I saved it')}
            </Button>
          </div>
        </Panel>
      )}

      <Panel title={t('How it works')}>
        <ol className="grid gap-4 md:grid-cols-2">
          {steps.map((step, i) => (
            <li key={step.title} className="flex gap-3">
              <span className="grid size-7 shrink-0 place-items-center rounded-full bg-brand-soft text-xs font-semibold text-brand" aria-hidden="true">
                {i + 1}
              </span>
              <div className="grid gap-1 text-sm">
                <strong className="text-ink">{step.title}</strong>
                <p className="ui3-muted">{step.text}</p>
              </div>
            </li>
          ))}
        </ol>
      </Panel>

      {tokens.data === undefined ? (
        <Panel title={t('Your keys')} subtitle={t('Delete a key when a system should stop adding slides.')}>
          <LoadMessage state={tokens} failText={t('Could not load your keys.')} />
        </Panel>
      ) : (
        <ListCard
          title={t('Your keys')}
          subtitle={t('Delete a key when a system should stop adding slides.')}
          columns={columns}
          rows={list.rows}
          rowKey={(k) => String(k.id)}
          sort={list.sort}
          onSort={list.onSort}
          emptyText={t('No keys yet. Make one with New key.')}
          paging={list.paging}
        />
      )}
      {tokens.error && tokens.data !== undefined && <LoadMessage state={tokens} failText={t('Could not load your keys.')} />}

      <Panel title={t('Group numbers')} subtitle={t('Each group has its own number. Use it in place of GROUP_ID.')}>
        {(groups.error || groups.data === undefined) && <LoadMessage state={groups} failText={t('Could not load your groups.')} />}
        {groups.data?.length === 0 && <p className="ui3-muted text-sm">{t('No screen groups yet. Add one first.')}</p>}
        {groups.data && groups.data.length > 0 && (
          <ul className="grid gap-3">
            {groups.data.map((g) => (
              <li key={g.id}>
                <CopyRow id={`group-${g.id}`} label={g.name} value={String(g.id)} {...copyProps} />
              </li>
            ))}
          </ul>
        )}
      </Panel>

      <Panel title={t('Where to send slides')} subtitle={t('Your system sends each promo slide to this address.')}>
        <CopyRow id="address" label={t('Address')} value={address} {...copyProps} />
        <p className="ui3-muted mt-3 text-xs">{t('Put the group number in place of GROUP_ID. Send the key with every request.')}</p>
      </Panel>

      <Panel title={t('Example for your developer')} subtitle={t('Adds one promo slide to a group.')}>
        <div className="grid gap-2">
          <div className="flex items-center justify-between gap-2 text-xs text-muted">
            <span>{t('Example request')}</span>
            <CopyButton id="example" text={example} label={t('Copy example')} {...copyProps} />
          </div>
          <pre tabIndex={0} aria-label={t('Example request')} className="overflow-x-auto rounded-md border border-line bg-sunken p-4 font-mono text-xs leading-5 text-ink">
            {example}
          </pre>
        </div>
        {copyFailed === 'example' && <CopyFailed />}
        <p className="ui3-muted mt-3 text-xs">
          {t('Replace YOUR_TOKEN with your key, and GROUP_ID with a group number. Each -F line is one detail of the promo slide: its name, title, price, old price and picture.')}
        </p>
      </Panel>

      {dialog === 'new-token' && (
        <NewTokenDialog
          onCreated={(tk) => {
            close()
            setCreated(tk)
            setCopied(undefined)
            setCopyFailed(undefined)
            tokens.reload()
          }}
          onClose={close}
        />
      )}
      <ConfirmDialog
        open={!!revoking}
        title={t('Delete this key?')}
        message={t('{name} stops working straight away. Any system that uses it needs a new key. This cannot be undone.', { name: revoking?.name ?? t('This key') })}
        confirmLabel={t('Delete')}
        danger
        busy={revokeBusy}
        error={revokeError}
        onConfirm={revoke}
        onCancel={() => {
          close()
          setRevokeError(undefined)
        }}
      />
    </div>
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
      const tk = await api<CreatedApiToken>('POST', '/admin/api-tokens', { name: name.trim() })
      onCreated(tk)
    } catch (err) {
      if (err instanceof ApiError && Object.keys(err.fields).length > 0) setErrors(err.fields)
      else setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog
      open
      title={t('New key')}
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button type="submit" form="token-form" busy={busy}>
            {t('Make key')}
          </Button>
        </>
      }
    >
      <p className="ui3-muted mb-4">{t('Give the key a name you will know later, for example the name of the system that will use it.')}</p>
      <form id="token-form" onSubmit={onSubmit} noValidate className="grid gap-4">
        <FormField id="token-name" label={t('Name')} required error={errors.name} help={t('For example: Shop system')}>
          <TextInput
            id="token-name"
            invalid={!!errors.name}
            value={name}
            onChange={(e) => {
              setName(e.target.value)
              setErrors({})
              setFormError(undefined)
            }}
          />
        </FormField>
        {formError && (
          <p className="ui3-error-box" role="alert">
            <Icon name="alert" size={15} />
            {formError}
          </p>
        )}
      </form>
    </Dialog>
  )
}

type CopyProps = { copied?: string; copyFailed?: string; onCopy: (key: string, text: string) => void }

function CopyFailed() {
  return (
    <p className="mt-2 text-sm text-red-600" role="alert">
      {t('Copy did not work. Select the text and copy it by hand.')}
    </p>
  )
}

// Copy button that turns into "Copied" with a tick. The live region reads the change out.
function CopyButton({ id, text, label = t('Copy'), copied, onCopy }: CopyProps & { id: string; text: string; label?: string }) {
  const done = copied === id
  return (
    <Button variant="secondary" size="small" onClick={() => onCopy(id, text)}>
      {done ? <Check size={14} aria-hidden="true" /> : <Copy size={14} aria-hidden="true" />}
      <span aria-live="polite">{done ? t('Copied') : label}</span>
    </Button>
  )
}

// A label, a value in a box that can be selected, and a copy button next to it.
function CopyRow({ id, label, value, ...copy }: CopyProps & { id: string; label: string; value: string }) {
  return (
    <div className="grid gap-1.5">
      <span className="text-xs font-medium text-body">{label}</span>
      <div className="flex flex-wrap items-center gap-2">
        <code className="min-w-0 flex-1 overflow-x-auto rounded-md border border-line bg-sunken px-3 py-2 font-mono text-xs text-ink">{value}</code>
        <CopyButton id={id} text={value} {...copy} />
      </div>
      {copy.copyFailed === id && <CopyFailed />}
    </div>
  )
}

