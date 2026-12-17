import { useState, type FormEvent } from 'react'
import { CalendarDays, ImageIcon, LayoutGrid, Tag, Type } from 'lucide-react'
import Dialog from '../components/Dialog'
import Select from '../components/Select'
import FileDropzone from '../components/FileDropzone'
import CdDateTimeField from '../components/CdDateTimeField'
import { Field } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import type { Content, Section, Station } from '../types'
import '../styles/cd-content.css'

// The picture limit and types match the server: JPEG, PNG or WebP, 5 MB or less. The server checks the file again.
const MAX_PICTURE = 5 * 1024 * 1024
const PICTURE_TYPES = ['image/jpeg', 'image/png', 'image/webp']

type Draft = {
  section_id: string // "0" for no section
  name: string
  promo_title: string
  price: string
  old_price: string
  currency: string
  promo_start: string
  promo_end: string
  discount_percent: string
}

// A new promo slide starts empty, in IDR and in no section. An edit starts from the saved values.
function startDraft(c: Content | undefined): Draft {
  if (!c) {
    return { section_id: '0', name: '', promo_title: '', price: '', old_price: '', currency: 'IDR', promo_start: '', promo_end: '', discount_percent: '' }
  }
  return {
    section_id: String(c.section_id),
    name: c.name,
    promo_title: c.promo_title,
    price: String(c.price),
    old_price: Number(c.old_price) > 0 ? String(c.old_price) : '',
    currency: c.currency,
    promo_start: c.promo_start ?? '',
    promo_end: c.promo_end ?? '',
    discount_percent: Number(c.discount_percent) > 0 ? String(c.discount_percent) : '',
  }
}

