import type { SelectHTMLAttributes } from 'react';

// A plain choice list (native select). Same height and border as TextInput: both use the ui3-input class.
// For a long list that needs typing to search, use SearchableSelect.
// size: default (40px) or small (32px). The native size attribute (visible rows) is not used here, so it is left out.
export interface SelectInputProps extends Omit<SelectHTMLAttributes<HTMLSelectElement>, 'size'> {
  size?: 'default' | 'small';
  invalid?: boolean;
}

export function SelectInput({ invalid, size = 'default', className = '', children, ...rest }: SelectInputProps) {
  return (
    <select className={`ui3-input ${size === 'small' ? 'ui3-input--small' : ''} ${className}`} aria-invalid={invalid || undefined} {...rest}>
      {children}
    </select>
  );
}
