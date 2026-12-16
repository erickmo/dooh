import { useState, type FormEvent } from 'react'
import Dialog from '../components/Dialog'
import Select from '../components/Select'
import { Field } from '../components/ui'
import { api, errorText } from '../api'
import type { Content, Section } from '../types'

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
    <Dialog open title={content ? 'Edit promo slide' : 'New promo slide'} onDismiss={onClose} size="lg">
      <p className="muted">Any screen in this group can show this promo slide. A screen that shows one section shows only that section’s slides. A Two grids screen shows only its two chosen sections.</p>
      <form id="content-form" onSubmit={onSubmit} noValidate>
        <div className="form-fields">
          <Field label="Section" hint="The part of this group the promo belongs to.">
            <Select
              options={[{ value: '0', label: 'No section' }, ...sections.map((s) => ({ value: String(s.id), label: s.name }))]}
              value={draft.section_id}
              onChange={(v) => set('section_id', v)}
              searchable={false}
              ariaLabel="Section"
            />
          </Field>
          <Field label="Name" required hint="Shown on the screen under the promo title. 1 to 100 characters.">
            <input className="ctl" value={draft.name} onChange={(e) => set('name', e.target.value)} />
          </Field>
          <Field label="Promo title" hint="For example Weekend sale. Up to 200 characters.">
            <input className="ctl" value={draft.promo_title} onChange={(e) => set('promo_title', e.target.value)} />
          </Field>
          <Field label="Price" required hint="The price the customer pays now. Numbers only, for example 65000.">
            <input className="ctl" inputMode="decimal" value={draft.price} onChange={(e) => set('price', e.target.value)} />
          </Field>
          <Field label="Old price" hint="The higher price before the sale. Leave empty when there is no old price.">
            <input className="ctl" inputMode="decimal" value={draft.old_price} onChange={(e) => set('old_price', e.target.value)} />
          </Field>
          <Field label="Currency" hint="Three capital letters, for example IDR for rupiah.">
            <input className="ctl" maxLength={3} value={draft.currency} onChange={(e) => set('currency', e.target.value)} />
          </Field>
          <Field label="Discount (%)" hint="Shown on the slide. The Sale template makes it the big number. 0 to 100. Leave empty when there is no discount.">
            <input className="ctl" inputMode="decimal" value={draft.discount_percent} onChange={(e) => set('discount_percent', e.target.value)} />
          </Field>
          <Field label="Promo starts" hint="Leave empty for no start date.">
            <input className="ctl" type="date" value={draft.promo_start} onChange={(e) => set('promo_start', e.target.value)} />
          </Field>
          <Field label="Promo ends" hint="Not before the start date.">
            <input className="ctl" type="date" value={draft.promo_end} min={draft.promo_start || undefined} onChange={(e) => set('promo_end', e.target.value)} />
          </Field>
          <Field
            label="Picture"
            required={!content}
            full
            hint={content ? 'Leave empty to keep the current picture. JPEG, PNG or WebP, 5 MB or less.' : 'JPEG, PNG or WebP, 5 MB or less.'}
          >
            <input className="ctl" type="file" accept="image/jpeg,image/png,image/webp" onChange={(e) => pickPicture(e.target.files?.[0])} />
          </Field>
        </div>
        {formError && <p className="error" role="alert">{formError}</p>}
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
