import type { ButtonHTMLAttributes } from 'react';
import { t } from '../i18n';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
  size?: 'default' | 'small' | 'icon';
  busy?: boolean;
}

export function Button({ variant = 'primary', size = 'default', busy, className = '', children, disabled, ...rest }: ButtonProps) {
  const cls = ['ui3-btn', variant !== 'primary' && `ui3-btn--${variant}`, size !== 'default' && `ui3-btn--${size}`, className]
    .filter(Boolean)
    .join(' ');
  // type="button" by default: a button inside a form does not submit unless the caller passes type="submit".
  return (
    <button type="button" className={cls} disabled={disabled || busy} aria-busy={busy || undefined} {...rest}>
      {busy ? t('Please wait…') : children}
    </button>
  );
}
