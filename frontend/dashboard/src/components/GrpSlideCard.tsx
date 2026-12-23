import { useState, type DragEvent } from 'react'
import { CalendarDays, Clock, ImageOff, Monitor } from 'lucide-react'
import { money } from '../format'
import type { Content } from '../types'
import { BnScreenPreview } from './BnBannerFields'
import { bnPlaceText, bnZoneShort, youtubePicture } from './BnBanner'
import '../styles/grp-detail.css'
import { lang, t } from '../i18n'

// "1 Dec 2026 WIB" from "2026-12-01T10:00", or "1 Dec 2026, 10:00 WIB" when the screen shows the time too.
function grpDay(iso: string, withTime: boolean, zone: string): string {
  const [date, time] = iso.split('T')
  const d = new Date(`${date}T00:00:00`)
  if (Number.isNaN(d.getTime())) return iso
  const day = d.toLocaleDateString(lang() === 'id' ? 'id-ID' : 'en-GB', { day: 'numeric', month: 'short', year: 'numeric' })
  return `${withTime && time ? `${day}, ${time.slice(0, 5)}` : day} ${zone}`
}

// The offer dates as one line, the way the screen writes them, with the time zone (the screen leaves the zone out).
function dateLine(c: Content): string {
  const day = (iso: string) => grpDay(iso, c.show_time, bnZoneShort(c.time_zone))
  if (c.promo_start && c.promo_end) return `${day(c.promo_start)} – ${day(c.promo_end)}`
  if (c.promo_end) return t('Until {date}', { date: day(c.promo_end) })
  if (c.promo_start) return t('From {date}', { date: day(c.promo_start) })
  return t('No dates')
}

// Where today falls in the offer dates. Screens show the slide whatever the dates, so this is only a reminder.
// Only the day part is compared (the "YYYY-MM-DD" before any time), so an offer is on until its last day is over.
function grpOfferStatus(c: Content, today: string): { tone: 'danger' | 'warning' | 'success' | 'neutral'; label: string } {
  if (c.promo_end && c.promo_end.slice(0, 10) < today) return { tone: 'danger', label: t('Offer ended') }
  if (c.promo_start && c.promo_start.slice(0, 10) > today) return { tone: 'warning', label: t('Starts soon') }
  if (c.promo_start || c.promo_end) return { tone: 'success', label: t('Offer on now') }
  return { tone: 'neutral', label: t('No end date') }
}

// One promo slide as a card: its picture, name, price, how long it shows and its offer dates. A click opens it.
// picture is the screen picture link; it is empty when no screen uses the group yet.
// Drag: the group page passes the drag handlers, so a card can be dropped on a section.
export default function GrpSlideCard({
  content: c,
  picture,
  seconds,
  today,
  onOpen,
  dragging = false,
  onDragStart,
  onDragEnd,
}: {
  content: Content
  picture: string
  seconds: number
  today: string
  onOpen: () => void
  dragging?: boolean
  onDragStart: (e: DragEvent<HTMLButtonElement>) => void
  onDragEnd: () => void
}) {
  const [broken, setBroken] = useState(false)
  const drag = { draggable: true, className: `grp-slide${dragging ? ' is-dragging' : ''}`, onDragStart, onDragEnd, onClick: onOpen }
  if (c.kind === 'banner') {
    return (
      <button type="button" {...drag} aria-label={t('Edit banner {name}', { name: c.name || t('Banner') })}>
        <span className="grp-slide-thumb">
          <BnScreenPreview label={c.name} caption={c.caption} format={c.banner_format} position={c.banner_position} media={c.youtube_id ? youtubePicture(c.youtube_id) : c.has_picture ? picture : undefined} video={c.video && !c.youtube_id} compact />
        </span>
        <span className="grp-slide-body">
          <span className="ui3-badge ui3-badge--neutral grp-slide-kind">{t('Banner')}</span>
          <span className="grp-slide-name">{c.name || t('No label')}</span>
          <span className={`grp-slide-title${c.caption ? '' : ' grp-slide-empty'}`}>{c.caption || t('No caption')}</span>
          <span className="grp-slide-meta">
            <span>
              <Clock size={14} aria-hidden="true" /> {t('{n} seconds on screen', { n: seconds })}
            </span>
            <span>
              <Monitor size={14} aria-hidden="true" /> {bnPlaceText(c.banner_format, c.banner_position)}
            </span>
          </span>
        </span>
      </button>
    )
  }
  const status = grpOfferStatus(c, today)
  const hasOld = Number(c.old_price) > 0
  return (
    <button type="button" {...drag} aria-label={t('Edit promo slide {name}', { name: c.name })}>
      <span className="grp-slide-thumb">
        {picture && !broken ? (
          c.video ? (
            // a video shows its first frame here; it does not play in the list
            <video src={`${picture}#t=0.1`} muted playsInline preload="metadata" onError={() => setBroken(true)} />
          ) : (
            <img src={picture} alt="" loading="lazy" onError={() => setBroken(true)} />
          )
        ) : (
          <span className="grp-slide-nopic">
            <ImageOff size={22} aria-hidden="true" />
            <span>{picture ? t('Picture not available') : t('Add a screen to see the picture')}</span>
          </span>
        )}
        {Number(c.discount_percent) > 0 && <span className="grp-slide-off">−{c.discount_percent}%</span>}
        <span className="grp-slide-status" title={t('The dates show on the slide. Screens keep showing it until you delete it.')}>
          <span className={`ui3-badge ui3-badge--${status.tone}`}>{status.label}</span>
        </span>
      </span>
      <span className="grp-slide-body">
        <span className="grp-slide-name">{c.name}</span>
        {c.promo_title && <span className="grp-slide-title">{c.promo_title}</span>}
        {(Number(c.price) > 0 || hasOld) && (
          <span className="grp-slide-price">
            <strong>{money(c.price, c.currency)}</strong>
            {hasOld && <s>{money(c.old_price, c.currency)}</s>}
          </span>
        )}
        <span className="grp-slide-meta">
          <span>
            <Clock size={14} aria-hidden="true" /> {t('{n} seconds on screen', { n: seconds })}
          </span>
          <span>
            <CalendarDays size={14} aria-hidden="true" /> {dateLine(c)}
          </span>
        </span>
      </span>
    </button>
  )
}
