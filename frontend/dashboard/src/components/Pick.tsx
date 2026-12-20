import { SearchableSelect, useDialogGuard } from '../kit'

// A single-choice list from the kit's searchable select. Clearing it gives '' (no choice).
// The list opens in a portal, so the change is marked here, not by the dialog.
export default function Pick({ id, options, value, onChange, invalid, label }: { id: string; options: { value: string; label: string }[]; value: string; onChange: (v: string) => void; invalid?: boolean; label: string }) {
  const { markChanged } = useDialogGuard()
  return (
    <SearchableSelect
      id={id}
      options={options}
      value={value || null}
      clearable={false}
      invalid={invalid}
      placeholder={label}
      onChange={(v) => {
        markChanged()
        onChange(typeof v === 'string' ? v : (v?.[0] ?? ''))
      }}
    />
  )
}
