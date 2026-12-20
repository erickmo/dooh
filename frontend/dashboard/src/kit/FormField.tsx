import type { ReactNode } from 'react';
import { Icon } from './Icon';

// Wraps one input with its label, help text and error. Every input in the kit uses this.
export interface FormFieldProps {
  id: string;
  label: string;
  required?: boolean;
  help?: string;
  error?: string;
  span?: 1 | 2;
  children: ReactNode;
}

export function FormField({ id, label, required, help, error, span, children }: FormFieldProps) {
  return (
    <div className={`ui3-field${span === 2 ? ' ui3-span-2' : ''}`}>
      <label className="ui3-field__label" htmlFor={id}>
        {label}
        {required && <span className="ui3-field__req" aria-hidden="true">*</span>}
      </label>
      {children}
      {error ? (
        <span className="ui3-field__error" role="alert"><Icon name="alert" size={13} />{error}</span>
      ) : (
        help && <span className="ui3-field__help" id={`${id}-help`}>{help}</span>
      )}
    </div>
  );
}
