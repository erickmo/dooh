import type { InputHTMLAttributes, Ref, TextareaHTMLAttributes } from 'react';

export interface TextInputProps extends InputHTMLAttributes<HTMLInputElement> {
  invalid?: boolean;
  ref?: Ref<HTMLInputElement>;
}

export function TextInput({ invalid, className = '', ...rest }: TextInputProps) {
  return <input className={`ui3-input ${className}`} aria-invalid={invalid || undefined} {...rest} />;
}

export interface TextAreaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  invalid?: boolean;
  ref?: Ref<HTMLTextAreaElement>;
}

export function TextArea({ invalid, className = '', ...rest }: TextAreaProps) {
  return <textarea className={`ui3-input ${className}`} aria-invalid={invalid || undefined} {...rest} />;
}
