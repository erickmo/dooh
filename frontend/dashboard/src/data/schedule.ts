import type { Content } from '../types'

// When a slide or banner shows, worked out the same way as the server (store.ShowsAt): inside its first and last date
// and time, on its days, between its hours. A start is included and an end is not.
// All moments here are clock times in the client's zone, kept as if they were UTC, in milliseconds.
export type Scheduled = Pick<Content, 'promo_start' | 'promo_end' | 'show_days' | 'show_from' | 'show_until'>
export type Span = { start: number; end: number }

const MINUTE = 60_000
export const DAY = 1440 * MINUTE

// The days of the week, in the order the server reads them (Monday first).
export const DAY_KEYS = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'] as const

// The days picked from the "all" or "mon,tue,..." text the server sends.
export function daysPicked(text: string): Set<string> {
  return text === '' || text === 'all' ? new Set<string>(DAY_KEYS) : new Set(text.split(','))
}

export const wall = (iso: string) => Date.parse(iso.slice(0, 16) + 'Z')
export const dayStart = (at: number) => Math.floor(at / DAY) * DAY

const minutes = (clock: string) => Number(clock.slice(0, 2)) * 60 + Number(clock.slice(3, 5))
const startsAt = (c: Scheduled) => (c.promo_start ? wall(c.promo_start) : -Infinity)
// an end at 00:00 is an end with only a date: that whole day still counts
const endsAt = (c: Scheduled) => (c.promo_end ? wall(c.promo_end) + (c.promo_end.slice(11, 16) === '00:00' ? DAY : 0) : Infinity)

// The times it shows from one midnight to another. A time that runs on past midnight is one span.
export function spansOf(c: Scheduled, from: number, to: number): Span[] {
  const picked = daysPicked(c.show_days)
  const out: Span[] = []
  for (let day = from; day < to; day += DAY) {
    if (!picked.has(DAY_KEYS[(new Date(day).getUTCDay() + 6) % 7])) continue
    const start = Math.max(day + minutes(c.show_from) * MINUTE, startsAt(c))
    const end = Math.min(day + minutes(c.show_until) * MINUTE, endsAt(c))
    if (start >= end) continue
    const last = out.at(-1)
    if (last?.end === start) last.end = end
    else out.push({ start, end })
  }
  return out
}

// on: it shows at this minute. off: its dates are running, but not on this day or at this hour.
export type ScheduleState = 'ended' | 'soon' | 'on' | 'off'

export function stateAt(c: Scheduled, now: number): ScheduleState {
  if (now >= endsAt(c)) return 'ended'
  if (now < startsAt(c)) return 'soon'
  const day = dayStart(now)
  return spansOf(c, day, day + DAY).some((s) => now >= s.start && now < s.end) ? 'on' : 'off'
}
