import { useState } from 'react'
import { Link, Outlet, useMatch, useNavigate } from 'react-router'
import { Button, Card, Icon, PageHeader, SplitPanes, TextInput } from '../kit'
import { LoadMessage } from '../components/LoadMessage'
import { useDialogUrl } from '../data/dialogUrl'
import type { GroupsContext } from '../data/groupsContext'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Group } from '../types'
import GroupDialog from './GroupDialog'
import { t } from '../i18n'

// Screen groups in two panes: the list of groups on the left, and the chosen group's detail on the right (its own address: /groups/<id>).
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

  const listPane = (
    <div className="ui3-page">
      <PageHeader
        title={t('Screen groups')}
        subtitle={groups.data ? count(groups.data.length, 'group', 'groups') : undefined}
        actions={
          <Button onClick={() => open('new-group')}>
            <Icon name="plus" size={14} /> {t('New group')}
          </Button>
        }
      />
      <Card className="ui3-card--flush">
        <div className="ui3-divlist__bar">
          <div className="ui3-input-icon">
            <Icon name="search" size={16} />
            <TextInput type="search" aria-label={t('Find a group')} placeholder={t('Find a group')} value={query} onChange={(e) => setQuery(e.target.value)} />
          </div>
        </div>
        {groups.data === undefined ? (
          <LoadMessage state={groups} failText={t('Could not load screen groups.')} />
        ) : list.length === 0 ? (
          <p className="ui3-divlist__empty ui3-muted">{q ? t('No group matches.') : t('No screen groups yet. Add one with New group.')}</p>
        ) : (
          <ul className="ui3-divlist">
            {list.map((g) => (
              <li key={g.id}>
                <Link to={`/groups/${g.id}`} className="ui3-divlist__item" aria-current={g.id === selected ? 'true' : undefined}>
                  <span className="ui3-divlist__main">
                    <strong>{g.name}</strong>
                  </span>
                  <span className="ui3-muted text-sm">{g.screen_count}</span>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  )

  const detailPane = selected ? (
    <>
      <Link to="/groups" className="ui3-link mb-3 inline-block text-sm">
        {t('← All groups')}
      </Link>
      <Outlet context={{ reloadGroups: groups.reload } satisfies GroupsContext} />
    </>
  ) : (
    <div className="ui3-split__empty">
      <p>{t('Pick a screen group on the left to see and edit it.')}</p>
      <Button variant="secondary" onClick={() => open('new-group')}>
        {t('New group')}
      </Button>
    </div>
  )

  return (
    <>
      <SplitPanes list={listPane} detail={detailPane} listLabel={t('Screen groups')} detailLabel={t('Group')} fill />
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
