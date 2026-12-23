import { useState, type FormEvent } from 'react'
import { Plus } from 'lucide-react'
import ConfirmDialog from '../components/ConfirmDialog'
import { ListCard } from '../components/ListCard'
import { LoadMessage } from '../components/LoadMessage'
import { Panel } from '../components/Panel'
import { api, errorText } from '../api'
import { getRole } from '../auth'
import { useDialogUrl } from '../data/dialogUrl'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { dateTime } from '../format'
import type { TeamMember, TeamRole } from '../types'
import { Button, type Column, Dialog, FormField, Icon, PageHeader, SelectInput, TextInput } from '../kit'
import { t } from '../i18n'

// The team: the people who can sign in to this client. Everyone may see the list. Only an owner changes it.
// The server checks every change; the page only hides the buttons from everyone else.
// Dialogs have their own addresses: ?dialog=add-member, or ?dialog=role-member|reset-member|remove-member&item=<id>.
export default function TeamPage() {
  const team = useLoad<TeamMember[]>('/admin/team')
  const { dialog, item, open, close } = useDialogUrl()
  const owner = getRole() === 'owner'
  const target = team.data?.find((m) => m.id === item)
  const [removeBusy, setRemoveBusy] = useState(false)
  const [removeError, setRemoveError] = useState<string>()

  const columns: Column<TeamMember>[] = [
    {
      key: 'email',
      label: t('Email'),
      primary: true,
      sortable: true,
      render: (m) => (
        // A long email may break, so the buttons keep room: one line on wide screens, two lines at most on small laptops.
        <span className="inline-block [overflow-wrap:anywhere] min-[720px]:min-w-[140px]">
          {m.email}
          {m.you && <span className="ui3-muted"> ({t('you')})</span>}
        </span>
      ),
    },
    { key: 'role', label: t('Role'), sortable: true, render: (m) => roleLabel(m.role) },
    { key: 'added', label: t('Added'), sortable: true, render: (m) => dateTime(m.created_at) },
  ]
  if (owner) {
    columns.push({
      key: 'actions',
      label: t('Action'),
      render: (m) =>
        m.you ? null : (
          <div className="flex flex-wrap gap-2 min-[720px]:min-w-[264px] min-[1200px]:flex-nowrap">
            <Button variant="secondary" size="small" onClick={() => open('role-member', m.id)}>
              {t('Change role')}
            </Button>
            <Button variant="secondary" size="small" onClick={() => open('reset-member', m.id)}>
              {t('Reset password')}
            </Button>
            <Button variant="danger" size="small" onClick={() => open('remove-member', m.id)}>
              {t('Remove')}
            </Button>
          </div>
        ),
    })
  }
  const list = useListPage(team.data, { email: (m) => m.email, role: (m) => m.role, added: (m) => m.created_at }, [['email', 'asc']])

  async function remove() {
    if (!target) return
    setRemoveBusy(true)
    setRemoveError(undefined)
    try {
      await api('DELETE', `/admin/team/${target.id}`)
      close()
      team.reload()
    } catch (err) {
      setRemoveError(errorText(err))
    } finally {
      setRemoveBusy(false)
    }
  }

  return (
    <div className="ui3-page">
      <PageHeader
        title={t('Team')}
        subtitle={t('The people who can sign in to this client. Owners do everything. Editors change groups, screens and promo slides. Viewers can only look.')}
        actions={
          owner ? (
            <Button onClick={() => open('add-member')}>
              <Plus size={14} aria-hidden="true" /> {t('Add person')}
            </Button>
          ) : undefined
        }
      />
      {!owner && <p className="ui3-muted text-sm">{t('Only an owner can change the team. Ask the owner.')}</p>}

      {team.data === undefined ? (
        <Panel title={t('People')}>
          <LoadMessage state={team} failText={t('Could not load the team.')} />
        </Panel>
      ) : (
        <ListCard
          title={t('People')}
          columns={columns}
          rows={list.rows}
          rowKey={(m) => String(m.id)}
          sort={list.sort}
          onSort={list.onSort}
          emptyText={t('No one else yet.')}
          paging={list.paging}
        />
      )}
      {team.error && team.data !== undefined && <LoadMessage state={team} failText={t('Could not load the team.')} />}

      <Panel title={t('What each role can do')}>
        <ul className="grid gap-2 text-sm">
          <li>
            <strong className="text-ink">{t('Owner')}</strong> <span className="ui3-muted">{t('Everything, including the team, billing and API keys.')}</span>
          </li>
          <li>
            <strong className="text-ink">{t('Editor')}</strong> <span className="ui3-muted">{t('Groups, screens and promo slides. Not the team, billing or API keys.')}</span>
          </li>
          <li>
            <strong className="text-ink">{t('Viewer')}</strong> <span className="ui3-muted">{t('Only looks. Cannot change anything.')}</span>
          </li>
        </ul>
      </Panel>

      {owner && dialog === 'add-member' && (
        <AddMemberDialog
          onAdded={() => {
            close()
            team.reload()
          }}
          onClose={close}
        />
      )}
      {owner && target && dialog === 'role-member' && (
        <RoleDialog
          member={target}
          onDone={() => {
            close()
            team.reload()
          }}
          onClose={close}
        />
      )}
      {owner && target && dialog === 'reset-member' && <ResetPasswordDialog member={target} onDone={close} onClose={close} />}
      <ConfirmDialog
        open={owner && !!target && dialog === 'remove-member'}
        title={t('Remove {email}?', { email: target?.email ?? '' })}
        message={t('This person can no longer sign in, and anything they have open stops at once. This cannot be undone.')}
        confirmLabel={t('Remove')}
        danger
        busy={removeBusy}
        error={removeError}
        onConfirm={remove}
        onCancel={() => {
          close()
          setRemoveError(undefined)
        }}
      />
    </div>
  )
}

