import { lang, t } from './i18n'

// Empty values show an em dash, never a blank, null or undefined.
export function dash(value: string | number | null | undefined): string {
  return value === null || value === undefined || value === '' ? '—' : String(value)
}

// "1 screen", "2 screens". The two words are English keys: t() gives the Indonesian word (Indonesian has no plural).
export function count(n: number, one: string, many: string): string {
  return `${n} ${t(n === 1 ? one : many)}`
}

// "IDR 65,000" or "IDR 65,000.5": the currency code, then the amount with commas.
export function money(amount: number, currency: string): string {
  return `${currency} ${Number(amount).toLocaleString(lang() === 'id' ? 'id-ID' : 'en-US', { maximumFractionDigits: 2 })}`
}

const locale = () => (lang() === 'id' ? 'id-ID' : 'en-GB')

// "1.234" in Indonesian, "1,234" in English.
export const num = (n: number) => n.toLocaleString(locale())

// Bytes as MB with at most two decimals: 0.42, 1, 10.5.
export const megabytes = (bytes: number) => (bytes / (1024 * 1024)).toFixed(2).replace(/\.?0+$/, '')

// "24 Dec" for a day as "2026-12-24"; with the weekday, "Thu, 24 Dec".
export const dayName = (day: string, weekday = false) =>
  new Date(day + 'T00:00:00Z').toLocaleDateString(locale(), { weekday: weekday ? 'short' : undefined, day: 'numeric', month: 'short', timeZone: 'UTC' })

// "December 2026" for a month as "2026-12".
export const monthName = (month: string) => new Date(month + '-01T00:00:00Z').toLocaleDateString(locale(), { month: 'long', year: 'numeric', timeZone: 'UTC' })

// "3 h 20 min", "20 min", or "45 s" under a minute.
export function duration(seconds: number): string {
  if (seconds < 60) return t('{n} s', { n: seconds })
  const all = Math.floor(seconds / 60)
  const min = t('{n} min', { n: all % 60 })
  return all < 60 ? min : `${t('{n} h', { n: num(Math.floor(all / 60)) })} ${min}`
}

// The zone times show in: the client's own, saved on the Time zone page. Until it is known, the browser's zone.
let displayZone: string | undefined

// A zone name the browser does not know would make every date fail to format, so it is ignored
// and the browser's own zone is used instead.
export function setDisplayZone(zone: string | undefined) {
  displayZone = zone && browserKnowsZone(zone) ? zone : undefined
}

function browserKnowsZone(zone: string): boolean {
  try {
    Intl.DateTimeFormat('en-GB', { timeZone: zone }).resolvedOptions()
    return true
  } catch {
    return false
  }
}

// "13 Dec 2026, 09:30" for a list cell, or an em dash when there is no time. Shown in the client's zone.
export function dateTime(value: string | null | undefined): string {
  if (!value) return '—'
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? value : d.toLocaleString(lang() === 'id' ? 'id-ID' : 'en-GB', { dateStyle: 'medium', timeStyle: 'short', timeZone: displayZone })
}

// This minute on the client's clock, kept as if it were UTC (see data/schedule.ts).
export function zoneNow(): number {
  return Date.parse(new Date().toLocaleString('sv-SE', { timeZone: displayZone }).replace(' ', 'T') + 'Z')
}

const ZONE_NAMES: Record<string, string> = { 'Asia/Jakarta': 'WIB', 'Asia/Makassar': 'WITA', 'Asia/Jayapura': 'WIT' }

// "WIB", or the zone's own name such as Asia/Singapore.
export function zoneName(): string {
  const zone = displayZone ?? Intl.DateTimeFormat().resolvedOptions().timeZone
  return ZONE_NAMES[zone] ?? zone.replaceAll('_', ' ')
}
