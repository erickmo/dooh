import { useEffect, useState, type FormEvent } from 'react'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { Card, Field, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { setDisplayZone } from '../format'
import { useLoad } from '../data/useLoad'
import { zoneNames } from '../data/zones'
import { t } from '../i18n'

export type TimeZoneSettings = { time_zone: string }


// The client's own time zone. Once saved, every time on this dashboard shows in it.
export default function TimeZone() {
  const current = useLoad<TimeZoneSettings>('/admin/time-zone')
  const [zone, setZone] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    if (current.data) setZone(current.data.time_zone)
  }, [current.data])

  const names = zoneNames()
  const options = zone && !names.includes(zone) ? [zone, ...names] : names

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
    <>
      <Breadcrumbs items={[{ label: t('Time zone') }]} />
      <PageHeader title={t('Time zone')} subtitle={t('Every time on this dashboard shows in this zone.')} />
      <Card>
        {!current.data ? (
          <LoadMessage state={current} failText={t('Could not load your time zone.')} />
        ) : (
          <form onSubmit={onSubmit} noValidate>
            <Field label={t('Your time zone')} hint={t('Pick the city nearest to you. Indonesia: Asia/Jakarta (WIB), Asia/Makassar (WITA), Asia/Jayapura (WIT).')}>
              <select className="ctl" value={zone} onChange={(e) => { setZone(e.target.value); setSaved(false) }}>
                {options.map((z) => (
                  <option key={z} value={z}>
                    {z}
                  </option>
                ))}
              </select>
            </Field>
            {error && <p className="error" role="alert">{error}</p>}
            {saved && <p className="saved-note" role="status">{t('Saved. Times now show in this zone.')}</p>}
            <div className="dialog-actions">
              <button type="submit" className="btn-primary" disabled={busy}>
                {t('Save time zone')}
              </button>
            </div>
          </form>
        )}
      </Card>
    </>
  )
}
