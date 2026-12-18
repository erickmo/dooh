// Empty values show an em dash, never a blank, null or undefined.
export function dash(value: string | number | null | undefined): string {
  return value === null || value === undefined || value === '' ? '—' : String(value)
}

// "1 screen", "2 screens".
export function count(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`
}

// "IDR 65,000" or "IDR 65,000.5": the currency code, then the amount with commas.
export function money(amount: number, currency: string): string {
  return `${currency} ${Number(amount).toLocaleString('en-US', { maximumFractionDigits: 2 })}`
}

// The zone times show in: the client's own, saved on the Time zone page. Until it is known, the browser's zone.
let displayZone: string | undefined

export function setDisplayZone(zone: string) {
  displayZone = zone
}

// "13 Dec 2026, 09:30" for a list cell, or an em dash when there is no time. Shown in the client's zone.
export function dateTime(value: string | null | undefined): string {
  if (!value) return '—'
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? value : d.toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short', timeZone: displayZone })
}
