import { describe, expect, it } from 'vitest'
import { DAY, spansOf, stateAt, wall, type Scheduled } from './schedule'

const c = (over: Partial<Scheduled>): Scheduled => ({ promo_start: null, promo_end: null, show_days: 'all', show_from: '00:00', show_until: '24:00', ...over })
const mon = wall('2026-12-21T00:00') // a Monday
const text = (over: Partial<Scheduled>, days = 1) =>
  spansOf(c(over), mon, mon + days * DAY).map((s) => [s.start, s.end].map((at) => new Date(at).toISOString().slice(8, 16)).join(' '))

describe('spansOf', () => {
  it('joins full days into one span', () => expect(text({}, 3)).toEqual(['21T00:00 24T00:00']))
  it('keeps the hours to the minute', () => expect(text({ show_from: '09:05', show_until: '17:37' }, 2)).toEqual(['21T09:05 21T17:37', '22T09:05 22T17:37']))
  it('leaves out days that are not picked', () => expect(text({ show_days: 'tue' }, 7)).toEqual(['22T00:00 23T00:00']))
  it('cuts at the first and last date and time', () =>
    expect(text({ promo_start: '2026-12-21T10:20', promo_end: '2026-12-22T08:15' }, 3)).toEqual(['21T10:20 22T08:15']))
  it('keeps the whole last day when the end has no time', () => expect(text({ promo_end: '2026-12-21T00:00' }, 3)).toEqual(['21T00:00 22T00:00']))
  it('runs past midnight into the next day', () =>
    expect(text({ show_days: 'mon', show_from: '22:10', show_until: '02:05' }, 7)).toEqual(['21T22:10 22T02:05']))
  it('shows the night of the day before, and stops at the end of the period', () =>
    expect(text({ show_from: '22:00', show_until: '02:00' })).toEqual(['21T00:00 21T02:00', '21T22:00 22T00:00']))
})

describe('stateAt', () => {
  const at = (iso: string, over: Partial<Scheduled>) => stateAt(c(over), wall(iso))
  it('follows the minute', () => {
    expect(at('2026-12-21T09:29', { promo_start: '2026-12-21T09:30' })).toBe('soon')
    expect(at('2026-12-21T09:30', { promo_start: '2026-12-21T09:30' })).toBe('on')
    expect(at('2026-12-21T17:59', { promo_end: '2026-12-21T18:00' })).toBe('on')
    expect(at('2026-12-21T18:00', { promo_end: '2026-12-21T18:00' })).toBe('ended')
    expect(at('2026-12-21T08:00', { show_from: '09:00' })).toBe('off')
    expect(at('2026-12-21T08:00', { show_days: 'tue' })).toBe('off')
    expect(at('2026-12-22T01:59', { show_days: 'mon', show_from: '22:00', show_until: '02:00' })).toBe('on')
    expect(at('2026-12-21T01:00', { show_days: 'mon', show_from: '22:00', show_until: '02:00' })).toBe('off')
  })
})
