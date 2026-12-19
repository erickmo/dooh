import ReactSelect, { type SingleValue } from 'react-select'
import { selectStyles } from './selectStyles'
import { t } from '../i18n'

export type Option = { value: string; label: string; disabled?: boolean }

// Searchable single-select. Use it for every dropdown. clearable lets an optional field go back to empty.
export default function Select({
  options,
  value,
  onChange,
  placeholder = t('Select…'),
  ariaLabel,
  id,
  invalid = false,
  clearable = false,
  searchable = true,
  disabled = false,
  loading = false,
  noOptionsText = t('No matches'),
}: {
  options: Option[]
  value: string
  onChange: (value: string) => void
  placeholder?: string
  ariaLabel?: string
  /** Id for the input, so a <label> can point at it. */
  id?: string
  invalid?: boolean
  clearable?: boolean
  /** Type to filter the list. Turn off for short fixed lists. Default on. */
  searchable?: boolean
  disabled?: boolean
  /** Shows a spinner in the box while the options are loading. */
  loading?: boolean
  noOptionsText?: string
}) {
  const selected = options.find((o) => o.value === value) ?? null
  return (
    <ReactSelect<Option, false>
      classNamePrefix="rs"
      styles={selectStyles}
      inputId={id}
      options={options}
      value={selected}
      onChange={(o: SingleValue<Option>) => onChange(o?.value ?? '')}
      placeholder={placeholder}
      aria-label={ariaLabel}
      aria-invalid={invalid}
      isSearchable={searchable}
      isClearable={clearable}
      isDisabled={disabled}
      isLoading={loading}
      noOptionsMessage={() => noOptionsText}
    />
  )
}
