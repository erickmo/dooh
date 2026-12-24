import { useEffect, useMemo, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { CalendarDays, ImageIcon, LayoutGrid, Megaphone, Monitor, ShoppingBag, Play, Tag, Type } from 'lucide-react'
import FileDropzone from '../components/FileDropzone'
import CdDateTimeField from '../components/CdDateTimeField'
import Switch from '../components/Switch'
import Pick from '../components/Pick'
import BnBannerFields from '../components/BnBannerFields'
import { bnFreePlace, bnOverlap, bnPlaceText, youtubeIdOf, youtubePicture } from '../components/BnBanner'
import { DAY_LABELS } from '../components/schedule'
import ScheduleTimeline from '../components/ScheduleTimeline'
import { DAY_KEYS, daysPicked, type Scheduled } from '../data/schedule'
import { zoneName } from '../format'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import type { BannerFormat, BannerPosition, Content, ContentKind, Section, Screen } from '../types'
import { Button, Dialog, FormField, GuardedButton, NumberInput, TextInput } from '../kit'
import '../styles/bn-banner.css'
import { t } from '../i18n'

// The picture limit and types match the server: JPEG, PNG or WebP, 5 MB or less. The server checks the file again.
const MAX_PICTURE = 5 * 1024 * 1024
const PICTURE_TYPES = ['image/jpeg', 'image/png', 'image/webp']
// A slide or a banner may also hold a video: MP4 or WebM, 90 MB or less. The server checks it again.
const MAX_VIDEO = 90 * 1024 * 1024
const VIDEO_TYPES = ['video/mp4', 'video/webm']

// Where the picture or video comes from. Text only is for a banner.
type Source = 'file' | 'youtube' | 'text'

export type BannerPlace = { banner_format: BannerFormat; banner_position: BannerPosition }

type Draft = {
  kind: ContentKind
  section_id: string // "0" for no section
  name: string
  promo_title: string
  price: string
  old_price: string
  currency: string
  promo_start: string
  promo_end: string
  discount_percent: string
  show_time: boolean
  show_days: string // "all", or the days picked: mon,tue,...
  show_from: string // HH:MM; "" means the start of the day
  show_until: string // HH:MM; "" means until midnight
  caption: string
  banner_format: BannerFormat
  banner_position: BannerPosition
  source: Source
  youtube_url: string
}

// The text the server reads: "all" when every day is picked, otherwise the picked days in order.
function daysText(picked: Set<string>): string {
  return DAY_KEYS.every((d) => picked.has(d)) ? 'all' : DAY_KEYS.filter((d) => picked.has(d)).join(',')
}

// A new slide starts as an empty promo, in IDR and in no section; a banner starts as a strip at the bottom.
// With a place, it starts as a banner in that place.
// An edit starts from the saved values.
function startDraft(c: Content | undefined, place: BannerPlace | undefined): Draft {
  if (!c) {
    return {
      kind: place ? 'banner' : 'promo',
      section_id: '0',
      name: '',
      promo_title: '',
      price: '',
      old_price: '',
      currency: 'IDR',
      promo_start: '',
      promo_end: '',
      discount_percent: '',
      show_time: false,
      show_days: 'all',
      show_from: '',
      show_until: '',
      caption: '',
      banner_format: place?.banner_format ?? 'strip',
      banner_position: place?.banner_position ?? 'bottom',
      source: 'file',
      youtube_url: '',
    }
  }
  return {
    kind: c.kind === 'banner' ? 'banner' : 'promo',
    section_id: String(c.section_id),
    name: c.name,
    promo_title: c.promo_title,
    price: String(c.price),
    old_price: Number(c.old_price) > 0 ? String(c.old_price) : '',
    currency: c.currency,
    promo_start: c.promo_start ?? '',
    promo_end: c.promo_end ?? '',
    discount_percent: Number(c.discount_percent) > 0 ? String(c.discount_percent) : '',
    show_time: Boolean(c.show_time),
    show_days: c.show_days || 'all',
    show_from: c.show_from === '00:00' ? '' : c.show_from,
    show_until: c.show_until === '24:00' ? '' : c.show_until,
    caption: c.caption ?? '',
    banner_format: c.banner_format || 'full',
    banner_position: c.banner_position || 'bottom',
    source: c.youtube_id ? 'youtube' : c.has_picture || c.kind !== 'banner' ? 'file' : 'text',
    youtube_url: c.youtube_id ? 'https://www.youtube.com/watch?v=' + c.youtube_id : '',
  }
}

const KINDS: { value: ContentKind; label: string; sub: string; icon: ReactNode }[] = [
  { value: 'promo', label: t('Product promo'), sub: t('A product with its picture, price and offer days.'), icon: <ShoppingBag size={20} /> },
  { value: 'banner', label: t('Banner'), sub: t('A picture, a video or text over the slides, in the size and place you pick.'), icon: <Megaphone size={20} /> },
]

const SOURCES: { value: Source; label: string; sub: string; icon: ReactNode }[] = [
  { value: 'file', label: t('Upload a file'), sub: t('A picture or a video from your computer.'), icon: <ImageIcon size={20} /> },
  { value: 'youtube', label: 'YouTube', sub: t('A video from a YouTube link.'), icon: <Play size={20} /> },
  { value: 'text', label: t('Text only'), sub: t('The label on a plain colour.'), icon: <Type size={20} /> },
]

// New or edit slide of a group: a product promo or a banner. The kind is picked on create and fixed after that.
// The form is sent in full, so an empty date or price clears the saved one.
// onDelete, when given, offers Delete on an existing slide.
export default function ContentDialog({
  groupId,
  sections,
  content,
  others,
  place,
  onSaved,
  onDelete,
  onClose,
}: {
  groupId: number
  sections: Section[]
  content?: Content
  others: Content[] // the other banners of the group
  place?: BannerPlace // a new banner starts here
  onSaved: (c: Content, next?: BannerPlace) => void // next: the place to fill with another new banner
  onDelete?: () => void
  onClose: () => void
}) {
  const [draft, setDraft] = useState(() => startDraft(content, place))
  const [picture, setPicture] = useState<File>()
  const thenFill = useRef<BannerPlace>(undefined) // set by "Save and fill"
  const [formError, setFormError] = useState<string>()
  const [priceError, setPriceError] = useState<{ key: 'price' | 'old_price'; text: string }>()
  const [busy, setBusy] = useState(false)
  // The admin list has no picture address, so an edit borrows one of the group's screens: /screen/{key}/picture/{id}.
  // The ?v= part changes with each save, so the browser does not show an old cached picture.
  const banner = draft.kind === 'banner'
  const screens = useLoad<Screen[]>(content?.has_picture ? '/admin/screens' : null)
  const screen = content && screens.data?.find((s) => s.group_id === content.group_id)
  const savedPicture = content && screen ? `/screen/${screen.screen_key}/picture/${content.id}?v=${Math.floor(Date.parse(content.updated_at) / 1000)}` : undefined

  // what the banner shows behind its words, for the drawing
  const picked = useMemo(() => (picture ? URL.createObjectURL(picture) : undefined), [picture])
  useEffect(() => () => {
    if (picked) URL.revokeObjectURL(picked)
  }, [picked])
  const source = !banner && draft.source === 'text' ? 'file' : draft.source
  const youtube = source === 'youtube' ? youtubeIdOf(draft.youtube_url) : ''
  const bannerMedia = youtube ? youtubePicture(youtube) : source === 'file' ? (picked ?? (content?.has_picture ? savedPicture : undefined)) : undefined
  const bannerIsVideo = source === 'file' && (picture ? VIDEO_TYPES.includes(picture.type) : !!content?.video)

  // Typing clears the old error, so the message does not stay after the fix.
  const set = <K extends keyof Draft>(key: K, value: Draft[K]) => {
    setDraft((d) => ({ ...d, [key]: value }))
    setFormError(undefined)
    if (key === priceError?.key || key === 'kind') setPriceError(undefined)
  }

  // A price like 65.50 is not guessed: the box marks itself invalid, and the message shows under it.
  const checkPrice = (key: 'price' | 'old_price', box: HTMLInputElement | null) => {
    if (!box?.validationMessage) return true
    setPriceError({ key, text: box.validationMessage })
    return false
  }

  function pickPicture(file: File | undefined) {
    setFormError(undefined)
    const isVideo = VIDEO_TYPES.includes(file?.type ?? '')
    if (!file) {
      setPicture(undefined)
    } else if (!PICTURE_TYPES.includes(file.type) && !isVideo) {
      setFormError(t('The picture must be a JPEG, PNG or WebP image, or an MP4 or WebM video.'))
      setPicture(undefined)
    } else if (isVideo && file.size > MAX_VIDEO) {
      setFormError(t('The video must be {size} or less.', { size: '90 MB' }))
      setPicture(undefined)
    } else if (!isVideo && file.size > MAX_PICTURE) {
      setFormError(t('The picture must be 5 MB or less.'))
      setPicture(undefined)
    } else {
      setPicture(file)
    }
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    const next = thenFill.current
    thenFill.current = undefined
    if (source === 'file' && !picture && !content?.has_picture) {
      setFormError(t('Pick a picture or a video, or choose another source.'))
      return
    }
    if (source === 'youtube' && !draft.youtube_url.trim()) {
      setFormError(t('Paste the YouTube link.'))
      return
    }
    if (source === 'text' && !draft.name.trim()) {
      setFormError(t('Type the label of the banner.'))
      return
    }
    if (draft.promo_start && draft.promo_end && !draft.promo_end.endsWith('T00:00') && draft.promo_end <= draft.promo_start) {
      setFormError(t('The last day and time must be after the first.'))
      return
    }
    if (planned.show_until === planned.show_from) {
      setFormError(t('The start and end time must not be the same.'))
      return
    }
    if (!banner) {
      for (const [key, id] of [['price', 'ct-price'], ['old_price', 'ct-old-price']] as const) {
        const box = document.getElementById(id) as HTMLInputElement | null
        if (!checkPrice(key, box)) {
          box?.focus()
          return
        }
      }
    }
    setBusy(true)
    setFormError(undefined)
    const form = new FormData()
    if (!content) form.set('kind', draft.kind)
    form.set('name', draft.name.trim())
    if (banner) {
      form.set('caption', draft.caption.trim())
      form.set('banner_format', draft.banner_format)
      form.set('banner_position', draft.banner_position)
      if (source === 'text' && content?.has_picture) form.set('remove_picture', 'true')
    } else {
      form.set('section_id', draft.section_id)
      form.set('promo_title', draft.promo_title.trim())
      form.set('price', draft.price.trim())
      form.set('old_price', draft.old_price.trim())
      form.set('currency', draft.currency.trim())
      form.set('show_time', String(draft.show_time))
      form.set('discount_percent', draft.discount_percent.trim())
    }
    form.set('promo_start', draft.promo_start)
    form.set('promo_end', draft.promo_end)
    form.set('show_days', draft.show_days || 'all')
    form.set('show_from', planned.show_from)
    form.set('show_until', planned.show_until)
    form.set('youtube_url', source === 'youtube' ? draft.youtube_url.trim() : '')
    if (source === 'file' && picture) form.set('picture', picture)
    try {
      const saved = content
        ? await api<Content>('PUT', `/admin/contents/${content.id}`, form)
        : await api<Content>('POST', `/admin/groups/${groupId}/contents`, form)
      onSaved(saved, next)
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  // One labelled section of the form: a legend with its icon, then the fields in two columns.
  const section = (icon: ReactNode, title: string, body: ReactNode) => (
    <fieldset className="grid gap-4 rounded-lg border border-line p-4">
      <legend className="flex items-center gap-2 px-1 text-sm font-semibold text-ink">
        <span className="text-brand" aria-hidden="true">
          {icon}
        </span>
        {title}
      </legend>
      {body}
    </fieldset>
  )
  const grid = 'grid gap-4 md:grid-cols-2'
  // Where the picture or video comes from: one choice, then only the fields of that choice.
  const mediaSections = section(<ImageIcon size={16} />, t('What it shows'),
    <>
      <div className={`bn-kinds${banner ? ' is-three' : ''}`} role="radiogroup" aria-label={t('What it shows')}>
        {SOURCES.filter((s) => banner || s.value !== 'text').map((s) => (
          <label key={s.value} className={`bn-kind${source === s.value ? ' is-on' : ''}`}>
            <input type="radio" name="content-source" value={s.value} checked={source === s.value} onChange={() => set('source', s.value)} />
            <span className="bn-kind-icon" aria-hidden="true">{s.icon}</span>
            <span className="bn-kind-text">
              <span className="bn-kind-name">{s.label}</span>
              <span className="bn-kind-sub">{s.sub}</span>
            </span>
            <span className="bn-kind-check" aria-hidden="true" />
          </label>
        ))}
      </div>
      {source === 'file' && (
        <FileDropzone
          label={t('Slide picture')}
          file={picture}
          onFile={pickPicture}
          onReject={setFormError}
          accept={[...PICTURE_TYPES, ...VIDEO_TYPES]}
          acceptLabel={t('a JPEG, PNG or WebP image, or an MP4 or WebM video')}
          maxBytes={MAX_PICTURE}
          maxLabel="5 MB"
          maxVideoBytes={MAX_VIDEO}
          maxVideoLabel="90 MB"
          hint={content?.has_picture ? t('JPEG, PNG or WebP, 5 MB or less. Or MP4 or WebM video, 90 MB or less. Leave it as it is to keep this picture.') : t('JPEG, PNG or WebP, 5 MB or less. Or MP4 or WebM video, 90 MB or less.')}
          currentUrl={content?.has_picture ? savedPicture : undefined}
          currentIsVideo={content?.video}
          currentLabel={content?.has_picture ? t('Picture in use now') : undefined}
        />
      )}
      {source === 'youtube' && (
        <FormField id="ct-youtube" label={t('YouTube link')} required help={banner ? t('Paste a YouTube video link. The video plays in the banner without sound, again and again.') : t('Paste a YouTube video link. The video plays on the screen from start to end.')}>
          <TextInput id="ct-youtube" type="url" inputMode="url" placeholder="https://www.youtube.com/watch?v=" value={draft.youtube_url} onChange={(e) => set('youtube_url', e.target.value)} />
        </FormField>
      )}
      {source === 'youtube' && content?.has_picture && <p className="ui3-muted text-xs">{t('Your uploaded file is kept. It shows only if the video cannot play.')}</p>}
      {source === 'text' && content?.has_picture && <p className="ui3-muted text-xs">{t('Your uploaded file is deleted when you save.')}</p>}
    </>,
  )

  // When it shows: the same for a promo and a banner. Every time is on the client's own clock, to the minute.
  const planned: Scheduled = { promo_start: draft.promo_start || null, promo_end: draft.promo_end || null, show_days: draft.show_days, show_from: draft.show_from || '00:00', show_until: !draft.show_until || draft.show_until === '00:00' ? '24:00' : draft.show_until }
  const whenSection = section(<CalendarDays size={16} />, t('When it shows'),
    <div className={grid}>
      <p className="ui3-muted text-xs md:col-span-2">{t('Times are to the minute, in your time zone ({zone}).', { zone: zoneName() })}</p>
      <CdDateTimeField label={t('First day and time to show')} hint={t('Leave empty to show it right away.')} value={draft.promo_start} onChange={(v) => set('promo_start', v)} />
      <CdDateTimeField
        label={t('Last day and time to show')}
        hint={t('It stops at this minute. Pick 00:00 to keep that whole day. Leave empty to keep showing it.')}
        value={draft.promo_end}
        min={draft.promo_start || undefined}
        onChange={(v) => set('promo_end', v)}
      />
      <div className="grid gap-2 md:col-span-2">
        <span className="text-xs font-medium text-body">{t('Days')}</span>
        <div className="flex flex-wrap gap-2" role="group" aria-label={t('Days')}>
          {DAY_KEYS.map((key) => {
            const on = daysPicked(draft.show_days).has(key)
            return (
              <button
                key={key}
                type="button"
                aria-pressed={on}
                onClick={() => {
                  const picked = daysPicked(draft.show_days)
                  if (on) {
                    if (picked.size === 1) return // at least one day stays picked
                    picked.delete(key)
                  } else {
                    picked.add(key)
                  }
                  set('show_days', daysText(picked))
                }}
                className={`rounded-md border px-3 py-1.5 text-sm ${on ? 'border-brand bg-brand text-white' : 'border-line bg-white text-body'}`}
              >
                {DAY_LABELS[key]}
              </button>
            )
          })}
        </div>
        <span className="ui3-muted text-xs">{t('Pick the days it starts. All days are picked by default.')}</span>
      </div>
      <FormField id="ct-from" label={t('Show from')} help={t('Clock time, for example 09:00. Leave empty for the start of the day.')}>
        <TextInput id="ct-from" type="time" value={draft.show_from} onChange={(e) => set('show_from', e.target.value)} />
      </FormField>
      <FormField id="ct-until" label={t('Show until')} help={t('Clock time, for example 17:00. Leave empty to show until midnight. A time before the start is on the next day.')}>
        <TextInput id="ct-until" type="time" value={draft.show_until} onChange={(e) => set('show_until', e.target.value)} />
      </FormField>
      <div className="md:col-span-2">
        <ScheduleTimeline start="week" rows={[{ ...planned, id: 0, kind: draft.kind, name: draft.name.trim() || (banner ? t('Banner') : t('Promo slide')) }]} />
      </div>
      {!banner && (
        <div className="grid gap-2 md:col-span-2">
          <span className="text-xs font-medium text-body">{t('On the screen')}</span>
          <Switch checked={draft.show_time} onChange={(v) => set('show_time', v)} label={t('Show the time on the screen')} />
          <span className="ui3-muted text-xs">{t('Off shows the day only, for example 1 Dec. On adds the time, for example 1 Dec, 09:30.')}</span>
        </div>
      )}
    </div>,
  )

  const covers = others.filter((o) => bnOverlap(draft, o))
  const free = bnFreePlace(draft, others)

  return (
    <Dialog
      open
      wide
      title={content ? (banner ? t('Edit banner') : t('Edit promo slide')) : t('New slide')}
      onClose={onClose}
      footer={
        <>
          {content && onDelete && (
            <GuardedButton variant="danger" onAction={onDelete}>
              {t('Delete')}
            </GuardedButton>
          )}
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button type="submit" form="content-form" busy={busy}>
            {t('Save')}
          </Button>
        </>
      }
    >
      <p className="ui3-muted mb-5">{t('Fill in what the slide shows. Fields marked * are needed.')}</p>
      <form id="content-form" className="grid gap-5" onSubmit={onSubmit} noValidate>
        {content ? (
          <p className="flex items-center gap-2 text-sm text-body">
            <span className="text-brand" aria-hidden="true">
              {banner ? <Megaphone size={16} /> : <ShoppingBag size={16} />}
            </span>
            <span>
              {t('Kind of content:')} <strong>{banner ? t('Banner') : t('Product promo')}</strong>
            </span>
          </p>
        ) : (
          <fieldset className="grid gap-3 rounded-lg border border-line p-4">
            <legend className="px-1 text-sm font-semibold text-ink">{t('What kind of content is this?')}</legend>
            <div className="bn-kinds">
              {KINDS.map((k) => (
                <label key={k.value} className={`bn-kind${draft.kind === k.value ? ' is-on' : ''}`}>
                  <input type="radio" name="content-kind" value={k.value} checked={draft.kind === k.value} onChange={() => set('kind', k.value)} />
                  <span className="bn-kind-icon" aria-hidden="true">{k.icon}</span>
                  <span className="bn-kind-text">
                    <span className="bn-kind-name">{k.label}</span>
                    <span className="bn-kind-sub">{k.sub}</span>
                  </span>
                  <span className="bn-kind-check" aria-hidden="true" />
                </label>
              ))}
            </div>
          </fieldset>
        )}

        {banner ? (
          <>
            {mediaSections}
            {section(<Type size={16} />, t('What the banner says'),
              <div className={grid}>
                <FormField id="ct-label" label={t('Label')} help={t('The big text of the banner. Leave it empty to show only the picture or video.')}>
                  <TextInput id="ct-label" value={draft.name} maxLength={100} placeholder={t('For example Free parking for members')} onChange={(e) => set('name', e.target.value)} />
                </FormField>
                <FormField id="ct-caption" label={t('Caption')} help={t('Smaller text under the label. Up to 200 characters. Leave empty if there is none.')}>
                  <TextInput id="ct-caption" value={draft.caption} maxLength={200} placeholder={t('For example Show your card at the gate')} onChange={(e) => set('caption', e.target.value)} />
                </FormField>
              </div>,
            )}

            {section(<Monitor size={16} />, t('Size and place on the screen'),
              <>
              <BnBannerFields
                label={draft.name.trim()}
                caption={draft.caption.trim()}
                format={draft.banner_format}
                position={draft.banner_position}
                media={bannerMedia}
                video={bannerIsVideo}
                onFormat={(v) => set('banner_format', v)}
                others={others}
                onPosition={(v) => set('banner_position', v)}
              />
              {covers.length > 0 && (
                <p className="ui3-muted text-xs">{t('This place is also used by: {names}. When they show at the same time, the newest one is on top.', { names: covers.map((o) => o.name || t('Banner')).join(', ') })}</p>
              )}
              {free && (
                <div className="bn-stack">
                  <p>{t('Want something else in the free part of the screen? Each banner has its own content and schedule.')}</p>
                  <Button
                    variant="secondary"
                    size="small"
                    disabled={busy}
                    onClick={() => {
                      thenFill.current = free
                      ;(document.getElementById('content-form') as HTMLFormElement).requestSubmit()
                    }}
                  >
                    {t('Save, then fill: {place}', { place: bnPlaceText(free.banner_format, free.banner_position) })}
                  </Button>
                </div>
              )}
              </>,
            )}

            {whenSection}
          </>
        ) : (
          <>
            {section(<LayoutGrid size={16} />, t('Where it shows'),
              <div className={grid}>
                <FormField id="ct-section" label={t('Section of the group')} span={2} help={t('Every screen in this group can show the slide. A screen set to one section, or a two-grid screen, shows only the slides of its chosen sections.')}>
                  <Pick
                    id="ct-section"
                    label={t('Section of the group')}
                    options={[{ value: '0', label: t('No section') }, ...sections.map((s) => ({ value: String(s.id), label: s.name }))]}
                    value={draft.section_id}
                    onChange={(v) => set('section_id', v)}
                  />
                </FormField>
              </div>,
            )}

            {section(<Type size={16} />, t('What the slide says'),
              <div className={grid}>
                <FormField id="ct-name" label={t('Product name')} required help={t('Shown under the headline. 1 to 100 characters.')}>
                  <TextInput id="ct-name" value={draft.name} placeholder={t('For example Iced latte')} onChange={(e) => set('name', e.target.value)} />
                </FormField>
                <FormField id="ct-title" label={t('Headline')} help={t('Big text on top, for example Weekend sale. Up to 200 characters.')}>
                  <TextInput id="ct-title" value={draft.promo_title} placeholder={t('For example Weekend sale')} onChange={(e) => set('promo_title', e.target.value)} />
                </FormField>
              </div>,
            )}

            {section(<Tag size={16} />, t('Price'),
              <div className={grid}>
                <FormField id="ct-price" label={t('Price now')} required help={t('What the customer pays. Numbers only, for example 65.000 or 12,50.')} error={priceError?.key === 'price' ? priceError.text : undefined}>
                  <NumberInput id="ct-price" decimals={2} stepper={false} invalid={priceError?.key === 'price'} value={draft.price} onChange={(v) => set('price', v)} onBlur={(e) => checkPrice('price', e.target)} />
                </FormField>
                <FormField id="ct-old-price" label={t('Price before the sale')} help={t('Shown crossed out. Leave empty if there is none.')} error={priceError?.key === 'old_price' ? priceError.text : undefined}>
                  <NumberInput id="ct-old-price" decimals={2} stepper={false} invalid={priceError?.key === 'old_price'} value={draft.old_price} onChange={(v) => set('old_price', v)} onBlur={(e) => checkPrice('old_price', e.target)} />
                </FormField>
                <FormField id="ct-currency" label={t('Currency')} help={t('Three capital letters, for example IDR for rupiah.')}>
                  <TextInput id="ct-currency" maxLength={3} value={draft.currency} onChange={(e) => set('currency', e.target.value)} />
                </FormField>
                <FormField id="ct-discount" label={t('Discount in percent')} help={t('0 to 100. The Sale look shows it as the big number. Leave empty if there is none.')}>
                  <TextInput id="ct-discount" inputMode="decimal" value={draft.discount_percent} onChange={(e) => set('discount_percent', e.target.value)} />
                </FormField>
              </div>,
            )}

            {whenSection}

            {mediaSections}
          </>
        )}

        {formError && (
          <p className="ui3-error-box" role="alert">
            {formError}
          </p>
        )}
      </form>
    </Dialog>
  )
}
