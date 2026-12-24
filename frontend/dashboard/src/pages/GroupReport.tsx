import { Printer } from 'lucide-react'
import { Link, useParams, useSearchParams } from 'react-router'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/LoadMessage'
import { Panel } from '../components/Panel'
import { Bars } from '../components/QrScans'
import { useLoad } from '../data/useLoad'
import { dash, dayName, duration, monthName, num, zoneName, zoneNow } from '../format'
import { t } from '../i18n'
import { Button, Card, type Column, DataTable, PartOf, SelectInput } from '../kit'
import type { Group } from '../types'
import '../styles/shown.css'

type Shown = {
  month: string
  since: string | null
  contents: { id: number; kind: 'promo' | 'banner'; name: string; deleted: boolean; times: number; seconds: number; days: number }[]
  days: { day: string; times: number }[]
  screens: { id: number; name: string; times: number; connected: number }[]
}

// Every month from the first one with numbers up to this one, newest first.
function monthsSince(since: string | null): string[] {
  const out: string[] = []
  const at = new Date(zoneNow())
  at.setUTCDate(1)
  const first = since?.slice(0, 7)
  do {
    out.push(at.toISOString().slice(0, 7))
    at.setUTCMonth(at.getUTCMonth() - 1)
  } while (first && at.toISOString().slice(0, 7) >= first)
  return out
}

// What the screens of one group showed in one month (?month=2026-12): the client prints it, or saves it as a PDF, as a proof
// for the brands it advertises.
export default function GroupReport() {
  const { id } = useParams()
  const [search, setSearch] = useSearchParams()
  const group = useLoad<Group>(`/admin/groups/${id}`)
  const picked = search.get('month') ?? ''
  const shown = useLoad<Shown>(`/admin/groups/${id}/shown${picked ? `?month=${encodeURIComponent(picked)}` : ''}`)
  const g = group.data
  const s = shown.data
  const months = monthsSince(s?.since ?? null)
  if (s && !months.includes(s.month)) months.push(s.month)
  const times = s?.screens.reduce((n, x) => n + x.times, 0) ?? 0

  const contentColumns: Column<Shown['contents'][number]>[] = [
    {
      key: 'name',
      label: t('Name'),
      primary: true,
      render: (c) => (
        <div>
          <strong>{c.name || t('Banner')}</strong>
          {(c.kind === 'banner' || c.deleted) && <span className="ui3-muted"> ({[c.kind === 'banner' && t('banner, stays on'), c.deleted && t('deleted')].filter(Boolean).join(', ')})</span>}
        </div>
      ),
    },
    { key: 'times', label: t('Times shown'), kind: 'number', render: (c) => (c.kind === 'banner' ? '—' : num(c.times)) },
    { key: 'seconds', label: t('Time on screen'), kind: 'number', render: (c) => duration(c.seconds) },
    { key: 'days', label: t('Days shown'), kind: 'number', render: (c) => c.days },
  ]
  const screenColumns: Column<Shown['screens'][number]>[] = [
    { key: 'name', label: t('Screen'), primary: true, render: (x) => (x.name ? <Link className="ui3-link" to={`/screens/${x.id}`}>{x.name}</Link> : t('Deleted screen')) },
    { key: 'times', label: t('Slides shown'), kind: 'number', render: (x) => num(x.times) },
    { key: 'connected', label: t('Connected'), kind: 'number', render: (x) => (x.name ? duration(x.connected) : '—') },
  ]

  return (
    <div className="ui3-page shr">
      <Breadcrumbs items={[{ label: t('Screen groups'), to: '/groups' }, { label: g?.name ?? '…', to: `/groups/${id}` }, { label: t('Showing report') }]} />
      <div className="ui3-page-head">
        <div>
          <p className="ui3-muted text-xs">{t('Showing report')}</p>
          <h1>{dash(g?.name)}</h1>
          {s && (
            <p className="ui3-muted text-sm">
              {monthName(s.month)} ({zoneName()})
            </p>
          )}
        </div>
        {s && (
          <div className="ui3-page-head__actions">
            <SelectInput aria-label={t('Month')} value={s.month} onChange={(e) => setSearch({ month: e.target.value }, { replace: true })}>
              {months.map((m) => (
                <option key={m} value={m}>
                  {monthName(m)}
                </option>
              ))}
            </SelectInput>
            <Button onClick={() => window.print()}>
              <Printer size={14} aria-hidden="true" /> {t('Print or save as PDF')}
            </Button>
          </div>
        )}
      </div>
      {!s && (
        <Card>
          <LoadMessage state={shown} failText={t('Could not load the report.')} />
        </Card>
      )}
      {s && (
        <>
          <Panel title={t('Slides and banners')} subtitle={t('How often each one came on a screen, added up over all screens of the group.')}>
            {s.contents.length === 0 ? (
              <p className="ui3-muted">{t('Nothing was counted in this month. A TV that was already on starts to count after it opens its link again.')}</p>
            ) : (
              <>
                <p className="qrs-total">
                  <strong>{num(times)}</strong> {t('times a slide was shown')}
                </p>
                <DataTable columns={contentColumns} rows={s.contents} rowKey={(c) => String(c.id)} />
                <Bars title={t('Times shown by date')} bars={s.days.map((d) => ({ name: dayName(d.day), n: d.times }))} every={7} />
              </>
            )}
          </Panel>
          <Panel title={t('Screens')} subtitle={t('How long each TV was connected in this month.')}>
            <DataTable columns={screenColumns} rows={s.screens} rowKey={(x) => String(x.id)} emptyText={t('No screens yet')} />
          </Panel>
          <p className="ui3-muted text-xs">
            {t('The TV counts a slide each time it comes on. The numbers cannot tell if the TV panel itself was switched off, or how many people looked.')}
            {s.since && ` ${t('Counting started on {day}.', { day: dayName(s.since) })}`}
          </p>
          <p className="shr-by">
            TAMPILNO · <PartOf />
          </p>
        </>
      )}
    </div>
  )
}
