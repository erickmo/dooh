import { useState, type FormEvent, type ReactNode } from 'react'
import { Clock, Monitor, Ruler } from 'lucide-react'
import Pick from '../components/Pick'
import Switch from '../components/Switch'
import TemplatePicker from '../components/TemplatePicker'
import { LoadMessage } from '../components/LoadMessage'
import { api, ApiError, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { sectionsOf } from '../data/sections'
import { priceFor, type PriceTier } from '../data/prices'
import { money } from '../format'
import type { Group, Screen, Template } from '../types'
import { Button, Dialog, FormField, NumberInput, TextInput } from '../kit'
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
      <Dialog open wide title={screen ? t('Edit screen') : t('New screen')} onClose={onClose} footer={<Button data-cancel variant="secondary" onClick={onClose}>{t('Cancel')}</Button>}>
        <LoadMessage state={!templates.data ? templates : groups} failText={!templates.data ? t('Could not load the templates.') : t('Could not load the groups.')} />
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
  // A new screen with no free or bought place stays off until it is paid for: said here, before it is made.
  const billing = useLoad<{ billed: boolean; screens: number; unused: number; billable_screens: number; default_free_screens: number; client_free_screens: number; price_tiers: PriceTier[] }>(screen ? null : '/admin/billing')
  const b = billing.data
  const needsPay = !!b?.billed && b.unused === 0 && b.screens >= b.default_free_screens + b.client_free_screens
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

  // A labelled section of the form: a legend with its icon, then the fields in two columns.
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
  const warning = (text: ReactNode) => <p className="rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900">{text}</p>

  return (
    <Dialog
      open
      wide
      title={screen ? t('Edit screen') : t('New screen')}
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button type="submit" form="screen-form" busy={busy} disabled={groups.length === 0}>
            {t('Save')}
          </Button>
        </>
      }
    >
      <p className="ui3-muted mb-5">{t('Fill in what the screen needs. Fields marked * are needed.')}</p>
      {needsPay && (
        <div className="mb-5">
          {warning(
            priceFor(b.price_tiers, b.billable_screens + 1)
              ? t('Your free screens are all in use. This screen costs {price} a month and turns on after you pay for it.', { price: money(priceFor(b.price_tiers, b.billable_screens + 1), 'IDR') })
              : t('Your free screens are all in use. This screen turns on after you pay for it.'),
          )}
        </div>
      )}
      <form id="screen-form" className="grid gap-5" onSubmit={onSubmit} noValidate>
        {section(<Monitor size={16} />, t('The screen'),
          <div className={grid}>
            <FormField id="sc-name" label={t('Name')} required error={errors.name}>
              <TextInput id="sc-name" invalid={!!errors.name} value={draft.name} placeholder={t('For example Lobby screen')} onChange={(e) => set('name', e.target.value)} />
            </FormField>
            <FormField id="sc-group" label={t('Group')} required error={errors.group_id} help={t('The screen shows this group’s promo slides. Its logo, colours and news always come from the group.')}>
              <Pick
                id="sc-group"
                label={t('Pick one')}
                options={groups.map((g) => ({ value: String(g.id), label: g.name }))}
                value={draft.group_id}
                onChange={(v) => set('group_id', v)}
                invalid={!!errors.group_id}
              />
            </FormField>
            {groups.length === 0 && (
              <div className="md:col-span-2">
                {warning(
                  <>
                    {t('A screen needs a screen group.')} <a href="/groups?dialog=new-group" target="_blank" rel="noopener noreferrer" className="ui3-link">{t('Add a screen group')}</a> {t('in a new tab. Then reload this page. The screen form opens again by itself.')}
                  </>,
                )}
              </div>
            )}
            {screen && screen.shown_section_id !== 0 && draft.group_id !== String(screen.group_id) && (
              <div className="md:col-span-2">{warning(t('Moving this screen to another group clears its section. It will show every section of the new group.'))}</div>
            )}
          </div>,
        )}

        {section(<Ruler size={16} />, t('Size'),
          <div className={grid}>
            <FormField id="sc-size" label={t('Screen size')} error={errors.width ?? errors.height}>
              <Pick id="sc-size" label={t('Screen size')} options={SIZES} value={draft.size} onChange={pickSize} invalid={!!(errors.width ?? errors.height)} />
            </FormField>
            {draft.size === 'custom' && (
              <>
                <FormField id="sc-width" label={t('Width (pixels)')} help={t('{min} to {max}', { min: 320, max: 7680 })} error={errors.width}>
                  <NumberInput id="sc-width" group={false} invalid={!!errors.width} value={draft.width} onChange={(v) => set('width', v)} />
                </FormField>
                <FormField id="sc-height" label={t('Height (pixels)')} help={t('{min} to {max}', { min: 320, max: 4320 })} error={errors.height}>
                  <NumberInput id="sc-height" group={false} invalid={!!errors.height} value={draft.height} onChange={(v) => set('height', v)} />
                </FormField>
              </>
            )}
          </div>,
        )}

        {section(<Clock size={16} />, t('Template and timing'),
          <div className={grid}>
            <div className="grid gap-2 md:col-span-2">
              <span className="text-xs font-medium text-body">{t('Group settings')}</span>
              <Switch checked={draft.inherit} onChange={setInherit} label={t('Use group settings')} />
              <span className="ui3-muted text-xs">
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
                <div className="md:col-span-2">
                  <TemplatePicker templates={templates} value={draft.template} onChange={(v) => set('template', v)} error={errors.template} />
                </div>
                <FormField id="sc-slide" label={t('Seconds per slide')} help={t('2 to 120')} error={errors.slide_seconds}>
                  <NumberInput id="sc-slide" min={2} max={120} invalid={!!errors.slide_seconds} value={draft.slide_seconds} onChange={(v) => set('slide_seconds', v)} />
                </FormField>
                <FormField id="sc-refresh" label={t('Refresh every (seconds)')} help={t('How often the screen checks for new promos. 30 to 3600.')} error={errors.refresh_seconds}>
                  <NumberInput id="sc-refresh" min={30} max={3600} invalid={!!errors.refresh_seconds} value={draft.refresh_seconds} onChange={(v) => set('refresh_seconds', v)} />
                </FormField>
                {(draft.template === 'grid' || sectionsOf(templates, draft.template) > 1) && (
                  <FormField id="sc-items" label={t('Items per page')} help={t('Promos shown together on each page. Pages change every slide time.')} error={errors.items_per_page}>
                    <Pick
                      id="sc-items"
                      label={t('Items per page')}
                      options={ITEMS_PER_PAGE.map((n) => ({ value: String(n), label: String(n) }))}
                      value={draft.items_per_page}
                      onChange={(v) => set('items_per_page', v)}
                      invalid={!!errors.items_per_page}
                    />
                  </FormField>
                )}
              </>
            )}
          </div>,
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
