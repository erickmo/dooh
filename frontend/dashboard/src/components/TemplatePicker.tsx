import { useState } from 'react'
import SectionFilter from './SectionFilter'
import { TplThumb } from './TplPreviewDialog'
import { sectionTag } from '../data/sections'
import type { Template } from '../types'
import { t } from '../i18n'

// The template as a row of pictures, one per template. Each picture is public/thumbs/<template id>.webp, or a drawn box when there is none. A filter
// shows the looks with one, two or three sections, and each picture is tagged with its section count.
export default function TemplatePicker({ templates, value, onChange, error }: { templates: Template[]; value: string; onChange: (id: string) => void; error?: string }) {
  const [sections, setSections] = useState(0)
  const shown = templates.filter((tpl) => sections === 0 || tpl.sections === sections)
  return (
    <fieldset className="grid gap-3">
      <legend className="mb-1 text-xs font-medium text-body">{t('Template')}</legend>
      <SectionFilter templates={templates} value={sections} onChange={setSections} />
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4" role="radiogroup" aria-label={t('Template')}>
        {shown.map((tpl) => {
          const selected = tpl.id === value
          return (
            <button
              key={tpl.id}
              type="button"
              role="radio"
              aria-checked={selected}
              className={`grid gap-1.5 rounded-lg border bg-surface p-2 text-left text-xs transition-colors ${selected ? 'border-brand ring-2 ring-brand/30' : 'border-line hover:border-slate-300'}`}
              data-dirty
              onClick={() => onChange(tpl.id)}
            >
              <TplThumb t={tpl} />
              <span className="font-medium text-ink">{tpl.name}</span>
              <small className="text-muted">{sectionTag(tpl.sections)}</small>
            </button>
          )
        })}
      </div>
      {error && (
        <span className="text-xs text-red-600" role="alert">
          {error}
        </span>
      )}
    </fieldset>
  )
}