function roleLabel(role: TeamRole) {
  return role === 'owner' ? t('Owner') : role === 'editor' ? t('Editor') : t('Viewer')
}

function roleHelp(role: TeamRole) {
  return role === 'owner'
    ? t('Everything, including the team, billing and API keys.')
    : role === 'editor'
      ? t('Groups, screens and promo slides. Not the team, billing or API keys.')
      : t('Only looks. Cannot change anything.')
}

function RoleSelect({ value, onChange }: { value: TeamRole; onChange: (role: TeamRole) => void }) {
  return (
    <SelectInput id="team-role" value={value} onChange={(e) => onChange(e.target.value as TeamRole)}>
      <option value="owner">{t('Owner')}</option>
      <option value="editor">{t('Editor')}</option>
      <option value="viewer">{t('Viewer')}</option>
    </SelectInput>
  )
}

// Add a sign-in: the owner gives the email and a first password to the person.
function AddMemberDialog({ onAdded, onClose }: { onAdded: () => void; onClose: () => void }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState<TeamRole>('editor')
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setFormError(undefined)
    try {
      await api('POST', '/admin/team', { email: email.trim(), password, role })
      onAdded()
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog
      open
      title={t('Add person')}
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button type="submit" form="team-add-form" busy={busy}>
            {t('Add person')}
          </Button>
        </>
      }
    >
      <p className="ui3-muted mb-4">
        {t('Give this person the email and a first password. They sign in at the dashboard address and can change the password under Password.')}
      </p>
      <form id="team-add-form" onSubmit={onSubmit} noValidate className="grid gap-4">
        <FormField id="team-email" label={t('Email')} required>
          <TextInput id="team-email" type="email" autoComplete="off" value={email} onChange={(e) => setEmail(e.target.value)} />
        </FormField>
        <FormField id="team-password" label={t('First password')} required help={t('At least 8 characters.')}>
          <TextInput id="team-password" type="password" autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </FormField>
        <FormField id="team-role" label={t('Role')} required help={roleHelp(role)}>
          <RoleSelect value={role} onChange={setRole} />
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

// Change the role of one sign-in.
function RoleDialog({ member, onDone, onClose }: { member: TeamMember; onDone: () => void; onClose: () => void }) {
  const [role, setRole] = useState<TeamRole>(member.role)
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setFormError(undefined)
    try {
      await api('PUT', `/admin/team/${member.id}`, { role })
      onDone()
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog
      open
      title={t('Change role for {email}', { email: member.email })}
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button type="submit" form="team-role-form" busy={busy}>
            {t('Save')}
          </Button>
        </>
      }
    >
      <form id="team-role-form" onSubmit={onSubmit} noValidate className="grid gap-4">
        <FormField id="team-role" label={t('Role')} required help={roleHelp(role)}>
          <RoleSelect value={role} onChange={setRole} />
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

// Give a sign-in a new password. Its open sign-ins stop at once.
function ResetPasswordDialog({ member, onDone, onClose }: { member: TeamMember; onDone: () => void; onClose: () => void }) {
  const [password, setPassword] = useState('')
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setFormError(undefined)
    try {
      await api('POST', `/admin/team/${member.id}/password`, { password })
      onDone()
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog
      open
      title={t('New password for {email}', { email: member.email })}
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button type="submit" form="team-reset-form" busy={busy}>
            {t('Save')}
          </Button>
        </>
      }
    >
      <p className="ui3-muted mb-4">{t('Give the new password to this person. Their open sign-ins stop at once.')}</p>
      <form id="team-reset-form" onSubmit={onSubmit} noValidate className="grid gap-4">
        <FormField id="team-new-password" label={t('New password')} required help={t('At least 8 characters.')}>
          <TextInput id="team-new-password" type="password" autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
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
