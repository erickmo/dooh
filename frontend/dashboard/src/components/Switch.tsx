// On/off toggle. Use it for on/off choices, not a checkbox.
export default function Switch({ checked, onChange, label, disabled = false }: { checked: boolean; onChange: (next: boolean) => void; label: string; disabled?: boolean }) {
  return (
    <button type="button" data-dirty role="switch" aria-checked={checked} disabled={disabled} className="flex items-center gap-3 text-left text-sm text-body disabled:opacity-50" onClick={() => onChange(!checked)}>
      <span className={`relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors ${checked ? 'bg-brand' : 'bg-slate-300'}`} aria-hidden="true">
        <span className={`inline-block size-4 rounded-full bg-white shadow transition-transform ${checked ? 'translate-x-4' : 'translate-x-0.5'}`} />
      </span>
      <span>{label}</span>
    </button>
  )
}
