import { Link, useNavigate } from 'react-router'
import DataTable, { type Column } from '../components/DataTable'
import FlowDiagram from '../components/FlowDiagram'
import { Card, PageHeader } from '../components/ui'
import { useLoad } from '../data/useLoad'
import { dash, dateTime, money } from '../format'
import type { Group, Screen, Template } from '../types'
import { t } from '../i18n'

// What the overview needs from GET /admin/billing: the wallet, and what the renewals due in the next 30 days will cost.
type BillingSummary = {
  balance: number
  upcoming: { kind: string; amount: number; date: string }[]
  upcoming_total: number
}

// The line under the upcoming charge: when the first renewal is due, and whether the wallet covers all of it.
function upcomingHint(b?: BillingSummary): string {
  if (!b) return ''
  if (b.upcoming.length === 0) return t('Nothing due in the next 30 days.')
  const first = b.upcoming.reduce((a, c) => (new Date(c.date) < new Date(a.date) ? c : a))
  const when = t('Next: {date}.', { date: dateTime(first.date) })
  return b.balance >= b.upcoming_total
    ? t('{when} The wallet covers it.', { when })
    : t('{when} The wallet is {amount} short.', { when, amount: money(b.upcoming_total - b.balance, 'IDR') })
}

// One number card, same look as the ui2 dashboards: label, big number, a hint, and a link to the list.
function KpiCard({ label, hint, to, value, error, onRetry }: { label: string; hint: string; to: string; value?: number | string; error?: string; onRetry: () => void }) {
  return (
    <Card className="dash-kpi-card">
      <Link to={to} className="dash-kpi">
        <span className="dash-kpi-label">{label}</span>
        <span className="dash-kpi-value">{value ?? (error ? '—' : '…')}</span>
        <span className="dash-kpi-hint">{error ? t('Could not load.') : hint}</span>
      </Link>
      {error && (
        <button type="button" className="btn-outline dash-retry" onClick={onRetry}>
          {t('Try again')}
        </button>
      )}
    </Card>
  )
}

// Overview of this client's data: how many screen groups, screens and templates, and the newest screens.
// The top part sits on the purple gradient band (.dash-hero), like the ui2 overview.
export default function DashboardPage() {
  const navigate = useNavigate()
  const groups = useLoad<Group[]>('/admin/groups')
  const screens = useLoad<Screen[]>('/admin/screens')
  const templates = useLoad<Template[]>('/admin/templates')
  const billing = useLoad<BillingSummary>('/admin/billing')

  const templateName = (s: Screen) => dash(templates.data?.find((t) => t.id === s.template)?.name ?? s.template)
  const newest = [...(screens.data ?? [])].sort((a, b) => b.created_at.localeCompare(a.created_at)).slice(0, 5)
  const columns: Column<Screen>[] = [
    { key: 'name', header: t('Name'), render: (s) => s.name },
    { key: 'template', header: t('Template'), render: templateName },
    { key: 'size', header: t('Screen size'), nowrap: true, render: (s) => `${s.width} × ${s.height}` },
    { key: 'slides', header: t('Group promo slides'), nowrap: true, render: (s) => s.content_count },
  ]

  // Start steps for a new client, in order. A step is done when its data exists.
  // The card waits until all three lists have loaded, so it does not flash on the way in.
  const ready = groups.data !== undefined && screens.data !== undefined && templates.data !== undefined
  const hasGroup = (groups.data?.length ?? 0) > 0
  const hasSlides = (groups.data ?? []).some((g) => g.content_count > 0)
  const hasScreen = (screens.data?.length ?? 0) > 0
  // With no slides yet, the button opens the first group's promo slide popup straight from its address.
  const firstGroup = groups.data?.[0]
  const next = !hasGroup
    ? { label: t('New screen group'), to: '/groups?dialog=new-group' }
    : !hasSlides
      ? { label: t('Add promo slides'), to: firstGroup ? `/groups/${firstGroup.id}?dialog=new-content` : '/groups' }
      : !hasScreen
        ? { label: t('New screen'), to: '/screens?dialog=new-screen' }
        : undefined

  return (
    <>
      <section className="dash-hero">
        <PageHeader title={t('Dashboard')} subtitle={t('Your screen groups, screens and templates at a glance.')} />
        <div className="dash-kpis">
          <KpiCard label={t('Screen groups')} hint={t('Groups that hold your screens.')} to="/groups" value={groups.data?.length} error={groups.error} onRetry={groups.reload} />
          <KpiCard label={t('Screens')} hint={t('Screens that show promos.')} to="/screens" value={screens.data?.length} error={screens.error} onRetry={screens.reload} />
          <KpiCard label={t('Looks to pick from')} hint={t('Choose one for each screen that does not use group settings.')} to="/templates" value={templates.data?.length} error={templates.error} onRetry={templates.reload} />
          <KpiCard
            label={t('Wallet balance')}
            hint={t('Credit for storage and screens. Add more with the + on the top bar.')}
            to="/billing"
            value={billing.data && money(billing.data.balance, 'IDR')}
            error={billing.error}
            onRetry={billing.reload}
          />
          <KpiCard
            label={t('Upcoming charge')}
            hint={upcomingHint(billing.data)}
            to="/billing"
            value={billing.data && money(billing.data.upcoming_total, 'IDR')}
            error={billing.error}
            onRetry={billing.reload}
          />
        </div>
      </section>
      {ready && next && (
        <Card className="dashboard-card" title={t('Start here')} footer={<Link to={next.to} className="btn-primary">{next.label}</Link>}>
          <ol className="start-steps">
            <li>
              {t('Make a screen group. It holds the look, timing, logo, colours, news and promo slides.')}
              {hasGroup && <span className="start-done">{t('Done')}</span>}
            </li>
            <li>
              {t('Add promo slides to the group, on its page.')}
              {hasSlides && <span className="start-done">{t('Done')}</span>}
            </li>
            <li>
              {t('Add a screen and pick its group.')}
              {hasScreen && <span className="start-done">{t('Done')}</span>}
            </li>
            <li>
              {t('Open the screen’s link in the web browser of the TV. This page cannot see the TV, so this step has no tick.')}
            </li>
          </ol>
        </Card>
      )}
      <Card className="dashboard-card" title={t('How it fits together')}>
        <FlowDiagram />
      </Card>
      <Card className="dashboard-card" title={t('Newest screens')} action={<Link to="/screens" className="btn-outline">{t('All screens')}</Link>}>
        <DataTable
          rows={newest}
          columns={columns}
          onRowClick={(s) => navigate(`/screens/${s.id}`)}
          loading={screens.loading && screens.data === undefined}
          empty={screens.error ? t('Could not load the screens. Reload the page to try again.') : t('No screens yet. Open a screen group and use New screen to add one.')}
        />
      </Card>
    </>
  )
}
