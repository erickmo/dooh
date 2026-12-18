import { useState } from 'react'
import SectionFilter from './SectionFilter'
import { sectionTag } from '../data/sections'
import type { Template } from '../types'

// The template as a row of pictures, one per template. Each picture is public/thumbs/<template id>.png. A filter
// shows the looks with one, two or three sections, and each picture is tagged with its section count.
export default function TemplatePicker({ templates, value, onChange, error }: { templates: Template[]; value: string; onChange: (id: string) => void; error?: string }) {
  const [sections, setSections] = useState(0)
  const shown = templates.filter((t) => sections === 0 || t.sections === sections)
  return (
    <fieldset className="group-field">
      <legend>Template</legend>
      <SectionFilter templates={templates} value={sections} onChange={setSections} />
      <div className="template-grid" role="radiogroup" aria-label="Template">
        {shown.map((t) => {
          const selected = t.id === value
          return (
            <button
              key={t.id}
              type="button"
              role="radio"
              aria-checked={selected}
              className={`template-option${selected ? ' selected' : ''}`}
              onClick={() => onChange(t.id)}
            >
              <img src={`/thumbs/${t.id}.png`} alt="" />
              <span>{t.name}</span>
              <small className="template-tag">{sectionTag(t.sections)}</small>
            </button>
          )
        })}
      </div>
      {error && <span className="err" role="alert">{error}</span>}
    </fieldset>
  )
}
