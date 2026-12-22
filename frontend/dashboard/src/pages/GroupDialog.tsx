import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { Plus, X } from 'lucide-react'
import ColorPicker, { type ColorOption } from '../components/ColorPicker'
import FileDropzone from '../components/FileDropzone'
import { LoadMessage } from '../components/LoadMessage'
import Switch from '../components/Switch'
import { api, ApiError, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import TemplatePicker from '../components/TemplatePicker'
import { EVENTS } from '../data/events'
import { sectionsOf } from '../data/sections'
import type { Group, Section, Screen, Template } from '../types'
import { Button, Dialog, FormField, TextInput } from '../kit'
import Pick from '../components/Pick'
import { t } from '../i18n'


// Promos per page for the grid and the looks with sections.
const ITEMS_PER_PAGE = [1, 2, 3, 4, 6, 8, 9, 12]
// The section picks of a look with sections, one per grid in grid order, and their labels.
const GRID_FIELDS = ['split_left', 'split_right', 'split_third'] as const
const gridLabels = (n: number) => (n === 2 ? [t('Left or top grid'), t('Right or bottom grid')] : [t('Grid 1'), t('Grid 2'), t('Grid 3')])

// Preset colors. Each list starts with the default, whose value is "". The server accepts any #rrggbb color.
const ACCENTS: ColorOption[] = [
  { value: '', label: t('Template colors') },
  { value: '#b91c1c', label: t('Red') },
  { value: '#ea580c', label: t('Orange') },
  { value: '#15803d', label: t('Green') },
  { value: '#0f766e', label: t('Teal') },
  { value: '#1d4ed8', label: t('Blue') },
  { value: '#7e22ce', label: t('Purple') },
]
const BACKGROUNDS: ColorOption[] = [
  { value: '', label: t('Template background') },
  { value: '#ffffff', label: t('White') },
  { value: '#eef0f3', label: t('Light gray') },
  { value: '#1e3a5f', label: t('Navy') },
  { value: '#000000', label: t('Black') },
]
const FOOTER_TEXTS: ColorOption[] = [
  { value: '', label: t('White') },
  { value: '#101828', label: t('Dark') },
  { value: '#facc15', label: t('Yellow') },
]
const LOGO_SIDES = [
  { value: 'left', label: t('Left') },
  { value: 'right', label: t('Right') },
]

const LOGO_TYPES = ['image/jpeg', 'image/png', 'image/webp']
const MAX_LOGO = 5 * 1024 * 1024
const NEWS_LIMIT = 1000

type Draft = {
  name: string
  template: string
  slide_seconds: string
  refresh_seconds: string
  items_per_page: string
  color: string
  background_color: string
  footer_text_color: string
  logo_side: string
  split_left: string
  split_right: string
  split_third: string
  qr_url: string
  event: string
}

// One row of the footer news list. The id keeps each row's input in place when rows are added or removed.
type NewsItem = { id: number; text: string }

// What a save sends. Also the body kept while the change is reviewed.
type Body = {
  name: string
  template: string
  slide_seconds: number
  refresh_seconds: number
  items_per_page: number
  news: string
  color: string
  background_color: string
  footer_text_color: string
  logo_side: string
  split_left: number
  split_right: number
  split_third: number
  qr_enabled: boolean
  qr_url: string
  event: string
  youtube_sound: boolean
}

// A change waiting for the owner to confirm: the body to save, and the screens it reaches.
type Review = { body: Body; following: Screen[]; keeping: Screen[] }

// A new group starts with the classic layout, 10 seconds a slide, a 300 second refresh and 6 items.
function startDraft(group: Group | undefined): Draft {
  if (!group) {
    return {
      name: '', template: 'classic', slide_seconds: '10', refresh_seconds: '300', items_per_page: '6',
      color: '', background_color: '', footer_text_color: '', logo_side: 'left', split_left: '0', split_right: '0', split_third: '0', qr_url: '', event: '',
    }
  }
  return {
    name: group.name,
    template: group.template,
    slide_seconds: String(group.slide_seconds),
    refresh_seconds: String(group.refresh_seconds),
    items_per_page: String(group.items_per_page),
    color: group.color,
    background_color: group.background_color,
    footer_text_color: group.footer_text_color,
    logo_side: group.logo_side,
    split_left: String(group.split_left),
    split_right: String(group.split_right),
    split_third: String(group.split_third),
    qr_url: group.qr_url,
    event: group.event,
  }
}

// The saved news, one row per line.
function startNews(group: Group | undefined): NewsItem[] {
  return (group?.news ?? '')
    .split('\n')
    .filter((line) => line.trim() !== '')
    .map((text, i) => ({ id: i + 1, text }))
}

function dialogTitle(group: Group | undefined) {
  return group ? t('Edit screen group') : t('New screen group')
}

// New or edit screen group, in a form dialog. The templates load first.
// The layout, timing and branding here are what screens use when they turn on group settings.
export default function GroupDialog({ group, onSaved, onClose }: { group?: Group; onSaved: (g: Group) => void; onClose: () => void }) {
  const templates = useLoad<Template[]>('/admin/templates')
  if (!templates.data) {
    // Same size as the loaded form, so the dialog does not jump when the templates arrive.
    return (
      <Dialog
        open
        wide
        title={dialogTitle(group)}
        onClose={onClose}
        footer={
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
        }
      >
        <LoadMessage state={templates} />
      </Dialog>
    )
  }
  return <GroupForm group={group} templates={templates.data} onSaved={onSaved} onClose={onClose} />
}

function GroupForm({ group, templates, onSaved, onClose }: { group?: Group; templates: Template[]; onSaved: (g: Group) => void; onClose: () => void }) {
  const [draft, setDraft] = useState(() => startDraft(group))
  const [news, setNews] = useState(() => startNews(group))
  // a new group is saved once; after that a retry (for example after a failed logo) edits it, not a second copy
  const [saved, setSaved] = useState<Group | undefined>(group)
  const [logo, setLogo] = useState<File>()
  const [removeLogo, setRemoveLogo] = useState(false)
  const [qrOn, setQrOn] = useState(group?.qr_enabled ?? false)
  const [soundOn, setSoundOn] = useState(group?.youtube_sound ?? false)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const sections = useLoad<Section[]>(saved ? `/admin/groups/${saved.id}/sections` : null)
  const sectionOptions = (sections.data ?? []).map((s) => ({ value: String(s.id), label: s.name }))
  const sectionCount = sectionsOf(templates, draft.template)
  // The change waiting for the owner to confirm. Null when not reviewing.
  const [review, setReview] = useState<Review | null>(null)
  const reviewRef = useRef<HTMLDivElement>(null)
  const formRef = useRef<HTMLFormElement>(null)
  const reviewing = useRef(false)
  // Focus moves to the review when it opens, and back to the form when it closes.
  // The form gets focus only after a review, so the dialog keeps its own first focus on open.
  useEffect(() => {
    if (review) {
      reviewing.current = true
      reviewRef.current?.focus()
    } else if (reviewing.current) {
      reviewing.current = false
      formRef.current?.focus()
    }
  }, [review])
  const templateName = (id: string) => templates.find((t) => t.id === id)?.name ?? id
  // False once the dialog closes. A save still waiting on the screen check must not go through after that.
  const mounted = useRef(false)
  useEffect(() => {
    mounted.current = true
    return () => {
      mounted.current = false
    }
  }, [])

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

  function changeNews(items: NewsItem[]) {
    setNews(items)
    setErrors((e) => {
      const next = { ...e }
      delete next.news
      return next
    })
    setFormError(undefined)
  }

  function pickLogo(file: File | undefined) {
    setFormError(undefined)
    setRemoveLogo(false)
    setLogo(file)
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    setFormError(undefined)
    const body: Body = {
      name: draft.name.trim(),
      template: draft.template,
      slide_seconds: Number(draft.slide_seconds),
      refresh_seconds: Number(draft.refresh_seconds),
      items_per_page: Number(draft.items_per_page),
      news: news.map((n) => n.text.trim()).filter((t) => t !== '').join('\n'),
      color: draft.color,
      background_color: draft.background_color,
      footer_text_color: draft.footer_text_color,
      logo_side: draft.logo_side,
      split_left: Number(draft.split_left),
      split_right: Number(draft.split_right),
      split_third: Number(draft.split_third),
      qr_enabled: qrOn,
      qr_url: draft.qr_url.trim(),
      event: draft.event,
      youtube_sound: soundOn,
    }
    // A template change reaches every screen that uses group settings. Those are listed before saving.
    if (saved && body.template !== saved.template) {
      // Read the screens now, so the list is current. A failed read stops the save and shows why.
      const groupId = saved.id
      try {
        const screens = (await api<Screen[]>('GET', '/admin/screens')).filter((x) => x.group_id === groupId)
        // Closed while the check ran: save nothing.
        if (!mounted.current) return
        const following = screens.filter((x) => x.use_group_settings)
        if (following.length > 0) {
          setReview({ body, following, keeping: screens.filter((x) => !x.use_group_settings) })
          setBusy(false)
          return
        }
      } catch (err) {
        setFormError(errorText(err))
        setBusy(false)
        return
      }
    }
    await commit(body)
  }

  // Saves the group, then its logo. Used by Save, and by Save on the review.
  async function commit(body: Body) {
    setBusy(true)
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
      setReview(null)
      setBusy(false)
      if (stage === 'logo') {
        setFormError(t('The group is saved, but the logo is not: {error} Save again to try the logo once more.', { error: errorText(err) }))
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
      wide
      title={dialogTitle(group)}
      onClose={onClose}
      footer={
        <>
          {formError && (
            <p className="mr-auto self-center text-sm text-red-600" role="alert">
              {formError}
            </p>
          )}
          {review ? (
            <>
              <Button variant="secondary" onClick={() => setReview(null)} disabled={busy}>
                {t('Back')}
              </Button>
              <Button onClick={() => commit(review.body)} disabled={busy}>
                {t('Save')}
              </Button>
            </>
          ) : (
            <>
              <Button data-cancel variant="secondary" onClick={onClose}>
                {t('Cancel')}
              </Button>
              <Button type="submit" form="group-form" busy={busy}>
                {t('Save')}
              </Button>
            </>
          )}
        </>
      }
    >
      <p className="ui3-muted mb-5">{t('Screens in this group can use these layout, timing and branding settings.')}</p>
      {review && (
        <div ref={reviewRef} tabIndex={-1} className="mb-5 grid gap-3 rounded-lg border border-line bg-sunken p-4 text-sm">
          <p>
            {t('Changing the template to')} <strong>{templateName(review.body.template)}</strong>{' '}
            {review.following.length === 1 ? t('changes 1 screen that uses group settings:') : t('changes {n} screens that use group settings:', { n: review.following.length })}
          </p>
          <ul>
            {review.following.map((x) => (
              <li key={x.id}>{t('{name}: {from} to {to}', { name: x.name, from: templateName(saved?.template ?? ''), to: templateName(review.body.template) })}</li>
            ))}
          </ul>
          {review.keeping.length > 0 && (
            <p className="muted">{t('Not changed. These keep their own layout: {names}.', { names: review.keeping.map((x) => x.name).join(', ') })}</p>
          )}
        </div>
      )}
      <form id="group-form" ref={formRef} tabIndex={-1} className="grid gap-6 md:grid-cols-2" onSubmit={onSubmit} noValidate style={review ? { display: 'none' } : undefined}>
        <section className="grid content-start gap-4" aria-labelledby="group-layout-title">
          <h3 id="group-layout-title" className="text-sm font-semibold text-ink">
            {t('Layout and timing')}
          </h3>
          <FormField id="group-name" label={t('Name')} required error={errors.name}>
            <TextInput id="group-name" invalid={!!errors.name} value={draft.name} onChange={(e) => set('name', e.target.value)} />
          </FormField>
          <TemplatePicker templates={templates} value={draft.template} onChange={(v) => set('template', v)} error={errors.template} />
          <FormField id="group-slide" label={t('Seconds per slide')} help={t('2 to 120')} error={errors.slide_seconds}>
            <TextInput id="group-slide" type="number" inputMode="numeric" min={2} max={120} invalid={!!errors.slide_seconds} value={draft.slide_seconds} onChange={(e) => set('slide_seconds', e.target.value)} />
          </FormField>
          <FormField id="group-refresh" label={t('Refresh every (seconds)')} help={t('How often the screen checks for new promos. 30 to 3600.')} error={errors.refresh_seconds}>
            <TextInput id="group-refresh" type="number" inputMode="numeric" min={30} max={3600} invalid={!!errors.refresh_seconds} value={draft.refresh_seconds} onChange={(e) => set('refresh_seconds', e.target.value)} />
          </FormField>
          {(draft.template === 'grid' || sectionCount > 1) && (
            <FormField id="group-items" label={t('Items per page')} help={t('Promos shown together on each page. Pages change every slide time.')} error={errors.items_per_page}>
              <Pick
                id="group-items"
                label={t('Items per page')}
                options={ITEMS_PER_PAGE.map((n) => ({ value: String(n), label: String(n) }))}
                value={draft.items_per_page}
                onChange={(v) => set('items_per_page', v)}
                invalid={!!errors.items_per_page}
              />
            </FormField>
          )}
          {sectionCount > 1 &&
            GRID_FIELDS.slice(0, sectionCount).map((key, i) => (
              <FormField
                key={key}
                id={`group-${key}`}
                label={gridLabels(sectionCount)[i]}
                help={i === 0 ? (sectionOptions.length < sectionCount ? t('Make {n} sections on the group page first. Each grid shows the promos of one section.', { n: sectionCount }) : t('Each grid shows the promos of one section.')) : undefined}
                error={errors[key]}
              >
                <Pick
                  id={`group-${key}`}
                  label={t('{grid} section', { grid: gridLabels(sectionCount)[i] })}
                  options={sectionOptions}
                  value={draft[key]}
                  onChange={(v) => set(key, v)}
                  invalid={!!errors[key]}
                />
              </FormField>
            ))}
        </section>

        <section className="grid content-start gap-4" aria-labelledby="group-look-title">
          <h3 id="group-look-title" className="text-sm font-semibold text-ink">
            {t('Look and news')}
          </h3>
          <ColorPicker
            label={t('Accent color')}
            value={draft.color}
            options={ACCENTS}
            onChange={(v) => set('color', v)}
            hint={t('Labels, badges, the footer and the progress bar use this color.')}
            error={errors.color}
          />
          <ColorPicker
            label={t('Background color')}
            value={draft.background_color}
            options={BACKGROUNDS}
            onChange={(v) => set('background_color', v)}
            hint={t('Shows behind the slides on Classic, Grid and Two grids. The text turns white or dark to read on it.')}
            error={errors.background_color}
          />
          <fieldset className="grid gap-3 rounded-lg border border-line p-4">
            <legend className="px-1 text-xs font-medium text-body">{t('Special event')}</legend>
            <FormField id="group-event" label={t('Event')} help={t("Adds a colored frame and the event's colors to every screen in this group.")} error={errors.event}>
              <Pick id="group-event" label={t('Special event')} options={EVENTS} value={draft.event} onChange={(v) => set('event', v)} invalid={!!errors.event} />
            </FormField>
          </fieldset>
          <fieldset className="grid gap-3 rounded-lg border border-line p-4">
            <legend className="px-1 text-xs font-medium text-body">{t('Logo')}</legend>
            <FormField id="group-logo-side" label={t('Logo side')} help={t('Where the logo sits in the footer.')} error={errors.logo_side}>
              <Pick id="group-logo-side" label={t('Logo side')} options={LOGO_SIDES} value={draft.logo_side} onChange={(v) => set('logo_side', v)} invalid={!!errors.logo_side} />
            </FormField>
            <FileDropzone
              label={t('Logo')}
              file={logo}
              onFile={pickLogo}
              onReject={setFormError}
              accept={LOGO_TYPES}
              acceptLabel={t('a JPEG, PNG or WebP image')}
              maxBytes={MAX_LOGO}
              maxLabel="5 MB"
              hint={t('JPEG, PNG or WebP, 5 MB or less. It shows in the footer of every screen in this group.')}
            />
            {saved?.logo && !removeLogo && !logo && (
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="ui3-muted text-xs">{t('A logo is saved for this group.')}</span>
                <Button variant="secondary" size="small" data-dirty onClick={() => setRemoveLogo(true)}>
                  {t('Remove the saved logo')}
                </Button>
              </div>
            )}
            {removeLogo && <span className="ui3-muted text-xs">{t('The saved logo is removed when you save.')}</span>}
          </fieldset>
          <fieldset className="grid gap-3 rounded-lg border border-line p-4">
            <legend className="px-1 text-xs font-medium text-body">{t('Footer')}</legend>
            <ColorPicker
              label={t('Footer text color')}
              value={draft.footer_text_color}
              options={FOOTER_TEXTS}
              onChange={(v) => set('footer_text_color', v)}
              hint={t('The news and any text in the footer.')}
              error={errors.footer_text_color}
            />
            <NewsList items={news} onChange={changeNews} error={errors.news} />
          </fieldset>
          <fieldset className="grid gap-3 rounded-lg border border-line p-4">
            <legend className="px-1 text-xs font-medium text-body">{t('QR code')}</legend>
            <Switch
              checked={qrOn}
              onChange={(on) => {
                setQrOn(on)
                setFormError(undefined)
              }}
              label={t('Show a QR code on the screens')}
            />
            <FormField id="group-qr" label={t('Link the QR code opens')} help={t('Starts with https://. Every screen in this group shows the code. Where it sits depends on the look.')} error={errors.qr_url}>
              <TextInput id="group-qr" type="url" inputMode="url" placeholder="https://" invalid={!!errors.qr_url} value={draft.qr_url} onChange={(e) => set('qr_url', e.target.value)} />
            </FormField>
          </fieldset>
          <fieldset className="grid gap-3 rounded-lg border border-line p-4">
            <legend className="px-1 text-xs font-medium text-body">{t('YouTube videos')}</legend>
            <Switch checked={soundOn} onChange={setSoundOn} label={t('Play YouTube videos with sound')} />
            <span className="ui3-muted text-xs">{t('Off: the videos play with no sound, on every screen of this group. Some browsers still block sound, and then the video plays with no sound.')}</span>
          </fieldset>
        </section>
      </form>
    </Dialog>
  )
}

// The footer news as a list: one row per item. Enter adds a row under the current one.
function NewsList({ items, onChange, error }: { items: NewsItem[]; onChange: (items: NewsItem[]) => void; error?: string }) {
  // the row to focus once it is on screen (set when a row is added)
  const focusNew = useRef<number | undefined>(undefined)
  const used = Array.from(items.map((i) => i.text.trim()).filter((t) => t !== '').join('\n')).length

  function addAfter(index: number) {
    const id = Math.max(0, ...items.map((i) => i.id)) + 1
    focusNew.current = id
    const next = [...items]
    next.splice(index + 1, 0, { id, text: '' })
    onChange(next)
  }

  function onKey(e: KeyboardEvent<HTMLInputElement>, index: number) {
    if (e.key === 'Enter') {
      e.preventDefault() // a form Enter would send the whole form
      addAfter(index)
    }
  }

  return (
    <div className="grid gap-2">
      <span className="text-xs font-medium text-body">{t('News')}</span>
      {items.length === 0 && <p className="ui3-muted text-xs">{t('No news yet.')}</p>}
      {items.length > 0 && (
        <ul className="grid gap-2">
          {items.map((item, i) => (
            <li key={item.id} className="flex items-center gap-2">
              <TextInput
                aria-label={t('News item {n}', { n: i + 1 })}
                value={item.text}
                ref={(el) => {
                  if (el && focusNew.current === item.id) {
                    el.focus()
                    focusNew.current = undefined
                  }
                }}
                onChange={(e) => onChange(items.map((x) => (x.id === item.id ? { ...x, text: e.target.value } : x)))}
                onKeyDown={(e) => onKey(e, i)}
              />
              <Button variant="ghost" size="icon" aria-label={t('Remove news item {n}', { n: i + 1 })} data-dirty onClick={() => onChange(items.filter((x) => x.id !== item.id))}>
                <X size={14} />
              </Button>
            </li>
          ))}
        </ul>
      )}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Button variant="secondary" size="small" data-dirty onClick={() => addAfter(items.length - 1)}>
          <Plus size={14} /> {t('Add news item')}
        </Button>
        <span className={`text-xs ${used > NEWS_LIMIT ? 'text-red-600' : 'ui3-muted'}`}>{t('{used} of {limit} characters', { used, limit: NEWS_LIMIT })}</span>
      </div>
      {error ? (
        <span className="text-xs text-red-600" role="alert">
          {error}
        </span>
      ) : (
        <span className="ui3-muted text-xs">{t('One item per row. They scroll along the bottom of every screen in this group.')}</span>
      )}
    </div>
  )
}
