import { useState } from 'react'
import { Link, Outlet, useMatch, useNavigate } from 'react-router'
import { Plus, Search } from 'lucide-react'
import { LoadMessage } from '../components/AsyncCard'
import { useDialogUrl } from '../data/dialogUrl'
import type { GroupsContext } from '../data/groupsContext'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Group } from '../types'
import GroupDialog from './GroupDialog'
import { t } from '../i18n'

// Screen groups in two panes: the list of groups on the left, and the chosen group's detail on the right (its own address: /groups/<id>).
// On a narrow screen the panes show one at a time. New group opens a dialog (?dialog=new-group) over this page.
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

  return (
    <div className={`groups-split${selected ? ' has-detail' : ''}`}>
      <section className="card groups-list-pane" aria-label={t('Screen groups')}>
        <div className="groups-list-head">
          <div>
            <h2 className="groups-title">{t('Screen groups')}</h2>
            {groups.data && <p className="muted small">{count(groups.data.length, 'group', 'groups')}</p>}
          </div>
          <button type="button" className="btn-primary" onClick={() => open('new-group')}>
            <Plus size={16} aria-hidden="true" /> {t('New group')}
          </button>
        </div>
        <label className="groups-search">
          <Search size={16} aria-hidden="true" />
          <input className="ctl" type="search" placeholder={t('Find a group')} value={query} onChange={(e) => setQuery(e.target.value)} />
        </label>
        {groups.error && <LoadMessage state={groups} failText={t('Could not load screen groups.')} />}
        {groups.loading && groups.data === undefined && <p className="muted">{t('Loading…')}</p>}
        {groups.data && list.length === 0 && (
          <p className="muted">{q ? t('No group matches.') : t('No screen groups yet. Add one with New group.')}</p>
        )}
        <ul className="groups-list">
          {list.map((g) => (
            <li key={g.id}>
              <Link to={`/groups/${g.id}`} aria-current={g.id === selected ? 'page' : undefined}>
                <span className="groups-name">{g.name}</span>
                <span className="groups-count">{g.screen_count}</span>
              </Link>
            </li>
          ))}
        </ul>
      </section>
      <div className="groups-detail">
        {selected ? (
          <>
            <Link to="/groups" className="groups-back">
              {t('← All groups')}
            </Link>
            <Outlet context={{ reloadGroups: groups.reload } satisfies GroupsContext} />
          </>
        ) : (
          <div className="card groups-empty">
            <p>{t('Pick a screen group on the left to see and edit it.')}</p>
            <button type="button" className="btn-outline" onClick={() => open('new-group')}>
              {t('New group')}
            </button>
          </div>
        )}
      </div>
      {dialog === 'new-group' && (
        <GroupDialog
          onSaved={(g) => {
            groups.reload()
            navigate(`/groups/${g.id}`, { replace: true })
          }}
          onClose={close}
        />
      )}
    </div>
  )
}
