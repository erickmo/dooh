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
    <fieldset className="grid gap-2">
      <legend className="text-xs font-medium text-body">{label}</legend>
      <div className="flex flex-wrap items-center gap-2" role="radiogroup" aria-label={label}>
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
              className={`size-7 rounded-full border ${selected ? 'ring-2 ring-brand ring-offset-2' : 'border-line'} ${o.value ? '' : 'bg-[linear-gradient(135deg,#fff_49%,#cbd5e1_50%)]'}`}
              style={o.value ? { background: o.value } : undefined}
              data-dirty
              onClick={() => onChange(o.value)}
            />
          )
        })}
        <label
          className={`relative grid size-7 cursor-pointer place-items-center overflow-hidden rounded-full border border-dashed border-slate-400 text-[10px] text-muted ${custom ? 'ring-2 ring-brand ring-offset-2' : ''}`}
          title={t('Any color')}
          style={custom ? { background: value } : undefined}
        >
          +
          <input type="color" className="absolute inset-0 size-full cursor-pointer opacity-0" value={value || '#ffffff'} aria-label={t('{label}: any color', { label })} onChange={(e) => onChange(e.target.value)} />
        </label>
      </div>
      <span className="ui3-muted text-xs">{current ? (current.value ? `${current.label} ${current.value}` : current.label) : value}</span>
      {error ? (
        <span className="text-xs text-red-600" role="alert">
          {error}
        </span>
      ) : (
        hint && <span className="ui3-muted text-xs">{hint}</span>
      )}
    </fieldset>
  )
}
