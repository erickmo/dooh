import type { ReactNode } from 'react'
import { Icon } from '../kit'
import { t } from '../i18n'
import Logo from './Logo'

// Sign-in screen (UI3 login layout): one centred card on a soft brand background. Brand, title, the form, then a footer line.
export default function AuthLayout({ title, subtitle, children }: { title: string; subtitle?: string; children: ReactNode }) {
  return (
    <main className="ui3-login">
      <div className="ui3-login__card">
        <div className="ui3-login__brand">
          <span className="ui3-login__mark">
            <Logo height={22} />
          </span>
          <span className="ui3-login__name">Promo Display</span>
          <span className="ui3-login__tag">{t('Client area')}</span>
          <span className="ui3-muted text-sm">{t('Choose what each screen shows and add its promos.')}</span>
          <span className="ui3-muted text-xs">{t('Sign in to see your screen groups, screens and templates.')}</span>
        </div>
        <div className="ui3-login__head">
          <h1>{title}</h1>
          {subtitle && <p className="ui3-muted">{subtitle}</p>}
        </div>
        {children}
      </div>
      <p className="ui3-login__foot">
        <Icon name="shield" size={13} />
        {t('Secure sign-in')} · © {new Date().getFullYear()} Promo Display
      </p>
    </main>
  )
}
