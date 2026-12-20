// A row of filter chips (UI3 chips). The chip that is on is the one picked; each shows how many items it gives.
export function FilterChips<T extends string>({ label, tabs, value, onChange }: { label: string; tabs: { id: T; label: string; count: number }[]; value: T; onChange: (id: T) => void }) {
  return (
    <div className="ui3-chips px-0 pb-0" role="group" aria-label={label}>
      {tabs.map((tab) => (
        <button key={tab.id} type="button" className="ui3-chip" aria-pressed={tab.id === value} onClick={() => onChange(tab.id)}>
          {tab.label} <span className="opacity-70">{tab.count}</span>
        </button>
      ))}
    </div>
  )
}
