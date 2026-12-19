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
    <fieldset className="group-field">
      <legend>{t('Template')}</legend>
      <SectionFilter templates={templates} value={sections} onChange={setSections} />
      <div className="template-grid" role="radiogroup" aria-label={t('Template')}>
        {shown.map((tpl) => {
          const selected = tpl.id === value
          return (
            <button
              key={tpl.id}
              type="button"
              role="radio"
              aria-checked={selected}
              className={`template-option${selected ? ' selected' : ''}`}
              onClick={() => onChange(tpl.id)}
            >
              <TplThumb t={tpl} />
              <span>{tpl.name}</span>
              <small className="template-tag">{sectionTag(tpl.sections)}</small>
            </button>
          )
        })}
      </div>
      {error && <span className="err" role="alert">{error}</span>}
    </fieldset>
  )
}
