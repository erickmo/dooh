import { useState } from 'react'
import { Link, Outlet, useMatch, useNavigate } from 'react-router'
import { Button, DockedMenu, Icon, type MenuEntry, SplitPanes, TextInput } from '../kit'
import { LoadMessage } from '../components/LoadMessage'
import { useDialogUrl } from '../data/dialogUrl'
import type { GroupsContext } from '../data/groupsContext'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Group } from '../types'
import GroupDialog from './GroupDialog'
import { t } from '../i18n'

// Screen groups in two panes: the list of groups on the left (the shared docked pane), and the chosen group's detail on the right (its own address: /groups/<id>).
// On a phone the two panes are two pages (SplitPanes shows tabs). New group opens a dialog (?dialog=new-group) over this page.
export default function GroupsPage() {
  const navigate = useNavigate()
  const groups = useLoad<Group[]>('/admin/groups')
  const { dialog, open, close } = useDialogUrl()
  const match = useMatch('/groups/:id')
  const selected = match ? Number(match.params.id) : 0
  const [query, setQuery] = useState('')

  const q = query.trim().toLowerCase()
  const list = (groups.data ?? [])
    .filter((g) => !q || g.name.toLowerCase().includes(q))
    .sort((a, b) => a.name.localeCompare(b.name))

  // The left pane is the shared docked pane (DockedMenu, light). Its head holds the title, the New group button and the search.
  const head = (
    <div className="grid gap-3">
      <div className="flex items-center justify-between gap-3">
        <div className="grid min-w-0 gap-1">
          <h2 className="text-base">{t('Screen groups')}</h2>
          {groups.data && <span className="ui3-muted text-sm">{count(groups.data.length, 'group', 'groups')}</span>}
        </div>
        <Button onClick={() => open('new-group')}>
          <Icon name="plus" size={14} /> {t('New group')}
        </Button>
      </div>
      <div className="ui3-input-icon">
        <Icon name="search" size={16} />
        <TextInput type="search" aria-label={t('Find a group')} placeholder={t('Find a group')} value={query} onChange={(e) => setQuery(e.target.value)} />
      </div>
    </div>
  )
  const entries: MenuEntry[] = list.map((g) => ({ key: String(g.id), label: g.name, to: `/groups/${g.id}`, active: g.id === selected, meta: g.screen_count }))
  const empty =
    groups.data === undefined ? (
      <LoadMessage state={groups} failText={t('Could not load screen groups.')} />
    ) : q ? (
      t('No group matches.')
    ) : (
      t('No screen groups yet. Add one with New group.')
    )
  const listPane = <DockedMenu head={head} entries={entries} label={t('Screen groups')} empty={empty} />

  const detailPane = selected ? (
    <>
      <Link to="/groups" className="ui3-link mt-6 ml-8 inline-block text-sm max-lg:m-0 max-lg:mb-3">
        {t('← All groups')}
      </Link>
      <Outlet context={{ reloadGroups: groups.reload } satisfies GroupsContext} />
    </>
  ) : (
    <div className="ui3-split__empty m-8 max-lg:m-0">
      <p>{t('Pick a screen group on the left to see and edit it.')}</p>
      <Button variant="secondary" onClick={() => open('new-group')}>
        {t('New group')}
      </Button>
    </div>
  )

  return (
    <>
      <SplitPanes list={listPane} detail={detailPane} listLabel={t('Screen groups')} detailLabel={t('Group')} />
      {dialog === 'new-group' && (
        <GroupDialog
          onSaved={(g) => {
            groups.reload()
            navigate(`/groups/${g.id}`, { replace: true })
          }}
          onClose={close}
        />
      )}
    </>
  )
}
