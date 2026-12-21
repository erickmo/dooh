import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { Check } from 'lucide-react'
import FlowDiagram from '../components/FlowDiagram'
import { ListCard } from '../components/ListCard'
import { LoadMessage } from '../components/LoadMessage'
import { Panel } from '../components/Panel'
import ConnectionBadge from '../components/ConnectionBadge'
import { startProgress } from '../data/startSteps'
import { api } from '../api'
import { useLoad } from '../data/useLoad'
import { dash, dateTime, money } from '../format'
import type { Group, Screen, Template } from '../types'
import { Button, Card, PageHeader, type Column } from '../kit'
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

// One number card: label, big number, a hint, and a link to the list. A failed load shows Try again.
function KpiCard({ label, hint, to, value, error, onRetry }: { label: string; hint: string; to: string; value?: number | string; error?: string; onRetry: () => void }) {
  return (
    <Card className="grid content-between gap-3 p-5">
      <Link to={to} className="grid gap-1 text-ink no-underline">
        <span className="text-xs font-medium text-muted">{label}</span>
        <strong className="text-[28px] leading-9 font-semibold tracking-[-0.02em]">{value ?? (error ? '—' : '…')}</strong>
        <span className="text-xs text-muted">{error ? t('Could not load.') : hint}</span>
      </Link>
      {error && (
        <div>
          <Button variant="secondary" size="small" onClick={onRetry}>
            {t('Try again')}
          </Button>
        </div>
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

  const templateName = (s: Screen) => dash(templates.data?.find((tp) => tp.id === s.template)?.name ?? s.template)
  const newest = [...(screens.data ?? [])].sort((a, b) => b.created_at.localeCompare(a.created_at)).slice(0, 5)
  const columns: Column<Screen>[] = [
    { key: 'name', label: t('Name'), primary: true, render: (s) => s.name },
    { key: 'template', label: t('Template'), render: templateName },
    { key: 'size', label: t('Screen size'), render: (s) => `${s.width} × ${s.height}` },
    { key: 'slides', label: t('Group promo slides'), kind: 'number', render: (s) => s.content_count },
    { key: 'connection', label: t('Connection'), render: (s) => <ConnectionBadge connection={s.connection} /> },
  ]
  const offline = (screens.data ?? []).filter((s) => s.connection === 'offline').length

  // Start steps for a new client, in order. A step is done when its data exists; the last one when a TV has
  // opened a screen link at least once (the server records each screen's first connection).
  // The card waits until all three lists have loaded, so it does not flash on the way in.
  const ready = groups.data !== undefined && screens.data !== undefined && templates.data !== undefined
  const { hasGroup, hasSlides, hasScreen, hasTv, waitingScreen } = startProgress(groups.data ?? [], screens.data ?? [])
  // With no slides yet, the button opens the first group's promo slide popup straight from its address.
  const firstGroup = groups.data?.[0]
  const steps = [
    {
      text: t('Make a screen group. It holds the look, timing, logo, colours, news and promo slides.'),
      done: hasGroup,
      action: { label: t('New screen group'), to: '/groups?dialog=new-group' },
    },
    {
      text: t('Add promo slides to the group, on its page.'),
      done: hasSlides,
      action: { label: t('Add promo slides'), to: firstGroup ? `/groups/${firstGroup.id}?dialog=new-content` : '/groups' },
    },
    {
      text: t('Add a screen and pick its group.'),
      done: hasScreen,
      action: { label: t('New screen'), to: '/screens?dialog=new-screen' },
    },
    {
      text: t('Open the screen’s link in the web browser of the TV, or type a TV code from the screen page. This step ticks by itself when the TV connects.'),
      done: hasTv,
      action: { label: t('Get the screen link'), to: waitingScreen ? `/screens/${waitingScreen.id}` : '/screens' },
    },
  ]
  const doneCount = steps.filter((s) => s.done).length
  // The first step still to do; -1 when all are done.
  const current = ready ? steps.findIndex((s) => !s.done) : -1
  // Only the TV step is left: the page waits for a screen to connect.
  const waitingTv = ready && current === 3
  // A screen that is off (turned off, or its paid month has ended) cannot connect, so waiting alone will not help.
  const waitingScreenOff = waitingTv && waitingScreen?.connection === 'off'

  // While the last step waits for the TV, check every 15 seconds, so the tick shows without a reload.
  // The check is quiet: a failed one changes nothing on the page and the next one tries again. The lists are
  // loaded again only once a check has seen a connected screen.
  const reloadScreens = screens.reload
  useEffect(() => {
    if (!waitingTv) return
    let live = true
    const timer = window.setInterval(() => {
      if (document.hidden) return
      api<Screen[]>('GET', '/admin/screens')
        .then((list) => {
          if (live && list.some((s) => s.last_seen_at !== null)) reloadScreens()
        })
        .catch(() => {
          // try again on the next tick
        })
    }, 15000)
    return () => {
      live = false
      window.clearInterval(timer)
    }
  }, [waitingTv, reloadScreens])

  // Remember that this visit saw the TV step waiting, so the moment it connects gets a line of its own.
  const [sawWaiting, setSawWaiting] = useState(false)
  if (waitingTv && !sawWaiting) setSawWaiting(true)
  const justConnected = sawWaiting && ready && current === -1

  return (
    <div className="ui3-page">
      <section className="dash-hero">
        <PageHeader title={t('Dashboard')} subtitle={t('Your screen groups, screens and templates at a glance.')} />
        <div className="dash-kpis mt-4">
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
      {offline > 0 && (
        <div role="status" className="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-900">
          <span>{t('Offline now: {count}. Check that each TV is on and connected to the internet.', { count: offline })}</span>
          <Button onClick={() => navigate('/screens')}>{t('See screens')}</Button>
        </div>
      )}
      {justConnected && (
        <div role="status" className="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-emerald-300 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
          <span>{t('Your TV is connected. It now shows the promo slides of its group.')}</span>
          <Button variant="secondary" onClick={() => navigate('/screens')}>
            {t('See screens')}
          </Button>
        </div>
      )}
      {current !== -1 && (
        <Panel title={t('Start here')} subtitle={t('{done} of {total} steps done. After the last one, your promos are on the TV.', { done: doneCount, total: steps.length })}>
          <div className="mb-4 h-1.5 w-full overflow-hidden rounded-full bg-sunken" role="progressbar" aria-label={t('Start here')} aria-valuemin={0} aria-valuemax={steps.length} aria-valuenow={doneCount}>
            <div className="h-full rounded-full bg-brand transition-[width]" style={{ width: `${(doneCount / steps.length) * 100}%` }} />
          </div>
          <ol className="grid gap-2 text-sm">
            {steps.map((s, i) => (
              <li
                key={s.text}
                aria-current={i === current ? 'step' : undefined}
                className={`flex flex-wrap items-center gap-3 rounded-lg border px-3 py-2.5 ${i === current ? 'border-brand bg-sunken' : 'border-line'}`}
              >
                <span
                  aria-hidden="true"
                  className={`grid size-6 shrink-0 place-items-center rounded-full text-xs font-semibold ${s.done ? 'bg-emerald-600 text-white' : i === current ? 'bg-brand text-white' : 'bg-sunken text-muted'}`}
                >
                  {s.done ? <Check size={14} /> : i + 1}
                </span>
                <span className={`min-w-0 flex-1 basis-56 ${s.done ? 'text-muted' : 'text-ink'}`}>
                  {s.text}
                  {s.done && <span className="sr-only"> ({t('Done')})</span>}
                </span>
                {i === current && <Button onClick={() => navigate(s.action.to)}>{s.action.label}</Button>}
              </li>
            ))}
          </ol>
          {waitingTv && (
            <p className="ui3-muted mt-3 text-xs" role="status">
              {waitingScreenOff
                ? t('This screen is off: it is turned off, or its paid month has ended. A TV cannot show it until it is on.')
                : t('Waiting for the TV. This page checks by itself every 15 seconds.')}
            </p>
          )}
        </Panel>
      )}
      <Panel title={t('How it fits together')}>
        <FlowDiagram />
      </Panel>
      {screens.data === undefined ? (
        <Card>
          <LoadMessage state={screens} failText={t('Could not load the screens. Reload the page to try again.')} />
        </Card>
      ) : (
        <ListCard
          title={t('Newest screens')}
          extra={
            <Link to="/screens" className="ui3-link">
              {t('All screens')}
            </Link>
          }
          columns={columns}
          rows={newest}
          rowKey={(s) => String(s.id)}
          onRowClick={(s) => navigate(`/screens/${s.id}`)}
          emptyText={t('No screens yet. Open a screen group and use New screen to add one.')}
        />
      )}
    </div>
  )
}
