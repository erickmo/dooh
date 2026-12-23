import { useEffect, useState, type FormEvent } from 'react'
import { api, errorText } from '../api'
import { LoadMessage } from '../components/LoadMessage'
import { Panel } from '../components/Panel'
import Pick from '../components/Pick'
import { setDisplayZone } from '../format'
import { useLoad } from '../data/useLoad'
import { zoneNames } from '../data/zones'
import { Button, FormField, PageHeader } from '../kit'
import { lang, t } from '../i18n'
import '../styles/time-zone.css'

export type TimeZoneSettings = { time_zone: string }

const INDONESIA = [
  { zone: 'Asia/Jakarta', short: 'WIB', where: t('Java, Sumatra, West and Central Kalimantan') },
  { zone: 'Asia/Makassar', short: 'WITA', where: t('Bali, Sulawesi, Nusa Tenggara, East Kalimantan') },
  { zone: 'Asia/Jayapura', short: 'WIT', where: t('Maluku and Papua') },
]

function clock(zone: string, now: Date, full = false): string {
  try {
    return now.toLocaleString(lang() === 'id' ? 'id-ID' : 'en-GB', { timeZone: zone, ...(full ? { dateStyle: 'full' } : { hour: '2-digit', minute: '2-digit' }) })
  } catch {
    return '—' // a zone this browser does not know
  }
}

// The client's own time zone. Once saved, every time on this dashboard shows in it, and slides start and stop by it.
// The three Indonesian zones are cards with the time there now; any other zone is in the list below them.
export default function TimeZone() {
  const current = useLoad<TimeZoneSettings>('/admin/time-zone')
  const [zone, setZone] = useState('')
  const [now, setNow] = useState(() => new Date())
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    if (current.data) setZone(current.data.time_zone)
  }, [current.data])
  useEffect(() => {
    const timer = window.setInterval(() => setNow(new Date()), 10_000)
    return () => window.clearInterval(timer)
  }, [])

  const names = zoneNames()
  const options = (zone && !names.includes(zone) ? [zone, ...names] : names).map((z) => ({ value: z, label: z.replaceAll('_', ' ') }))
  const pick = (z: string) => {
    setZone(z)
    setSaved(false)
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(undefined)
    setSaved(false)
    try {
      const v = await api<TimeZoneSettings>('PUT', '/admin/time-zone', { time_zone: zone })
      setDisplayZone(v.time_zone)
      setSaved(true)
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="ui3-page">
      <PageHeader title={t('Time zone')} subtitle={t('Your slides start and stop by this zone, and every time on this dashboard shows in it.')} />
      <Panel className="tz-panel">
        {!current.data ? (
          <LoadMessage state={current} failText={t('Could not load your time zone.')} />
        ) : (
          <form onSubmit={onSubmit} noValidate className="tz">
            <div className="tz-now">
              <span>{t('Time in your zone now')}</span>
              <strong>{clock(zone, now)}</strong>
              <span>
                {clock(zone, now, true)} · {zone.replaceAll('_', ' ')}
              </span>
            </div>
            <fieldset className="tz-cards">
              <legend>{t('Indonesia')}</legend>
              {INDONESIA.map((z) => (
                <label key={z.zone} className="tz-card">
                  <input type="radio" name="tz" value={z.zone} checked={zone === z.zone} onChange={() => pick(z.zone)} />
                  <span className="tz-card-top">
                    <strong>{z.short}</strong>
                    <span>{clock(z.zone, now)}</span>
                  </span>
                  <span className="tz-card-where">{z.where}</span>
                </label>
              ))}
            </fieldset>
            <FormField id="tz-zone" label={t('Or another zone')} help={t('Type the name of a big city near you.')} error={error}>
              <Pick id="tz-zone" label={t('Or another zone')} options={options} value={zone} onChange={pick} />
            </FormField>
            <div className="tz-end">
              <Button type="submit" busy={busy} disabled={zone === current.data.time_zone && !saved}>
                {t('Save time zone')}
              </Button>
              {saved && <p role="status" className="text-emerald-700">{t('Saved. Times now show in this zone.')}</p>}
            </div>
          </form>
        )}
      </Panel>
    </div>
  )
}
