import { X } from 'lucide-react'
import { FormField, TextInput } from '../kit'
import { t } from '../i18n'

// One day and time, picked with the browser's own picker. The value is YYYY-MM-DDTHH:MM (or empty), as the API expects.
export default function CdDateTimeField({ label, hint, value, min, onChange }: { label: string; hint?: string; value: string; min?: string; onChange: (value: string) => void }) {
  const id = `dt-${label.replace(/\W+/g, '-').toLowerCase()}`
  return (
    <FormField id={id} label={label} help={hint}>
      <div className="ui3-input-icon">
        <TextInput
          id={id}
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
          <button type="button" className="ui3-input-icon__toggle" aria-label={t('Clear {label}', { label: label.toLowerCase() })} data-dirty onClick={() => onChange('')}>
            <X size={14} />
          </button>
        )}
      </div>
    </FormField>
  )
}
