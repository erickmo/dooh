import { FilterChips } from './FilterChips'
import { STYLES, styleOf, type Style } from '../data/styles'
import type { Template } from '../types'
import { t } from '../i18n'

// Filter for the templates by style: all of them, or the looks of one style. '' means all.
export default function StyleFilter({ templates, value, onChange }: { templates: Template[]; value: Style | ''; onChange: (s: Style | '') => void }) {
  const tabs = [
    { id: '' as Style | '', label: t('All'), count: templates.length },
    ...STYLES.map((s) => ({ id: s.id as Style | '', label: s.label, count: templates.filter((tp) => styleOf(tp.id) === s.id).length })),
  ]
  return <FilterChips label={t('Filter templates by style')} tabs={tabs} value={value} onChange={onChange} />
}
