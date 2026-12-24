import { useState, type DragEvent } from 'react'
import { CalendarClock, CalendarDays, Clock, ImageOff, Monitor } from 'lucide-react'
import { money } from '../format'
import type { Content } from '../types'
import { BnScreenPreview } from './BnBannerFields'
import { bnPlaceText, youtubePicture } from './BnBanner'
import '../styles/grp-detail.css'
import { t } from '../i18n'
import { stateAt, type ScheduleState } from '../data/schedule'
import { datesText, hoursText } from './schedule'

const STATUS: Record<ScheduleState, { tone: 'danger' | 'warning' | 'success' | 'neutral'; label: string }> = {
  ended: { tone: 'danger', label: t('Offer ended') },
  soon: { tone: 'warning', label: t('Starts soon') },
  on: { tone: 'success', label: t('Shows now') },
  off: { tone: 'neutral', label: t('Not at this hour') },
}

// One promo slide as a card: its picture, name, price, how long it shows and its offer dates. A click opens it.
// picture is the screen picture link; it is empty when no screen uses the group yet.
// Drag: the group page passes the drag handlers, so a card can be dropped on a section.
export default function GrpSlideCard({
  content: c,
  picture,
  seconds,
  now,
  onOpen,
  dragging = false,
  onDragStart,
  onDragEnd,
}: {
  content: Content
  picture: string
  seconds: number
  now: number // this minute on the client's clock (see data/schedule.ts)
  onOpen: () => void
  dragging?: boolean
  onDragStart: (e: DragEvent<HTMLButtonElement>) => void
  onDragEnd: () => void
}) {
  const [broken, setBroken] = useState(false)
  const drag = { draggable: true, className: `grp-slide${dragging ? ' is-dragging' : ''}`, onDragStart, onDragEnd, onClick: onOpen }
  const status = STATUS[stateAt(c, now)]
  const badge = (
    <span className="grp-slide-status">
      <span className={`ui3-badge ui3-badge--${status.tone}`}>{status.label}</span>
    </span>
  )
  const when = (
    <>
      <span>
        <CalendarDays size={14} aria-hidden="true" /> {datesText(c)}
      </span>
      <span>
        <CalendarClock size={14} aria-hidden="true" /> {hoursText(c)}
      </span>
    </>
  )
  if (c.kind === 'banner') {
    return (
      <button type="button" {...drag} aria-label={t('Edit banner {name}', { name: c.name || t('Banner') })}>
        <span className="grp-slide-thumb">
          <BnScreenPreview label={c.name} caption={c.caption} format={c.banner_format} position={c.banner_position} media={c.youtube_id ? youtubePicture(c.youtube_id) : c.has_picture ? picture : undefined} video={c.video && !c.youtube_id} compact />
          {badge}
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
            {when}
          </span>
        </span>
      </button>
    )
  }
  // a slide with only a YouTube link shows the video's own still picture
  const still = c.has_picture ? picture : c.youtube_id ? youtubePicture(c.youtube_id) : picture
  const hasOld = Number(c.old_price) > 0
  return (
    <button type="button" {...drag} aria-label={t('Edit promo slide {name}', { name: c.name })}>
      <span className="grp-slide-thumb">
        {still && !broken ? (
          c.video ? (
            // a video shows its first frame here; it does not play in the list
            <video src={`${picture}#t=0.1`} muted playsInline preload="metadata" onError={() => setBroken(true)} />
          ) : (
            <img src={still} alt="" loading="lazy" onError={() => setBroken(true)} />
          )
        ) : (
          <span className="grp-slide-nopic">
            <ImageOff size={22} aria-hidden="true" />
            <span>{still ? t('Picture not available') : t('Add a screen to see the picture')}</span>
          </span>
        )}
        {Number(c.discount_percent) > 0 && <span className="grp-slide-off">−{c.discount_percent}%</span>}
        {badge}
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
          {when}
        </span>
      </span>
    </button>
  )
}
