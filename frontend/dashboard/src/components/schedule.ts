import { DAY, DAY_KEYS, daysPicked, wall, type Scheduled } from '../data/schedule'
import { lang, t } from '../i18n'

// Words for when a slide or banner shows, shared by the form, the cards and the timeline.
export const DAY_LABELS: Record<(typeof DAY_KEYS)[number], string> = {
  mon: t('Mon'),
  tue: t('Tue'),
  wed: t('Wed'),
  thu: t('Thu'),
  fri: t('Fri'),
  sat: t('Sat'),
  sun: t('Sun'),
}

// "Thu, 24 Dec" for a moment on the client's clock
export function dayText(at: number, options: Intl.DateTimeFormatOptions = { weekday: 'short', day: 'numeric', month: 'short' }): string {
  return new Date(at).toLocaleDateString(lang() === 'id' ? 'id-ID' : 'en-GB', { ...options, timeZone: 'UTC' })
}

// "17:30"; the end of a day is 24:00
export const clockText = (at: number, asEnd = false) => (asEnd && at % DAY === 0 ? '24:00' : new Date(at).toISOString().slice(11, 16))

// "1 Dec 2026, 09:30", or only the day when it has no time (00:00)
export function momentText(iso: string): string {
  const day = dayText(wall(iso), { day: 'numeric', month: 'short', year: 'numeric' })
  const time = iso.slice(11, 16)
  return time && time !== '00:00' ? `${day}, ${time}` : day
}

export function datesText(c: Scheduled): string {
  if (c.promo_start && c.promo_end) return `${momentText(c.promo_start)} – ${momentText(c.promo_end)}`
  if (c.promo_end) return t('Until {date}', { date: momentText(c.promo_end) })
  if (c.promo_start) return t('From {date}', { date: momentText(c.promo_start) })
  return t('No dates')
}

// "Every day, all day" or "Mon, Tue, 09:00 – 17:00"
export function hoursText(c: Scheduled): string {
  const picked = daysPicked(c.show_days)
  const days = picked.size === DAY_KEYS.length ? t('Every day') : DAY_KEYS.filter((d) => picked.has(d)).map((d) => DAY_LABELS[d]).join(', ')
  if (c.show_from === '00:00' && c.show_until === '24:00') return `${days}, ${t('all day')}`
  const until = c.show_until < c.show_from && c.show_until !== '00:00' ? t('{time} the next day', { time: c.show_until }) : c.show_until
  return `${days}, ${c.show_from} – ${until}`
}
