import { Link, useNavigate } from 'react-router'
import DataTable, { type Column } from '../components/DataTable'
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
  ]

  return (
    <>
      <section className="dash-hero">
        <PageHeader title="Dashboard" subtitle="Your station groups, screens and templates at a glance." />
        <div className="dash-kpis">
          <KpiCard label="Station groups" hint="Groups that hold your screens." to="/groups" value={groups.data?.length} error={groups.error} onRetry={groups.reload} />
          <KpiCard label="Screens" hint="Screens that show promos." to="/stations" value={stations.data?.length} error={stations.error} onRetry={stations.reload} />
          <KpiCard label="Templates" hint="Looks a screen can use." to="/templates" value={templates.data?.length} error={templates.error} onRetry={templates.reload} />
        </div>
      </section>
      <Card className="dashboard-card" title="Newest screens" action={<Link to="/stations" className="btn-outline">All screens</Link>}>
        <DataTable
          rows={newest}
          columns={columns}
          onRowClick={(s) => navigate(`/stations/${s.id}`)}
          loading={stations.loading && stations.data === undefined}
          empty={stations.error ? null : 'No screens yet. Add one under Stations.'}
        />
      </Card>
    </>
  )
}
