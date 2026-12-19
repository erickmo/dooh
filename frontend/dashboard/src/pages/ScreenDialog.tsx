import { useState, type FormEvent } from 'react'
import { Clock, Monitor, Ruler } from 'lucide-react'
import Select from '../components/Select'
import Dialog from '../components/Dialog'
import Switch from '../components/Switch'
import TemplatePicker from '../components/TemplatePicker'
import { LoadMessage } from '../components/AsyncCard'
import { Field } from '../components/ui'
import { api, ApiError, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { sectionsOf } from '../data/sections'
import type { Group, Screen, Template } from '../types'
import '../styles/bn-banner.css'
import '../styles/cd-content.css'
import { t } from '../i18n'

// Screen size presets. Custom shows the width and height fields.
const SIZES: { value: string; label: string; size?: [number, number] }[] = [
  { value: '1920x1080', label: t('Wide (1920 × 1080)'), size: [1920, 1080] },
  { value: '1080x1920', label: t('Tall (1080 × 1920)'), size: [1080, 1920] },
  { value: 'custom', label: t('Custom size (type it below)') },
]

// Promos per page for the grid template.
const ITEMS_PER_PAGE = [1, 2, 3, 4, 6, 8, 9, 12]

type Draft = {
  name: string
  size: string
  width: string
  height: string
  group_id: string
  // on: the group's template and timing are used; the fields for them are hidden
  inherit: boolean
  template: string
  slide_seconds: string
  refresh_seconds: string
  items_per_page: string
}

// A new screen starts in the given group (or the first group), with the group's settings on, and the first template.
function startDraft(screen: Screen | undefined, templates: Template[], groups: Group[], groupId: number | undefined): Draft {
  if (!screen) {
    return {
      name: '',
      size: '1920x1080',
      width: '1920',
      height: '1080',
      group_id: String(groupId ?? groups[0]?.id ?? ''),
      inherit: true,
      template: templates[0]?.id ?? '',
      slide_seconds: '5',
      refresh_seconds: '300',
      items_per_page: '6',
    }
  }
  const preset = SIZES.find((p) => p.size?.[0] === screen.width && p.size?.[1] === screen.height)
  // the screen's own layout and timing, not the group's: they come back when the switch is turned off
  const own = screen.own_settings
  return {
    name: screen.name,
    size: preset?.value ?? 'custom',
    width: String(screen.width),
    height: String(screen.height),
    group_id: String(screen.group_id),
    inherit: screen.use_group_settings,
    template: own.template,
    slide_seconds: String(own.slide_seconds),
    refresh_seconds: String(own.refresh_seconds),
    items_per_page: String(own.items_per_page),
  }
}

// New or edit screen, in a form dialog. The groups and templates load first.
// groupId preselects the group (used from a group's page).
export default function ScreenDialog({ screen, groupId, onSaved, onClose }: { screen?: Screen; groupId?: number; onSaved: (s: Screen) => void; onClose: () => void }) {
  const templates = useLoad<Template[]>('/admin/templates')
  const groups = useLoad<Group[]>('/admin/groups')
  if (!templates.data || !groups.data) {
    return (
      <Dialog open title={screen ? t('Edit screen') : t('New screen')} onDismiss={onClose} size="lg">
        <LoadMessage state={!templates.data ? templates : groups} failText={!templates.data ? t('Could not load the templates.') : t('Could not load the groups.')} />
        <div className="dialog-actions">
          <button type="button" className="btn-outline" data-cancel onClick={onClose}>{t('Cancel')}</button>
        </div>
      </Dialog>
    )
  }
  return <ScreenForm screen={screen} groupId={groupId} templates={templates.data} groups={groups.data} onSaved={onSaved} onClose={onClose} />
}

function ScreenForm({
  screen,
  groupId,
  templates,
  groups,
  onSaved,
  onClose,
}: {
  screen?: Screen
  groupId?: number
  templates: Template[]
  groups: Group[]
  onSaved: (s: Screen) => void
  onClose: () => void
}) {
  const [draft, setDraft] = useState(() => startDraft(screen, templates, groups, groupId))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const selectedGroup = groups.find((g) => String(g.id) === draft.group_id)

  // Typing clears the old error, so the message does not stay after the fix.
  const set = (key: Exclude<keyof Draft, 'inherit'>, value: string) => {
    setDraft((d) => ({ ...d, [key]: value }))
    setErrors((e) => {
      const next = { ...e }
      delete next[key]
      return next
    })
    setFormError(undefined)
  }

  function setInherit(on: boolean) {
    setDraft((d) => ({ ...d, inherit: on }))
    setFormError(undefined)
  }

  // A preset fills in the width and height. Custom keeps whatever is typed.
  function pickSize(value: string) {
    const preset = SIZES.find((p) => p.value === value)
    setErrors((e) => {
      const next = { ...e }
      delete next.width
      delete next.height
      return next
    })
    setDraft((d) => (preset?.size ? { ...d, size: value, width: String(preset.size[0]), height: String(preset.size[1]) } : { ...d, size: value }))
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    setFormError(undefined)
    // Always the screen's own layout and timing. With group settings on, the screen shows the group's instead.
    // The timing fields are hidden then, so the saved own timing is sent: a half-typed hidden value cannot cause a save error nobody can see.
    const kept = screen?.own_settings ?? { slide_seconds: 5, refresh_seconds: 300, items_per_page: 6 }
    const body = {
      name: draft.name.trim(),
      width: Number(draft.width),
      height: Number(draft.height),
      group_id: draft.group_id ? Number(draft.group_id) : null,
      use_group_settings: draft.inherit,
      template: draft.template,
      slide_seconds: draft.inherit ? kept.slide_seconds : Number(draft.slide_seconds),
      refresh_seconds: draft.inherit ? kept.refresh_seconds : Number(draft.refresh_seconds),
      items_per_page: draft.inherit ? kept.items_per_page : Number(draft.items_per_page),
    }
    try {
      const saved = screen
        ? await api<Screen>('PUT', `/admin/screens/${screen.id}`, body)
        : await api<Screen>('POST', '/admin/screens', body)
      onSaved(saved)
    } catch (err) {
      if (err instanceof ApiError && Object.keys(err.fields).length > 0) setErrors(err.fields)
      else setFormError(errorText(err))
      setBusy(false)
    }
  }

  return (
    <Dialog open title={screen ? t('Edit screen') : t('New screen')} description={t('Fill in what the screen needs. Fields marked * are needed.')} onDismiss={onClose} size="lg">
      <form id="screen-form" className="cd-form" onSubmit={onSubmit} noValidate>
        <fieldset className="cd-section">
          <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><Monitor size={16} /></span>{t('The screen')}</legend>
          <div className="cd-grid">
            <Field label={t('Name')} required error={errors.name}>
              <input className="ctl" value={draft.name} placeholder={t('For example Lobby screen')} onChange={(e) => set('name', e.target.value)} />
            </Field>
            <Field label={t('Group')} required error={errors.group_id} hint={t('The screen shows this group’s promo slides. Its logo, colours and news always come from the group.')}>
              <Select
                options={groups.map((g) => ({ value: String(g.id), label: g.name }))}
                value={draft.group_id}
                onChange={(v) => set('group_id', v)}
                placeholder={t('Pick one')}
                ariaLabel={t('Group')}
                invalid={!!errors.group_id}
              />
            </Field>
            {groups.length === 0 && (
              <div className="field full">
                <p className="alert alert-warning">
                  {t('A screen needs a screen group.')} <a href="/groups?dialog=new-group" target="_blank" rel="noopener noreferrer">{t('Add a screen group')}</a> {t('in a new tab. Then reload this page. The screen form opens again by itself.')}
                </p>
              </div>
            )}
            {screen && screen.shown_section_id !== 0 && draft.group_id !== String(screen.group_id) && (
              <div className="field full">
                <p className="alert alert-warning">{t('Moving this screen to another group clears its section. It will show every section of the new group.')}</p>
              </div>
            )}
          </div>
        </fieldset>

        <fieldset className="cd-section">
          <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><Ruler size={16} /></span>{t('Size')}</legend>
          <div className="cd-grid">
            <Field label={t('Screen size')} error={errors.width ?? errors.height}>
              <Select options={SIZES} value={draft.size} onChange={pickSize} searchable={false} ariaLabel={t('Screen size')} invalid={!!(errors.width ?? errors.height)} />
            </Field>
            {draft.size === 'custom' && (
              <>
                <Field label={t('Width (pixels)')} hint="320 to 7680" error={errors.width}>
                  <input className="ctl" type="number" inputMode="numeric" value={draft.width} onChange={(e) => set('width', e.target.value)} />
                </Field>
                <Field label={t('Height (pixels)')} hint="320 to 4320" error={errors.height}>
                  <input className="ctl" type="number" inputMode="numeric" value={draft.height} onChange={(e) => set('height', e.target.value)} />
                </Field>
              </>
            )}
          </div>
        </fieldset>

        <fieldset className="cd-section">
          <legend className="cd-legend"><span className="cd-legend-icon" aria-hidden="true"><Clock size={16} /></span>{t('Template and timing')}</legend>
          <div className="cd-grid">
            <div className="field full bn-show-time">
              <span>{t('Group settings')}</span>
              <Switch checked={draft.inherit} onChange={setInherit} label={t('Use group settings')} />
              <span className="hint muted small">
                {draft.inherit
                  ? selectedGroup
                    ? t('Template and timing come from the group “{group}”. Change them on the group page.', { group: selectedGroup.name })
                    : t('Template and timing come from the group. Change them on the group page.')
                  : t('Turn on to use the group’s template and timing. Turn off to set this screen’s own.')}{' '}
                {t('The logo, colours and news always come from the group.')}
              </span>
            </div>
            {!draft.inherit && (
              <>
                <div className="field full">
                  <TemplatePicker templates={templates} value={draft.template} onChange={(v) => set('template', v)} error={errors.template} />
                </div>
                <Field label={t('Seconds per slide')} hint={t('2 to 120')} error={errors.slide_seconds}>
                  <input className="ctl" type="number" inputMode="numeric" value={draft.slide_seconds} onChange={(e) => set('slide_seconds', e.target.value)} />
                </Field>
                <Field label={t('Refresh every (seconds)')} hint={t('How often the screen checks for new promos. 30 to 3600.')} error={errors.refresh_seconds}>
                  <input className="ctl" type="number" inputMode="numeric" value={draft.refresh_seconds} onChange={(e) => set('refresh_seconds', e.target.value)} />
                </Field>
                {(draft.template === 'grid' || sectionsOf(templates, draft.template) > 1) && (
                  <Field label={t('Items per page')} hint={t('Promos shown together on each page. Pages change every slide time.')} error={errors.items_per_page}>
                    <Select
                      options={ITEMS_PER_PAGE.map((n) => ({ value: String(n), label: String(n) }))}
                      value={draft.items_per_page}
                      onChange={(v) => set('items_per_page', v)}
                      searchable={false}
                      ariaLabel={t('Items per page')}
                      invalid={!!errors.items_per_page}
                    />
                  </Field>
                )}
              </>
            )}
          </div>
        </fieldset>

        {formError && <p className="error cd-error" role="alert">{formError}</p>}
      </form>
      <div className="dialog-actions">
        <button type="button" className="btn-outline" data-cancel onClick={onClose}>{t('Cancel')}</button>
        <button type="submit" form="screen-form" className="btn-primary" disabled={busy || groups.length === 0}>{t('Save')}</button>
      </div>
    </Dialog>
  )
}
