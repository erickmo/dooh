import { SearchableSelect } from '../kit'

// A single-choice list from the kit's searchable select. Clearing it gives '' (no choice).
export default function Pick({ id, options, value, onChange, invalid, label }: { id: string; options: { value: string; label: string }[]; value: string; onChange: (v: string) => void; invalid?: boolean; label: string }) {
  return <SearchableSelect id={id} options={options} value={value || null} clearable={false} invalid={invalid} placeholder={label} onChange={(v) => onChange(typeof v === 'string' ? v : (v?.[0] ?? ''))} />
}
