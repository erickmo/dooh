import type { AnchorHTMLAttributes, ButtonHTMLAttributes, ReactNode } from 'react';
import { Link } from 'react-router';
import { t } from '../i18n';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
  // default: 40px tall. small: 32px tall. iconOnly: a square button (same height as its size), for a single icon.
  size?: 'default' | 'small';
  iconOnly?: boolean;
  busy?: boolean;
}

// One place that builds the button classes, so a button and a link-button look the same.
function buttonClass(variant: NonNullable<ButtonProps['variant']>, size: NonNullable<ButtonProps['size']>, iconOnly: boolean, className: string) {
  return ['ui3-btn', variant !== 'primary' && `ui3-btn--${variant}`, size !== 'default' && `ui3-btn--${size}`, iconOnly && 'ui3-btn--icon', className].filter(Boolean).join(' ');
}

export function Button({ variant = 'primary', size = 'default', iconOnly = false, busy, className = '', children, disabled, ...rest }: ButtonProps) {
  // type="button" by default: a button inside a form does not submit unless the caller passes type="submit".
  return (
    <button type="button" className={buttonClass(variant, size, iconOnly, className)} disabled={disabled || busy} aria-busy={busy || undefined} {...rest}>
      {busy ? t('Please wait…') : children}
    </button>
  );
}

// A link that looks like a Button. Give `to` for an address in this app (a router link), or `href` for any other address. Not both.
type ButtonLinkBase = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href'> & {
  variant?: ButtonProps['variant'];
  size?: ButtonProps['size'];
  iconOnly?: boolean;
  className?: string;
  children?: ReactNode;
};
export type ButtonLinkProps = ButtonLinkBase & ({ to: string; href?: never } | { href: string; to?: never });

export function ButtonLink({ variant = 'primary', size = 'default', iconOnly = false, to, href, className = '', children, ...rest }: ButtonLinkProps) {
  const cls = buttonClass(variant, size, iconOnly, className);
  if (to !== undefined) return <Link to={to} className={cls} {...rest}>{children}</Link>;
  return <a href={href} className={cls} {...rest}>{children}</a>;
}
