import { useEffect, useState } from 'react'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { Button } from '../kit'
import { DAY, dayStart, spansOf, stateAt, wall, type Scheduled, type Span } from '../data/schedule'
import { zoneName, zoneNow } from '../format'
import { t } from '../i18n'
import { clockText, datesText, dayText, hoursText, momentText } from './schedule'
import '../styles/schedule.css'

export type TimelineRow = Scheduled & { id: number; kind: string; name: string }

// The current minute on the client's clock.
export function useZoneNow(): number {
  const [now, setNow] = useState(zoneNow)
  useEffect(() => {
    const timer = window.setInterval(() => setNow(zoneNow()), 15_000)
    return () => window.clearInterval(timer)
  }, [])
  return now
}

const times = (spans: Span[]) => spans.map((s) => `${clockText(s.start)} – ${clockText(s.end, true)}`).join(', ')

// When each slide and banner shows: one row each, over one day (24 hours) or seven days. The line marks this minute.
// onOpen, when given, makes each row a button.
export default function ScheduleTimeline({ rows, start = 'day', onOpen }: { rows: TimelineRow[]; start?: 'day' | 'week'; onOpen?: (id: number) => void }) {
  const now = useZoneNow()
  const [view, setView] = useState(start)
  const [picked, setPicked] = useState<number>() // the first day shown; today when not picked
  const from = picked ?? dayStart(now)
  const days = view === 'day' ? 1 : 7
  const to = from + days * DAY
  const left = (at: number) => `${((at - from) / (to - from)) * 100}%`
  const move = (step: number) => setPicked(from + step * days * DAY)

  // what a row says when it has no time in this period
  const why = (r: TimelineRow) => {
    if (r.promo_end && wall(r.promo_end) < from) return t('Ended {date}', { date: momentText(r.promo_end) })
    if (r.promo_start && wall(r.promo_start) >= to) return t('Starts {date}', { date: momentText(r.promo_start) })
    return view === 'day' ? t('Not on this day') : t('Not in these 7 days')
  }

  return (
    <div className="sch">
      <div className="sch-bar">
        <div className="sch-views" role="group" aria-label={t('Period')}>
          <button type="button" className="ui3-chip" aria-pressed={view === 'day'} onClick={() => setView('day')}>{t('Day')}</button>
          <button type="button" className="ui3-chip" aria-pressed={view === 'week'} onClick={() => setView('week')}>{t('7 days')}</button>
        </div>
        <strong className="sch-title" aria-live="polite">
          {view === 'day' ? dayText(from, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }) : `${dayText(from)} – ${dayText(to - DAY)}`}
        </strong>
        <div className="sch-nav">
          <Button variant="secondary" size="small" aria-label={t('Earlier')} title={t('Earlier')} onClick={() => move(-1)}><ChevronLeft size={14} aria-hidden="true" /></Button>
          <Button variant="secondary" size="small" disabled={from === dayStart(now)} onClick={() => setPicked(undefined)}>{t('Today')}</Button>
          <Button variant="secondary" size="small" aria-label={t('Later')} title={t('Later')} onClick={() => move(1)}><ChevronRight size={14} aria-hidden="true" /></Button>
        </div>
      </div>

      <div className={`sch-grid is-${view}`}>
        <div className="sch-row sch-axis">
          <span className="sch-zone">{t('Time in {zone}', { zone: zoneName() })}</span>
          <span className="sch-ticks">
            {view === 'day'
              ? [0, 3, 6, 9, 12, 15, 18, 21, 24].map((h) => <span key={h} style={{ left: `${(h / 24) * 100}%` }}>{String(h).padStart(2, '0')}:00</span>)
              : Array.from({ length: 7 }, (_, i) => from + i * DAY).map((day) => (
                  <button key={day} type="button" className={day === dayStart(now) ? 'is-today' : undefined} style={{ left: left(day) }} title={t('Show this day')} onClick={() => { setPicked(day); setView('day') }}>
                    <span>{dayText(day, { weekday: 'short' })}</span> {dayText(day, { day: 'numeric' })}
                  </button>
                ))}
          </span>
        </div>
        {rows.map((r) => {
          const spans = spansOf(r, from, to)
          const note = spans.length === 0 ? why(r) : view === 'day' ? times(spans) : `${hoursText(r)}${r.promo_start || r.promo_end ? `. ${datesText(r)}` : ''}`
          const body = (
            <>
              <span className="sch-name">
                <span className="sch-name-text">
                  {stateAt(r, now) === 'on' && <i className="sch-on" title={t('Shows now')} />}
                  {r.name}
                </span>
                <span className="sch-note">{note}</span>
              </span>
              <span className="sch-track" aria-hidden="true">
                {spans.map((s) => (
                  <i key={s.start} className={`sch-span${r.kind === 'banner' ? ' is-banner' : ''}`} title={view === 'day' ? times([s]) : hoursText(r)} style={{ left: left(s.start), width: `${((s.end - s.start) / (to - from)) * 100}%` }} />
                ))}
                {now >= from && now < to && <i className="sch-now" style={{ left: left(now) }} />}
              </span>
            </>
          )
          return onOpen ? (
            <button key={r.id} type="button" className="sch-row" onClick={() => onOpen(r.id)}>{body}</button>
          ) : (
            <div key={r.id} className="sch-row">{body}</div>
          )
        })}
      </div>
      <p className="sch-legend">
        <span><i className="sch-span" /> {t('Promo slide')}</span>
        <span><i className="sch-span is-banner" /> {t('Banner')}</span>
        <span><i className="sch-now" /> {t('Now, {time}', { time: clockText(now) })}</span>
      </p>
    </div>
  )
}
