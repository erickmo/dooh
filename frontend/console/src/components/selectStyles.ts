import type { StylesConfig } from 'react-select'

// react-select injects its own styles after pages.css, so the look lives here, not in CSS.
// Control matches the text inputs (.ctl): 44px tall, 12px radius, 1px --line border, brand focus ring.
// Menu and options match the date picker popup: 12px radius, same shadow, brand selection.
export const selectStyles: StylesConfig<{ value: string; label: string }, boolean> = {
  control: (base, state) => ({
    ...base,
    minHeight: 40,
    borderRadius: 12,
    borderColor: state.isFocused ? 'var(--brand)' : 'var(--line)',
    boxShadow: state.isFocused ? '0 0 0 2px var(--brand-light)' : 'none',
    '&:hover': { borderColor: state.isFocused ? 'var(--brand)' : 'var(--ink-3)' },
  }),
  valueContainer: (base) => ({ ...base, padding: '2px 12px' }),
  menu: (base) => ({
    ...base,
    zIndex: 50,
    marginTop: 4,
    borderRadius: 12,
    overflow: 'hidden',
    boxShadow: 'var(--shadow-menu)',
  }),
  option: (base, state) => ({
    ...base,
    padding: '10px 12px',
    fontSize: 'calc(14px * var(--text-scale))',
    cursor: 'pointer',
    background: state.isSelected ? 'var(--brand)' : state.isFocused ? 'var(--brand-soft)' : 'var(--surface)',
    color: state.isSelected ? 'var(--surface)' : 'var(--ink)',
  }),
}
