// Empty values show an em dash, never a blank, null or undefined.
export function dash(value: string | number | null | undefined): string {
  return value === null || value === undefined || value === '' ? '—' : String(value)
}

// "1 screen", "2 screens".
export function count(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`
}

// An amount in rupiah, the Indonesian way: Rp 1.500.000. The space does not break, so an amount stays on one line.
export function rupiah(n: number): string {
  return `${n < 0 ? '-' : ''}Rp\u00a0${Math.abs(n).toLocaleString('id-ID')}`
}

// A date from the server in the reader's own format. A value that is not a date shows a dash.
export function when(value: string | null | undefined): string {
  const d = new Date(value ?? '')
  return Number.isNaN(d.getTime()) ? '—' : d.toLocaleString()
}

// Only the day: 23 Dec 2026.
export function dayOf(value: string | null | undefined): string {
  const d = new Date(value ?? '')
  return Number.isNaN(d.getTime()) ? '—' : d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })
}

// A month key from the server, 2026-12, as Dec 2026.
export function monthOf(key: string): string {
  return new Date(`${key}-01T00:00:00`).toLocaleDateString('en-GB', { month: 'short', year: 'numeric' })
}
