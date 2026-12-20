import Breadcrumbs from '../components/Breadcrumbs'
import { useNavigate } from 'react-router'
import { Card, Button, Icon, PageHeader } from '../kit'
import { ListCard } from '../components/ListCard'
import { LoadMessage } from '../components/LoadMessage'
import ConnectionBadge from '../components/ConnectionBadge'
import type { Column } from '../kit'
import { useDialogUrl } from '../data/dialogUrl'
import { useListPage } from '../data/useListPage'
import { useLoad } from '../data/useLoad'
import { count, dash } from '../format'
import type { Screen, Template } from '../types'
import ScreenDialog from './ScreenDialog'
import { t } from '../i18n'

// New screen has its own address: ?dialog=new-screen.
export default function ScreensList() {
  const navigate = useNavigate()
  const screens = useLoad<Screen[]>('/admin/screens')
  const templates = useLoad<Template[]>('/admin/templates')
  const { dialog, open, close } = useDialogUrl()

  const templateName = (s: Screen) => dash(templates.data?.find((tp) => tp.id === s.template)?.name ?? s.template)
  const columns: Column<Screen>[] = [
    { key: 'name', label: t('Name'), primary: true, sortable: true, render: (s) => s.name },
    { key: 'group', label: t('Group'), sortable: true, render: (s) => dash(s.group_name) },
    { key: 'template', label: t('Template'), sortable: true, render: templateName },
    { key: 'size', label: t('Screen size'), render: (s) => `${s.width} × ${s.height}` },
    { key: 'slides', label: t('Group promo slides'), kind: 'number', sortable: true, render: (s) => s.content_count },
    { key: 'settings', label: t('Settings'), render: (s) => (s.use_group_settings ? t('Group') : t('Own')) },
    { key: 'connection', label: t('Connection'), render: (s) => <ConnectionBadge connection={s.connection} /> },
  ]
  const list = useListPage(screens.data, { name: (s) => s.name, group: (s) => s.group_name ?? '', template: templateName, slides: (s) => s.content_count }, [['name', 'asc']])

  return (
    <div className="ui3-page">
      <Breadcrumbs items={[{ label: t('Screens') }]} />
      <PageHeader
        title={t('Screens')}
        subtitle={screens.data ? count(screens.data.length, 'screen', 'screens') : undefined}
        actions={
          <Button onClick={() => open('new-screen')}>
            <Icon name="plus" size={14} /> {t('New screen')}
          </Button>
        }
      />
      <p className="ui3-muted">{t('A screen is one TV. It belongs to one screen group and shows that group’s promo slides.')}</p>
      {screens.data === undefined ? (
        <Card>
          <LoadMessage state={screens} failText={t('Could not load screens.')} />
        </Card>
      ) : (
        <ListCard
          columns={columns}
          rows={list.rows}
          rowKey={(s) => String(s.id)}
          sort={list.sort}
          onSort={list.onSort}
          onRowClick={(s) => navigate(`/screens/${s.id}`)}
          emptyText={t('No screens yet. Add one with New screen.')}
          paging={list.paging}
        />
      )}
      {dialog === 'new-screen' && <ScreenDialog onSaved={(s) => navigate(`/screens/${s.id}`, { replace: true })} onClose={close} />}
    </div>
  )
}
