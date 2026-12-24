import { LoadMessage } from './LoadMessage'
import { Panel } from './Panel'
import { useLoad } from '../data/useLoad'
import { DetailList } from '../kit'
import { lang, t } from '../i18n'
import '../styles/qr-scans.css'

type Scans = {
  total: number
  days: { day: string; scans: number }[]
  hours: number[]
  phones: { android: number; iphone: number; other: number }
  screens: { id: number; name: string; scans: number }[]
}

const shortDay = (day: string) => new Date(day + 'T00:00:00Z').toLocaleDateString(lang() === 'id' ? 'id-ID' : 'en-GB', { day: 'numeric', month: 'short', timeZone: 'UTC' })
const num = (n: number) => n.toLocaleString(lang() === 'id' ? 'id-ID' : 'en-US')
const hourName = (h: number) => `${String(h).padStart(2, '0')}.00`

// How often the QR code of a group was scanned in the last 30 days: by day, by hour, by screen and by phone.
// The code is a short link of TAMPILNO that counts the scan and opens the group's own link. When the group shows no QR
// code and nothing was scanned, there is no card.
export default function QrScans({ groupId, on }: { groupId: string; on: boolean }) {
  const scans = useLoad<Scans>(`/admin/groups/${groupId}/qr-scans`)
  const s = scans.data
  if (!on && !s?.total) return null
  return (
    <Panel title={t('QR scans')} subtitle={t('The last 30 days. A person who scans twice counts twice.')}>
      {!s && <LoadMessage state={scans} failText={t('Could not load the QR scans.')} />}
      {s && s.total === 0 && <p className="ui3-muted">{t('No scans yet. They show here after someone scans the QR code on a screen.')}</p>}
      {s && s.total > 0 && (
        <div className="qrs">
          <p className="qrs-total">
            <strong>{num(s.total)}</strong> {t('scans in 30 days, {n} today', { n: s.days[s.days.length - 1].scans })}
          </p>
          <Bars title={t('Scans by day')} bars={s.days.map((d) => ({ name: shortDay(d.day), n: d.scans }))} every={7} />
          <Bars title={t('Scans by hour of the day')} bars={s.hours.map((n, h) => ({ name: hourName(h), n }))} every={6} />
          <div>
            <h3>{t('Scans by screen')}</h3>
            <DetailList look="rows" items={[...s.screens].sort((a, b) => b.scans - a.scans).map((x) => ({ key: String(x.id), label: x.name || t('Deleted screen'), value: num(x.scans), strong: true }))} />
          </div>
          <div>
            <h3>{t('Scans by phone')}</h3>
            <DetailList
              look="rows"
              items={[
                { key: 'android', label: 'Android', value: num(s.phones.android), strong: true },
                { key: 'iphone', label: 'iPhone', value: num(s.phones.iphone), strong: true },
                { key: 'other', label: t('Other device'), value: num(s.phones.other), strong: true },
              ]}
            />
          </div>
        </div>
      )}
    </Panel>
  )
}

// One row of bars from zero. Each bar tells its name and number on hover, on focus by keyboard, and to a screen reader.
// Only the highest bar has its number written above it; a name stands under every `every`th bar.
function Bars({ title, bars, every }: { title: string; bars: { name: string; n: number }[]; every: number }) {
  const max = Math.max(1, ...bars.map((b) => b.n))
  const top = bars.findIndex((b) => b.n === max)
  return (
    <div>
      <h3>{title}</h3>
      <ol className="qrs-bars">
        {bars.map((b, i) => (
          <li key={b.name} tabIndex={0} aria-label={`${b.name}: ${b.n}`} className={i < bars.length / 2 ? undefined : 'is-right'}>
            <i style={{ height: `${(b.n / max) * 100}%` }}>{i === top && <b>{b.n}</b>}</i>
            <span className="qrs-tip" aria-hidden="true">
              {b.name}: <strong>{b.n}</strong>
            </span>
            {i % every === 0 && i < bars.length - 3 && ( // a name at the far right would not fit
              <small className="qrs-name" aria-hidden="true">
                {b.name}
              </small>
            )}
          </li>
        ))}
      </ol>
    </div>
  )
}
