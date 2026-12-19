import { useNavigate } from 'react-router'
import { Plus } from 'lucide-react'
import DataTable, { Pager, type Column } from '../components/DataTable'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { PageHeader } from '../components/ui'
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
    { key: 'name', header: t('Name'), sortBy: (s) => s.name, render: (s) => s.name },
    { key: 'group', header: t('Group'), sortBy: (s) => s.group_name, render: (s) => dash(s.group_name) },
    { key: 'template', header: t('Template'), sortBy: templateName, render: templateName },
    { key: 'size', header: t('Screen size'), nowrap: true, render: (s) => `${s.width} × ${s.height}` },
    { key: 'slides', header: t('Group promo slides'), nowrap: true, sortBy: (s) => s.content_count, render: (s) => s.content_count },
    { key: 'settings', header: t('Settings'), nowrap: true, render: (s) => (s.use_group_settings ? t('Group') : t('Own')) },
  ]
  const { list, sortKey, sortOrder, page, total } = useListPage(screens.data, columns)

  return (
    <>
      <Breadcrumbs items={[{ label: t('Screens') }]} />
      <PageHeader
        title={t('Screens')}
        subtitle={screens.data && count(screens.data.length, 'screen', 'screens')}
        actions={
          <button type="button" className="btn-primary" onClick={() => open('new-screen')}>
            <Plus size={16} aria-hidden="true" /> {t('New screen')}
          </button>
        }
      />
      <p className="muted">{t('A screen is one TV. It belongs to one screen group and shows that group’s promo slides.')}</p>
      {screens.error && <LoadMessage state={screens} failText={t('Could not load screens.')} />}
      <section className="card">
        <DataTable
          rows={page}
          columns={columns}
          sortBy={sortKey}
          sortOrder={sortOrder}
          onSort={list.toggleSort}
          onRowClick={(s) => navigate(`/screens/${s.id}`)}
          loading={screens.loading && screens.data === undefined}
          empty={screens.error ? null : t('No screens yet. Add one with New screen.')}
        />
        <Pager start={list.start} pageLength={list.pageLength} total={total} onStart={list.setStart} onPageLength={list.setPageLength} />
      </section>
      {dialog === 'new-screen' && (
        <ScreenDialog
          onSaved={(s) => navigate(`/screens/${s.id}`, { replace: true })}
          onClose={close}
        />
      )}
    </>
  )
}
