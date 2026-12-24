import { LoadMessage } from './LoadMessage'
import { Panel } from './Panel'
import { useLoad } from '../data/useLoad'
import { dayName, duration } from '../format'
import { t } from '../i18n'
import '../styles/shown.css'

type Online = { since: string | null; days: { day: string; minutes: number; spans: [number, number][] }[] }

const clock = (m: number) => `${String(Math.floor(m / 60)).padStart(2, '0')}.${String(m % 60).padStart(2, '0')}`

// When one screen was connected in the last 14 days: a line for each day, from midnight to midnight, filled where it was connected.
export default function OnTime({ screenId }: { screenId: number }) {
  const online = useLoad<Online>(`/admin/screens/${screenId}/online`)
  const o = online.data
  return (
    <Panel title={t('Connected times')} subtitle={t('The last 14 days. A TV without internet keeps showing its slides, but counts as not connected here.')}>
      {!o && <LoadMessage state={online} failText={t('Could not load the connected times.')} />}
      {o && !o.since && <p className="ui3-muted">{t('No times yet. They show here after the TV opens its link.')}</p>}
      {o?.since && (
        <table className="ont">
          <thead>
            <tr>
              <td />
              <th scope="col">
                <span className="sr-only">{t('Connected')}</span>
                <span className="ont-hours" aria-hidden="true">
                  {[0, 6, 12, 18, 24].map((h) => (
                    <span key={h}>{clock(h * 60)}</span>
                  ))}
                </span>
              </th>
              <th scope="col" className="ont-sum">
                {t('Total')}
              </th>
            </tr>
          </thead>
          <tbody>
            {o.days.map((d) => (
              <tr key={d.day}>
                <th scope="row">{dayName(d.day, true)}</th>
                <td>
                  <span className="ont-line">
                    {d.spans.map(([a, b]) => (
                      <i key={a} title={`${clock(a)}–${clock(b)}`} style={{ left: `${(a / 1440) * 100}%`, width: `${((b - a) / 1440) * 100}%` }} />
                    ))}
                  </span>
                  <span className="sr-only">{d.spans.map(([a, b]) => `${clock(a)}–${clock(b)}`).join(', ')}</span>
                </td>
                <td className="ont-sum">{d.minutes || d.spans.length ? duration(d.minutes * 60) : '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </Panel>
  )
}