// New or edit promo slide of a group. The form is sent in full, so an empty date or price clears the saved one.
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
  // The admin list has no picture address, so an edit borrows one of the group's screens: /station/{key}/picture/{id}.
  // The ?v= part changes with each save, so the browser does not show an old cached picture.
  const stations = useLoad<Station[]>(content ? '/admin/stations' : null)
  const screen = content && stations.data?.find((s) => s.group_id === content.group_id)
  const savedPicture = content && screen ? `/station/${screen.station_key}/picture/${content.id}?v=${Math.floor(Date.parse(content.updated_at) / 1000)}` : undefined

  // Typing clears the old error, so the message does not stay after the fix.
  const set = (key: keyof Draft, value: string) => {
    setDraft((d) => ({ ...d, [key]: value }))
    setFormError(undefined)
  }

  function pickPicture(file: File | undefined) {
    setFormError(undefined)
    if (!file) {
      setPicture(undefined)
    } else if (!PICTURE_TYPES.includes(file.type)) {
      setFormError('The picture must be a JPEG, PNG or WebP image.')
      setPicture(undefined)
    } else if (file.size > MAX_PICTURE) {
      setFormError('The picture must be 5 MB or less.')
      setPicture(undefined)
    } else {
      setPicture(file)
    }
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!content && !picture) {
      setFormError('Pick a picture for this promo slide.')
      return
    }
    setBusy(true)
    setFormError(undefined)
    const form = new FormData()
    form.set('section_id', draft.section_id)
    form.set('name', draft.name.trim())
    form.set('promo_title', draft.promo_title.trim())
    form.set('price', draft.price.trim())
    form.set('old_price', draft.old_price.trim())
    form.set('currency', draft.currency.trim())
    form.set('promo_start', draft.promo_start)
    form.set('promo_end', draft.promo_end)
    form.set('discount_percent', draft.discount_percent.trim())
    if (picture) form.set('picture', picture)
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
    <Dialog open title={content ? 'Edit promo slide' : 'New promo slide'} description="Fill in what the slide shows. Fields marked * are needed." onDismiss={onClose} size="lg">
      <form id="content-form" className="cd-form" onSubmit={onSubmit} noValidate>
        <fieldset className="cd-section">
          <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><LayoutGrid size={16} /></span>Where it shows</legend>
          <div className="cd-grid">
            <Field label="Section of the group" full hint="Every screen in this group can show the slide. A screen set to one section, or a two-grid screen, shows only the slides of its chosen sections.">
              <Select
                options={[{ value: '0', label: 'No section' }, ...sections.map((s) => ({ value: String(s.id), label: s.name }))]}
                value={draft.section_id}
                onChange={(v) => set('section_id', v)}
                searchable={false}
                ariaLabel="Section of the group"
              />
            </Field>
          </div>
        </fieldset>

        <fieldset className="cd-section">
          <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><Type size={16} /></span>What the slide says</legend>
          <div className="cd-grid">
            <Field label="Product name" required hint="Shown under the headline. 1 to 100 characters.">
              <input className="ctl" value={draft.name} placeholder="For example Iced latte" onChange={(e) => set('name', e.target.value)} />
            </Field>
            <Field label="Headline" hint="Big text on top, for example Weekend sale. Up to 200 characters.">
              <input className="ctl" value={draft.promo_title} placeholder="For example Weekend sale" onChange={(e) => set('promo_title', e.target.value)} />
            </Field>
          </div>
        </fieldset>

        <fieldset className="cd-section">
          <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><Tag size={16} /></span>Price</legend>
          <div className="cd-grid">
            <Field label="Price now" required hint="What the customer pays. Numbers only, for example 65000.">
              <input className="ctl" inputMode="decimal" value={draft.price} onChange={(e) => set('price', e.target.value)} />
            </Field>
            <Field label="Price before the sale" hint="Shown crossed out. Leave empty if there is none.">
              <input className="ctl" inputMode="decimal" value={draft.old_price} onChange={(e) => set('old_price', e.target.value)} />
            </Field>
            <Field label="Currency" hint="Three capital letters, for example IDR for rupiah.">
              <input className="ctl" maxLength={3} value={draft.currency} onChange={(e) => set('currency', e.target.value)} />
            </Field>
            <Field label="Discount in percent" hint="0 to 100. The Sale look shows it as the big number. Leave empty if there is none.">
              <input className="ctl" inputMode="decimal" value={draft.discount_percent} onChange={(e) => set('discount_percent', e.target.value)} />
            </Field>
          </div>
        </fieldset>

        <fieldset className="cd-section">
          <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><CalendarDays size={16} /></span>When it shows</legend>
          <div className="cd-grid">
            <CdDateTimeField label="First day and time to show" hint="Leave empty to show it right away." value={draft.promo_start} onChange={(v) => set('promo_start', v)} />
            <CdDateTimeField
              label="Last day and time to show"
              hint="Leave empty to keep showing it. Not before the first day and time."
              value={draft.promo_end}
              min={draft.promo_start || undefined}
              onChange={(v) => set('promo_end', v)}
            />
          </div>
        </fieldset>

        <fieldset className="cd-section">
          <legend className="cd-legend">
            <span className="cd-legend-icon" aria-hidden="true"><ImageIcon size={16} /></span>
            Slide picture
            {!content && <span className="req" aria-hidden="true"> *</span>}
          </legend>
          <FileDropzone
            label="Slide picture"
            file={picture}
            onFile={pickPicture}
            onReject={setFormError}
            accept={PICTURE_TYPES}
            acceptLabel="a JPEG, PNG or WebP image"
            maxBytes={MAX_PICTURE}
            maxLabel="5 MB"
            hint={content ? 'JPEG, PNG or WebP, 5 MB or less. Leave it as it is to keep this picture.' : 'JPEG, PNG or WebP, 5 MB or less.'}
            currentUrl={savedPicture}
            currentLabel={content ? 'Picture in use now' : undefined}
          />
        </fieldset>

        {formError && <p className="error cd-error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        {content && onDelete && (
          <button type="button" className="btn-danger" onClick={onDelete}>Delete</button>
        )}
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="content-form" className="btn-primary" disabled={busy}>Save</button>
      </div>
    </Dialog>
  )
}
