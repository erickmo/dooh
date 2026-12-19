import { useState, type FormEvent, type ReactNode } from 'react'
import { CalendarDays, ImageIcon, LayoutGrid, Megaphone, Monitor, ShoppingBag, Tag, Type } from 'lucide-react'
import Dialog from '../components/Dialog'
import Select from '../components/Select'
import FileDropzone from '../components/FileDropzone'
import CdDateTimeField from '../components/CdDateTimeField'
import Switch from '../components/Switch'
import BnBannerFields from '../components/BnBannerFields'
import { BN_ZONES } from '../components/BnBanner'
import { Field } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import type { BannerFormat, BannerPosition, Content, ContentKind, Section, Screen, TimeZone } from '../types'
import '../styles/bn-banner.css'
import '../styles/cd-content.css'
import { t } from '../i18n'

// The picture limit and types match the server: JPEG, PNG or WebP, 5 MB or less. The server checks the file again.
const MAX_PICTURE = 5 * 1024 * 1024
const PICTURE_TYPES = ['image/jpeg', 'image/png', 'image/webp']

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
  time_zone: TimeZone
  caption: string
  banner_format: BannerFormat
  banner_position: BannerPosition
}

// A new slide starts as an empty promo, in IDR, WIB and in no section; a banner starts as a strip at the bottom.
// An edit starts from the saved values.
function startDraft(c: Content | undefined): Draft {
  if (!c) {
    return {
      kind: 'promo',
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
      time_zone: 'Asia/Jakarta',
      caption: '',
      banner_format: 'strip',
      banner_position: 'bottom',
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
    time_zone: c.time_zone || 'Asia/Jakarta',
    caption: c.caption ?? '',
    banner_format: c.banner_format || 'full',
    banner_position: c.banner_position || 'bottom',
  }
}

const KINDS: { value: ContentKind; label: string; sub: string; icon: ReactNode }[] = [
  { value: 'promo', label: t('Product promo'), sub: t('A product with its picture, price and offer days.'), icon: <ShoppingBag size={20} /> },
  { value: 'banner', label: t('Banner'), sub: t('A label and a caption, in the size and place you pick.'), icon: <Megaphone size={20} /> },
]

// New or edit slide of a group: a product promo or a banner. The kind is picked on create and fixed after that.
// The form is sent in full, so an empty date or price clears the saved one.
// onDelete, when given, offers Delete on an existing slide.
export default function ContentDialog({
  groupId,
  sections,
  content,
  onSaved,
  onDelete,
  onClose,
}: {
  groupId: number
  sections: Section[]
  content?: Content
  onSaved: (c: Content) => void
  onDelete?: () => void
  onClose: () => void
}) {
  const [draft, setDraft] = useState(() => startDraft(content))
  const [picture, setPicture] = useState<File>()
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)
  // The admin list has no picture address, so an edit borrows one of the group's screens: /screen/{key}/picture/{id}.
  // The ?v= part changes with each save, so the browser does not show an old cached picture.
  const banner = draft.kind === 'banner'
  const screens = useLoad<Screen[]>(content && !banner ? '/admin/screens' : null)
  const screen = content && screens.data?.find((s) => s.group_id === content.group_id)
  const savedPicture = content && screen ? `/screen/${screen.screen_key}/picture/${content.id}?v=${Math.floor(Date.parse(content.updated_at) / 1000)}` : undefined

  // Typing clears the old error, so the message does not stay after the fix.
  const set = <K extends keyof Draft>(key: K, value: Draft[K]) => {
    setDraft((d) => ({ ...d, [key]: value }))
    setFormError(undefined)
  }

  function pickPicture(file: File | undefined) {
    setFormError(undefined)
    if (!file) {
      setPicture(undefined)
    } else if (!PICTURE_TYPES.includes(file.type)) {
      setFormError(t('The picture must be a JPEG, PNG or WebP image.'))
      setPicture(undefined)
    } else if (file.size > MAX_PICTURE) {
      setFormError(t('The picture must be 5 MB or less.'))
      setPicture(undefined)
    } else {
      setPicture(file)
    }
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (banner && !draft.name.trim()) {
      setFormError(t('Write a label for the banner.'))
      return
    }
    if (!banner && !content && !picture) {
      setFormError(t('Pick a picture for this promo slide.'))
      return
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
    } else {
      form.set('section_id', draft.section_id)
      form.set('promo_title', draft.promo_title.trim())
      form.set('price', draft.price.trim())
      form.set('old_price', draft.old_price.trim())
      form.set('currency', draft.currency.trim())
      form.set('promo_start', draft.promo_start)
      form.set('promo_end', draft.promo_end)
      form.set('show_time', String(draft.show_time))
      form.set('time_zone', draft.time_zone)
      form.set('discount_percent', draft.discount_percent.trim())
      if (picture) form.set('picture', picture)
    }
    try {
      const saved = content
        ? await api<Content>('PUT', `/admin/contents/${content.id}`, form)
        : await api<Content>('POST', `/admin/groups/${groupId}/contents`, form)
      onSaved(saved)
    } catch (err) {
      setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog
      open
      title={content ? (banner ? t('Edit banner') : t('Edit promo slide')) : t('New slide')}
      description={t('Fill in what the slide shows. Fields marked * are needed.')}
      onDismiss={onClose}
      size="lg"
    >
      <form id="content-form" className="cd-form" onSubmit={onSubmit} noValidate>
        {content ? (
          <p className="bn-kind-fixed">
            <span className="cd-legend-icon" aria-hidden="true">{banner ? <Megaphone size={16} /> : <ShoppingBag size={16} />}</span>
            <span>
              {t('Kind of content:')} <strong>{banner ? t('Banner') : t('Product promo')}</strong>
            </span>
          </p>
        ) : (
          <fieldset className="cd-section">
            <legend className="cd-legend">{t('What kind of content is this?')}</legend>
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
            <fieldset className="cd-section">
              <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><Type size={16} /></span>{t('What the banner says')}</legend>
              <div className="cd-grid">
                <Field label={t('Label')} required hint={t('The big text of the banner. 1 to 100 characters.')}>
                  <input className="ctl" value={draft.name} maxLength={100} placeholder={t('For example Free parking for members')} onChange={(e) => set('name', e.target.value)} />
                </Field>
                <Field label={t('Caption')} hint={t('Smaller text under the label. Up to 200 characters. Leave empty if there is none.')}>
                  <input className="ctl" value={draft.caption} maxLength={200} placeholder={t('For example Show your card at the gate')} onChange={(e) => set('caption', e.target.value)} />
                </Field>
              </div>
            </fieldset>

            <fieldset className="cd-section">
              <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><Monitor size={16} /></span>{t('Size and place on the screen')}</legend>
              <BnBannerFields
                label={draft.name.trim()}
                caption={draft.caption.trim()}
                format={draft.banner_format}
                position={draft.banner_position}
                onFormat={(v) => set('banner_format', v)}
                onPosition={(v) => set('banner_position', v)}
              />
            </fieldset>
          </>
        ) : (
          <>
            <fieldset className="cd-section">
              <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><LayoutGrid size={16} /></span>{t('Where it shows')}</legend>
              <div className="cd-grid">
                <Field label={t('Section of the group')} full hint={t('Every screen in this group can show the slide. A screen set to one section, or a two-grid screen, shows only the slides of its chosen sections.')}>
                  <Select
                    options={[{ value: '0', label: t('No section') }, ...sections.map((s) => ({ value: String(s.id), label: s.name }))]}
                    value={draft.section_id}
                    onChange={(v) => set('section_id', v)}
                    searchable={false}
                    ariaLabel={t('Section of the group')}
                  />
                </Field>
              </div>
            </fieldset>

            <fieldset className="cd-section">
              <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><Type size={16} /></span>{t('What the slide says')}</legend>
              <div className="cd-grid">
                <Field label={t('Product name')} required hint={t('Shown under the headline. 1 to 100 characters.')}>
                  <input className="ctl" value={draft.name} placeholder={t('For example Iced latte')} onChange={(e) => set('name', e.target.value)} />
                </Field>
                <Field label={t('Headline')} hint={t('Big text on top, for example Weekend sale. Up to 200 characters.')}>
                  <input className="ctl" value={draft.promo_title} placeholder={t('For example Weekend sale')} onChange={(e) => set('promo_title', e.target.value)} />
                </Field>
              </div>
            </fieldset>

            <fieldset className="cd-section">
              <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><Tag size={16} /></span>{t('Price')}</legend>
              <div className="cd-grid">
                <Field label={t('Price now')} required hint={t('What the customer pays. Numbers only, for example 65000.')}>
                  <input className="ctl" inputMode="decimal" value={draft.price} onChange={(e) => set('price', e.target.value)} />
                </Field>
                <Field label={t('Price before the sale')} hint={t('Shown crossed out. Leave empty if there is none.')}>
                  <input className="ctl" inputMode="decimal" value={draft.old_price} onChange={(e) => set('old_price', e.target.value)} />
                </Field>
                <Field label={t('Currency')} hint={t('Three capital letters, for example IDR for rupiah.')}>
                  <input className="ctl" maxLength={3} value={draft.currency} onChange={(e) => set('currency', e.target.value)} />
                </Field>
                <Field label={t('Discount in percent')} hint={t('0 to 100. The Sale look shows it as the big number. Leave empty if there is none.')}>
                  <input className="ctl" inputMode="decimal" value={draft.discount_percent} onChange={(e) => set('discount_percent', e.target.value)} />
                </Field>
              </div>
            </fieldset>

            <fieldset className="cd-section">
              <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><CalendarDays size={16} /></span>{t('When it shows')}</legend>
              <div className="cd-grid">
                <CdDateTimeField label={t('First day and time to show')} hint={t('Leave empty to show it right away.')} value={draft.promo_start} onChange={(v) => set('promo_start', v)} />
                <CdDateTimeField
                  label={t('Last day and time to show')}
                  hint={t('Leave empty to keep showing it. Not before the first day and time.')}
                  value={draft.promo_end}
                  min={draft.promo_start || undefined}
                  onChange={(v) => set('promo_end', v)}
                />
                <Field label={t('Time zone')} hint={t('The zone of the days and times above. Screens do not show it.')}>
                  <Select options={BN_ZONES} value={draft.time_zone} onChange={(v) => set('time_zone', v as TimeZone)} searchable={false} ariaLabel={t('Time zone')} />
                </Field>
                <div className="field bn-show-time">
                  <span>{t('On the screen')}</span>
                  <Switch checked={draft.show_time} onChange={(v) => set('show_time', v)} label={t('Show the time on the screen')} />
                  <span className="hint muted small">{t('Off shows the day only, for example 1 Dec. On adds the time, for example 1 Dec, 09:30.')}</span>
                </div>
              </div>
            </fieldset>

            <fieldset className="cd-section">
              <legend className="cd-legend">
                <span className="cd-legend-icon" aria-hidden="true"><ImageIcon size={16} /></span>
                {t('Slide picture')}
                {!content && <span className="req" aria-hidden="true"> *</span>}
              </legend>
              <FileDropzone
                label={t('Slide picture')}
                file={picture}
                onFile={pickPicture}
                onReject={setFormError}
                accept={PICTURE_TYPES}
                acceptLabel={t('a JPEG, PNG or WebP image')}
                maxBytes={MAX_PICTURE}
                maxLabel="5 MB"
                hint={content ? t('JPEG, PNG or WebP, 5 MB or less. Leave it as it is to keep this picture.') : t('JPEG, PNG or WebP, 5 MB or less.')}
                currentUrl={savedPicture}
                currentLabel={content ? t('Picture in use now') : undefined}
              />
            </fieldset>
          </>
        )}

        {formError && <p className="error cd-error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        {content && onDelete && (
          <button type="button" className="btn-danger" onClick={onDelete}>{t('Delete')}</button>
        )}
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>{t('Cancel')}</button>
        <button type="submit" form="content-form" className="btn-primary" disabled={busy}>{t('Save')}</button>
      </div>
    </Dialog>
  )
}
