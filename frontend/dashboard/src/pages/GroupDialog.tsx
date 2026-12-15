import { useState, type FormEvent } from 'react'
import Dialog from '../components/Dialog'
import Select from '../components/Select'
import { LoadMessage } from '../components/AsyncCard'
import { Field } from '../components/ui'
import { api, ApiError, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import type { Group, Template } from '../types'

// Promos per page for the grid template.
const ITEMS_PER_PAGE = [1, 2, 3, 4, 6, 8, 9, 12]

type Draft = {
  name: string
  template: string
  slide_seconds: string
  refresh_seconds: string
  items_per_page: string
}

// A new group starts with the classic layout, 10 seconds a slide, a 300 second refresh and 6 items.
function startDraft(group: Group | undefined): Draft {
  if (!group) {
    return { name: '', template: 'classic', slide_seconds: '10', refresh_seconds: '300', items_per_page: '6' }
  }
  return {
    name: group.name,
    template: group.template,
    slide_seconds: String(group.slide_seconds),
    refresh_seconds: String(group.refresh_seconds),
    items_per_page: String(group.items_per_page),
  }
}

// New or edit station group, in a form dialog. The templates load first.
// The layout and timing here are what screens use when they turn on group settings.
export default function GroupDialog({ group, onSaved, onClose }: { group?: Group; onSaved: (g: Group) => void; onClose: () => void }) {
  const templates = useLoad<Template[]>('/admin/templates')
  if (!templates.data) {
    return (
      <Dialog open title={group ? 'Edit station group' : 'New station group'} onDismiss={onClose}>
        <LoadMessage state={templates} />
        <div className="dialog-actions">
          <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        </div>
      </Dialog>
    )
  }
  return <GroupForm group={group} templates={templates.data} onSaved={onSaved} onClose={onClose} />
}

function GroupForm({ group, templates, onSaved, onClose }: { group?: Group; templates: Template[]; onSaved: (g: Group) => void; onClose: () => void }) {
  const [draft, setDraft] = useState(() => startDraft(group))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  // Typing clears the old error, so the message does not stay after the fix.
  const set = (key: keyof Draft, value: string) => {
    setDraft((d) => ({ ...d, [key]: value }))
    setErrors((e) => {
      const next = { ...e }
      delete next[key]
      return next
    })
    setFormError(undefined)
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    setFormError(undefined)
    const body = {
      name: draft.name.trim(),
      template: draft.template,
      slide_seconds: Number(draft.slide_seconds),
      refresh_seconds: Number(draft.refresh_seconds),
      items_per_page: Number(draft.items_per_page),
    }
    try {
      const saved = group
        ? await api<Group>('PUT', `/admin/groups/${group.id}`, body)
        : await api<Group>('POST', '/admin/groups', body)
      onSaved(saved)
    } catch (err) {
      if (err instanceof ApiError && Object.keys(err.fields).length > 0) setErrors(err.fields)
      else setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog open title={group ? 'Edit station group' : 'New station group'} onDismiss={onClose}>
      <p className="muted">Screens in this group can use these layout and timing settings.</p>
      <form id="group-form" onSubmit={onSubmit} noValidate>
        <div className="form-fields">
          <Field label="Name" required error={errors.name}>
            <input className="ctl" value={draft.name} onChange={(e) => set('name', e.target.value)} />
          </Field>
          <Field label="Template" required error={errors.template}>
            <Select
              options={templates.map((t) => ({ value: t.id, label: t.name }))}
              value={draft.template}
              onChange={(v) => set('template', v)}
              searchable={false}
              ariaLabel="Template"
              invalid={!!errors.template}
            />
          </Field>
          <Field label="Seconds per slide" hint="2 to 120" error={errors.slide_seconds}>
            <input className="ctl" type="number" inputMode="numeric" value={draft.slide_seconds} onChange={(e) => set('slide_seconds', e.target.value)} />
          </Field>
          <Field label="Refresh every (seconds)" hint="How often the screen checks for new promos. 30 to 3600." error={errors.refresh_seconds}>
            <input className="ctl" type="number" inputMode="numeric" value={draft.refresh_seconds} onChange={(e) => set('refresh_seconds', e.target.value)} />
          </Field>
          {draft.template === 'grid' && (
            <Field label="Items per page" hint="Promos shown together on each page. Pages change every slide time." error={errors.items_per_page}>
              <Select
                options={ITEMS_PER_PAGE.map((n) => ({ value: String(n), label: String(n) }))}
                value={draft.items_per_page}
                onChange={(v) => set('items_per_page', v)}
                searchable={false}
                ariaLabel="Items per page"
                invalid={!!errors.items_per_page}
              />
            </Field>
          )}
        </div>
        {formError && <p className="error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
        <button type="submit" form="group-form" className="btn-primary" disabled={busy}>Save</button>
      </div>
    </Dialog>
  )
}
