import { useEffect, useMemo, useState, type FormEvent } from 'react'
import Dialog from '../components/Dialog'
import Select from '../components/Select'
import { LoadMessage } from '../components/AsyncCard'
import { Field } from '../components/ui'
import { api, ApiError, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import type { Group, Section, Template } from '../types'

// Promos per page for the grid and split templates.
const ITEMS_PER_PAGE = [1, 2, 3, 4, 6, 8, 9, 12]

// Accent colors a group can pick. The ids must match colorThemes on the server.
const COLORS = [
  { value: '', label: 'Template colors' },
  { value: 'red', label: 'Red' },
  { value: 'green', label: 'Green' },
  { value: 'blue', label: 'Blue' },
  { value: 'purple', label: 'Purple' },
]

const LOGO_TYPES = ['image/jpeg', 'image/png', 'image/webp']
const MAX_LOGO = 5 * 1024 * 1024

type Draft = {
  name: string
  template: string
  slide_seconds: string
  refresh_seconds: string
  items_per_page: string
  news: string
  color: string
  split_left: string
  split_right: string
}

// A new group starts with the classic layout, 10 seconds a slide, a 300 second refresh and 6 items.
function startDraft(group: Group | undefined): Draft {
  if (!group) {
    return { name: '', template: 'classic', slide_seconds: '10', refresh_seconds: '300', items_per_page: '6', news: '', color: '', split_left: '0', split_right: '0' }
  }
  return {
    name: group.name,
    template: group.template,
    slide_seconds: String(group.slide_seconds),
    refresh_seconds: String(group.refresh_seconds),
    items_per_page: String(group.items_per_page),
    news: group.news,
    color: group.color,
    split_left: String(group.split_left),
    split_right: String(group.split_right),
  }
}

function dialogTitle(group: Group | undefined) {
  return group ? 'Edit station group' : 'New station group'
}

// New or edit station group, in a form dialog. The templates load first.
// The layout, timing and branding here are what screens use when they turn on group settings.
export default function GroupDialog({ group, onSaved, onClose }: { group?: Group; onSaved: (g: Group) => void; onClose: () => void }) {
  const templates = useLoad<Template[]>('/admin/templates')
  if (!templates.data) {
    // Same size as the loaded form, so the dialog does not jump when the templates arrive.
    return (
      <Dialog
        open
        size="xl"
        title={dialogTitle(group)}
        onDismiss={onClose}
        footer={<button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>}
      >
        <div className="two-pane">
          <LoadMessage state={templates} />
        </div>
      </Dialog>
    )
  }
  return <GroupForm group={group} templates={templates.data} onSaved={onSaved} onClose={onClose} />
}

function GroupForm({ group, templates, onSaved, onClose }: { group?: Group; templates: Template[]; onSaved: (g: Group) => void; onClose: () => void }) {
  const [draft, setDraft] = useState(() => startDraft(group))
  // a new group is saved once; after that a retry (for example after a failed logo) edits it, not a second copy
  const [saved, setSaved] = useState<Group | undefined>(group)
  const [logo, setLogo] = useState<File>()
  const [removeLogo, setRemoveLogo] = useState(false)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const sections = useLoad<Section[]>(saved ? `/admin/groups/${saved.id}/sections` : null)
  const sectionOptions = (sections.data ?? []).map((s) => ({ value: String(s.id), label: s.name }))

  // Show the picked logo before saving. The old preview URL is freed when the logo changes.
  const preview = useMemo(() => (logo ? URL.createObjectURL(logo) : undefined), [logo])
  useEffect(() => () => {
    if (preview) URL.revokeObjectURL(preview)
  }, [preview])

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

  function pickLogo(file: File | undefined) {
    setFormError(undefined)
    setRemoveLogo(false)
    if (file && !LOGO_TYPES.includes(file.type)) {
      setFormError('The logo must be a JPEG, PNG or WebP image.')
      setLogo(undefined)
    } else if (file && file.size > MAX_LOGO) {
      setFormError('The logo must be 5 MB or less.')
      setLogo(undefined)
    } else {
      setLogo(file)
    }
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
      news: draft.news,
      color: draft.color,
      split_left: Number(draft.split_left),
      split_right: Number(draft.split_right),
    }
    let stage: 'group' | 'logo' = 'group'
    try {
      const current = saved
        ? await api<Group>('PUT', `/admin/groups/${saved.id}`, body)
        : await api<Group>('POST', '/admin/groups', body)
      setSaved(current)
      stage = 'logo'
      let result = current
      if (logo) {
        const form = new FormData()
        form.append('picture', logo)
        result = await api<Group>('PUT', `/admin/groups/${current.id}/logo`, form)
      } else if (removeLogo && current.logo) {
        result = await api<Group>('DELETE', `/admin/groups/${current.id}/logo`)
      }
      onSaved(result)
    } catch (err) {
      setBusy(false)
      if (stage === 'logo') {
        setFormError(`The group is saved, but the logo is not: ${errorText(err)} Save again to try the logo once more.`)
      } else if (err instanceof ApiError && Object.keys(err.fields).length > 0) {
        setErrors(err.fields)
      } else {
        setFormError(errorText(err))
      }
    }
  }

  return (
    <Dialog
      open
      size="xl"
      title={dialogTitle(group)}
      description="Screens in this group can use these layout, timing and branding settings."
      onDismiss={onClose}
      footer={
        <>
          {formError && <p className="error dialog-error" role="alert">{formError}</p>}
          <button type="button" className="btn-outline" data-cancel onClick={onClose}>Cancel</button>
          <button type="submit" form="group-form" className="btn-primary" disabled={busy}>Save</button>
        </>
      }
    >
      <form id="group-form" className="two-pane" onSubmit={onSubmit} noValidate>
        <div className="pane-grid">
          <section className="pane" aria-labelledby="group-layout-title">
            <h3 id="group-layout-title" className="pane-title">Layout and timing</h3>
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
              {(draft.template === 'grid' || draft.template === 'split') && (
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
              {draft.template === 'split' && (
                <>
                  <Field
                    label="Left or top grid"
                    hint={sectionOptions.length < 2 ? 'Make two sections on the group page first. Each grid shows one section.' : 'Each grid shows the promos of one section.'}
                    error={errors.split_left}
                  >
                    <Select
                      options={sectionOptions}
                      value={draft.split_left}
                      onChange={(v) => set('split_left', v)}
                      searchable={false}
                      ariaLabel="Left or top grid section"
                      invalid={!!errors.split_left}
                    />
                  </Field>
                  <Field label="Right or bottom grid" error={errors.split_right}>
                    <Select
                      options={sectionOptions}
                      value={draft.split_right}
                      onChange={(v) => set('split_right', v)}
                      searchable={false}
                      ariaLabel="Right or bottom grid section"
                      invalid={!!errors.split_right}
                    />
                  </Field>
                </>
              )}
            </div>
          </section>

          <section className="pane" aria-labelledby="group-look-title">
            <h3 id="group-look-title" className="pane-title">Look and news</h3>
            <div className="form-fields">
              <Field label="Color" hint="Labels, badges, the footer and the progress bar use this color. Template colors keeps each template's own colors." error={errors.color}>
                <Select options={COLORS} value={draft.color} onChange={(v) => set('color', v)} searchable={false} ariaLabel="Color" invalid={!!errors.color} />
              </Field>
              <Field label="Footer news" hint="One news item per line. It scrolls along the bottom of every screen in this group. Up to 1000 characters." error={errors.news}>
                <textarea className="ctl" rows={4} value={draft.news} onChange={(e) => set('news', e.target.value)} />
              </Field>
              <Field label="Logo" hint="JPEG, PNG or WebP, 5 MB or less. It shows in the footer of every screen in this group.">
                <input className="ctl" type="file" accept={LOGO_TYPES.join(',')} onChange={(e) => pickLogo(e.target.files?.[0])} />
              </Field>
              {(preview || (saved?.logo && !removeLogo) || removeLogo) && (
                <div className="logo-block">
                  {preview && <img className="logo-preview" src={preview} alt="Logo to save" />}
                  {!preview && saved?.logo && !removeLogo && <span className="muted small">A logo is saved for this group.</span>}
                  {!preview && saved?.logo && !removeLogo && (
                    <button type="button" className="btn-outline" onClick={() => setRemoveLogo(true)}>Remove the saved logo</button>
                  )}
                  {removeLogo && <span className="muted small">The logo is removed when you save.</span>}
                </div>
              )}
            </div>
          </section>
        </div>
      </form>
    </Dialog>
  )
}
