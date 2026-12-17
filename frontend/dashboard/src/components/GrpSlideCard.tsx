import { useState } from 'react'
import { CalendarDays, Clock, ImageOff } from 'lucide-react'
import { Badge, type BadgeTone } from './ui'
import { money } from '../format'
import type { Content } from '../types'
import '../styles/grp-detail.css'

// "1 Dec 2026" from a "2026-12-01" date.
function grpDay(iso: string): string {
  const d = new Date(`${iso}T00:00:00`)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })
}

// The offer dates as one line, the way the screen writes them.
function dateLine(c: Content): string {
  if (c.promo_start && c.promo_end) return `${grpDay(c.promo_start)} – ${grpDay(c.promo_end)}`
  if (c.promo_end) return `Until ${grpDay(c.promo_end)}`
  if (c.promo_start) return `From ${grpDay(c.promo_start)}`
  return 'No dates'
}

// Where today falls in the offer dates. Screens show the slide whatever the dates, so this is only a reminder.
// Dates are "YYYY-MM-DD", so plain text comparison orders them.
function grpOfferStatus(c: Content, today: string): { tone: BadgeTone; label: string } {
  if (c.promo_end && c.promo_end < today) return { tone: 'danger', label: 'Offer ended' }
  if (c.promo_start && c.promo_start > today) return { tone: 'warn', label: 'Starts soon' }
  if (c.promo_start || c.promo_end) return { tone: 'ok', label: 'Offer on now' }
  return { tone: 'neutral', label: 'No end date' }
}

// One promo slide as a card: its picture, name, price, how long it shows and its offer dates. A click opens it.
// picture is the screen picture link; it is empty when no screen uses the group yet.
export default function GrpSlideCard({ content: c, picture, seconds, today, onOpen }: { content: Content; picture: string; seconds: number; today: string; onOpen: () => void }) {
  const [broken, setBroken] = useState(false)
  const status = grpOfferStatus(c, today)
  const hasOld = Number(c.old_price) > 0
  return (
    <button type="button" className="grp-slide" onClick={onOpen} aria-label={`Edit promo slide ${c.name}`}>
      <span className="grp-slide-thumb">
        {picture && !broken ? (
          <img src={picture} alt="" loading="lazy" onError={() => setBroken(true)} />
        ) : (
          <span className="grp-slide-nopic">
            <ImageOff size={22} aria-hidden="true" />
            <span>{picture ? 'Picture not available' : 'Add a screen to see the picture'}</span>
          </span>
        )}
        {Number(c.discount_percent) > 0 && <span className="grp-slide-off">−{c.discount_percent}%</span>}
        <span className="grp-slide-status" title="The dates show on the slide. Screens keep showing it until you delete it.">
          <Badge tone={status.tone}>{status.label}</Badge>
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
            <Clock size={14} aria-hidden="true" /> {seconds} seconds on screen
          </span>
          <span>
            <CalendarDays size={14} aria-hidden="true" /> {dateLine(c)}
          </span>
        </span>
      </span>
    </button>
  )
}
