import { useEffect, useState, type FormEvent } from 'react'
import { api, errorText } from '../api'
import { Panel } from '../components/Panel'
import { LoadMessage } from '../components/LoadMessage'
import { setDisplayZone } from '../format'
import { useLoad } from '../data/useLoad'
import { zoneNames } from '../data/zones'
import { Button, FormField, PageHeader } from '../kit'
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
    <div className="ui3-page">
      <PageHeader title={t('Time zone')} subtitle={t('Every time on this dashboard shows in this zone.')} />
      <Panel className="max-w-xl">
        {!current.data ? (
          <LoadMessage state={current} failText={t('Could not load your time zone.')} />
        ) : (
          <form onSubmit={onSubmit} noValidate className="ui3-stack">
            <FormField id="tz-zone" label={t('Your time zone')} help={t('Pick the city nearest to you. Indonesia: Asia/Jakarta (WIB), Asia/Makassar (WITA), Asia/Jayapura (WIT).')} error={error}>
              <select
                id="tz-zone"
                className="ui3-input"
                value={zone}
                onChange={(e) => {
                  setZone(e.target.value)
                  setSaved(false)
                }}
              >
                {options.map((z) => (
                  <option key={z} value={z}>
                    {z}
                  </option>
                ))}
              </select>
            </FormField>
            {saved && <p role="status" className="text-sm text-emerald-700">{t('Saved. Times now show in this zone.')}</p>}
            <div>
              <Button type="submit" busy={busy}>
                {t('Save time zone')}
              </Button>
            </div>
          </form>
        )}
      </Panel>
    </div>
  )
}
