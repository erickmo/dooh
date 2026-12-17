import { X } from 'lucide-react'
import { Field } from './ui'
import '../styles/cd-content.css'

// One day, picked with the browser's own calendar. The value stays YYYY-MM-DD (or empty), as the API expects:
// the server keeps only the day, so there is no time part.
export default function CdDateField({ label, hint, value, min, onChange }: { label: string; hint?: string; value: string; min?: string; onChange: (value: string) => void }) {
  return (
    <Field label={label} hint={hint}>
      <span className="cd-date">
        <input
          className="ctl cd-date-input"
          type="date"
          value={value}
          min={min}
          onChange={(e) => onChange(e.target.value)}
          onClick={(e) => {
            // open the calendar on a click anywhere in the box, not only on the small icon
            try {
              e.currentTarget.showPicker()
            } catch {
              // not allowed here (old browser): the icon still opens it
            }
          }}
        />
        {value && (
          <button type="button" className="cd-date-clear" aria-label={`Clear ${label.toLowerCase()}`} onClick={() => onChange('')}>
            <X size={14} />
          </button>
        )}
      </span>
    </Field>
  )
}
