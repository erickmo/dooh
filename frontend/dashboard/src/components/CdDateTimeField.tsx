import { X } from 'lucide-react'
import { Field } from './ui'
import '../styles/cd-content.css'
import { t } from '../i18n'

// One day and time, picked with the browser's own picker. The value is YYYY-MM-DDTHH:MM (or empty), as the API expects.
export default function CdDateTimeField({ label, hint, value, min, onChange }: { label: string; hint?: string; value: string; min?: string; onChange: (value: string) => void }) {
  return (
    <Field label={label} hint={hint}>
      <span className="cd-date">
        <input
          className="ctl cd-date-input"
          type="datetime-local"
          value={value}
          min={min}
          onChange={(e) => onChange(e.target.value)}
          onClick={(e) => {
            // open the picker on a click anywhere in the box, not only on the small icon
            try {
              e.currentTarget.showPicker()
            } catch {
              // not allowed here (old browser): the icon still opens it
            }
          }}
        />
        {value && (
          <button type="button" className="cd-date-clear" aria-label={t('Clear {label}', { label: label.toLowerCase() })} onClick={() => onChange('')}>
            <X size={14} />
          </button>
        )}
      </span>
    </Field>
  )
}
