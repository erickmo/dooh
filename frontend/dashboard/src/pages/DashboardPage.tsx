import { Link, useNavigate } from 'react-router'
import DataTable, { type Column } from '../components/DataTable'
import FlowDiagram from '../components/FlowDiagram'
import { Card, PageHeader } from '../components/ui'
import { useLoad } from '../data/useLoad'
import { dash } from '../format'
import type { Group, Station, Template } from '../types'

// One number card, same look as the ui2 dashboards: label, big number, a hint, and a link to the list.
function KpiCard({ label, hint, to, value, error, onRetry }: { label: string; hint: string; to: string; value?: number; error?: string; onRetry: () => void }) {
  return (
    <Card className="dash-kpi-card">
      <Link to={to} className="dash-kpi">
        <span className="dash-kpi-label">{label}</span>
        <span className="dash-kpi-value">{value ?? (error ? '—' : '…')}</span>
        <span className="dash-kpi-hint">{error ? 'Could not load.' : hint}</span>
      </Link>
      {error && (
        <button type="button" className="btn-outline dash-retry" onClick={onRetry}>
          Try again
        </button>
      )}
    </Card>
  )
}

// Overview of this client's data: how many station groups, screens and templates, and the newest screens.
// The top part sits on the purple gradient band (.dash-hero), like the ui2 overview.
export default function DashboardPage() {
  const navigate = useNavigate()
  const groups = useLoad<Group[]>('/admin/groups')
  const stations = useLoad<Station[]>('/admin/stations')
  const templates = useLoad<Template[]>('/admin/templates')

  const templateName = (s: Station) => dash(templates.data?.find((t) => t.id === s.template)?.name ?? s.template)
  const newest = [...(stations.data ?? [])].sort((a, b) => b.created_at.localeCompare(a.created_at)).slice(0, 5)
  const columns: Column<Station>[] = [
    { key: 'name', header: 'Name', render: (s) => s.name },
    { key: 'template', header: 'Template', render: templateName },
    { key: 'size', header: 'Screen size', nowrap: true, render: (s) => `${s.width} × ${s.height}` },
    { key: 'slides', header: 'Group promo slides', nowrap: true, render: (s) => s.content_count },
  ]

  // Start steps for a new client, in order. A step is done when its data exists.
  // The card waits until all three lists have loaded, so it does not flash on the way in.
  const ready = groups.data !== undefined && stations.data !== undefined && templates.data !== undefined
  const hasGroup = (groups.data?.length ?? 0) > 0
  const hasSlides = (groups.data ?? []).some((g) => g.content_count > 0)
  const hasScreen = (stations.data?.length ?? 0) > 0
  // With no slides yet, the button opens the first group's promo slide popup straight from its address.
  const firstGroup = groups.data?.[0]
  const next = !hasGroup
    ? { label: 'New station group', to: '/groups?dialog=new-group' }
    : !hasSlides
      ? { label: 'Add promo slides', to: firstGroup ? `/groups/${firstGroup.id}?dialog=new-content` : '/groups' }
      : !hasScreen
        ? { label: 'New station', to: '/stations?dialog=new-station' }
        : undefined

  return (
    <>
      <section className="dash-hero">
        <PageHeader title="Dashboard" subtitle="Your station groups, screens and templates at a glance." />
        <div className="dash-kpis">
          <KpiCard label="Station groups" hint="Groups that hold your screens." to="/groups" value={groups.data?.length} error={groups.error} onRetry={groups.reload} />
          <KpiCard label="Screens" hint="Screens that show promos." to="/stations" value={stations.data?.length} error={stations.error} onRetry={stations.reload} />
          <KpiCard label="Looks to pick from" hint="Choose one for each screen that does not use group settings." to="/templates" value={templates.data?.length} error={templates.error} onRetry={templates.reload} />
        </div>
      </section>
      {ready && next && (
        <Card className="dashboard-card" title="Start here" footer={<Link to={next.to} className="btn-primary">{next.label}</Link>}>
          <ol className="start-steps">
            <li>
              Make a station group. It holds the look, timing, logo, colours, news and promo slides.
              {hasGroup && <span className="start-done">Done</span>}
            </li>
            <li>
              Add promo slides to the group, on its page.
              {hasSlides && <span className="start-done">Done</span>}
            </li>
            <li>
              Add a screen and pick its group.
              {hasScreen && <span className="start-done">Done</span>}
            </li>
            <li>
              Open the screen’s link in the web browser of the TV. This page cannot see the TV, so this step has no tick.
            </li>
          </ol>
        </Card>
      )}
      <Card className="dashboard-card" title="How it fits together">
        <FlowDiagram />
      </Card>
      <Card className="dashboard-card" title="Newest screens" action={<Link to="/stations" className="btn-outline">All screens</Link>}>
        <DataTable
          rows={newest}
          columns={columns}
          onRowClick={(s) => navigate(`/stations/${s.id}`)}
          loading={stations.loading && stations.data === undefined}
          empty={stations.error ? 'Could not load the screens. Reload the page to try again.' : 'No screens yet. Add one under Screens, after you make a station group.'}
        />
      </Card>
    </>
  )
}
