import type { SelectHTMLAttributes } from 'react';

// A plain choice list (native select). Same height and border as TextInput: both use the ui3-input class.
// For a long list that needs typing to search, use SearchableSelect.
export interface SelectInputProps extends SelectHTMLAttributes<HTMLSelectElement> {
  invalid?: boolean;
}

export function SelectInput({ invalid, className = '', children, ...rest }: SelectInputProps) {
  return (
    <select className={`ui3-input ${className}`} aria-invalid={invalid || undefined} {...rest}>
      {children}
    </select>
  );
}
