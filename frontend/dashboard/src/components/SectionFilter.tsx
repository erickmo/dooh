import { FilterChips } from './FilterChips'
import { sectionTag } from '../data/sections'
import type { Template } from '../types'
import { t } from '../i18n'

// Filter for the templates: all of them, or only the looks that show 1, 2 or 3 sections. 0 means all.
export default function SectionFilter({ templates, value, onChange }: { templates: Template[]; value: number; onChange: (n: number) => void }) {
  const tabs = [0, 1, 2, 3].map((n) => ({
    id: String(n),
    label: n === 0 ? t('All') : sectionTag(n),
    count: templates.filter((tp) => n === 0 || tp.sections === n).length,
  }))
  return <FilterChips label={t('Filter templates by sections')} tabs={tabs} value={String(value)} onChange={(id) => onChange(Number(id))} />
}
