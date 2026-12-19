export type ColorOption = { value: string; label: string }
import { t } from '../i18n'

export type ColorPickerProps = {
  /** Shown as the group's title, for example "Accent color". */
  label: string
  /** A color as #rrggbb, or "" for the first option (the default). */
  value: string
  /** The first option is the default, with value "". */
  options: ColorOption[]
  onChange: (value: string) => void
  hint?: string
  error?: string
}

// Color swatches, plus the browser's own color picker for any other color.
export default function ColorPicker({ label, value, options, onChange, hint, error }: ColorPickerProps) {
  const current = options.find((o) => o.value === value)
  const custom = value !== '' && !current
  return (
    <fieldset className="group-field">
      <legend>{label}</legend>
      <div className="color-picker" role="radiogroup" aria-label={label}>
        {options.map((o) => {
          const selected = o.value === value
          return (
            <button
              key={o.value || 'default'}
              type="button"
              role="radio"
              aria-checked={selected}
              aria-label={o.label}
              title={o.label}
              className={`swatch${o.value ? '' : ' swatch-default'}${selected ? ' selected' : ''}`}
              style={o.value ? { background: o.value } : undefined}
              onClick={() => onChange(o.value)}
            />
          )
        })}
        <label className={`swatch swatch-custom${custom ? ' selected' : ''}`} title={t('Any color')} style={custom ? { background: value } : undefined}>
          <input type="color" value={value || '#ffffff'} aria-label={t('{label}: any color', { label })} onChange={(e) => onChange(e.target.value)} />
        </label>
      </div>
      <span className="color-code small">{current ? (current.value ? `${current.label} ${current.value}` : current.label) : value}</span>
      {error ? (
        <span className="err" role="alert">{error}</span>
      ) : (
        hint && <span className="hint muted small">{hint}</span>
      )}
    </fieldset>
  )
}
