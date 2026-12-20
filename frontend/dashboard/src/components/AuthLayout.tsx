import type { ReactNode } from 'react'
import { Icon } from '../kit'
import { t } from '../i18n'
import Logo from './Logo'

// Split sign-in screen (UI3 standard): brand panel on the left (hidden on phones), form on the right.
export default function AuthLayout({ title, subtitle, children }: { title: string; subtitle?: string; children: ReactNode }) {
  return (
    <main className="ui3-auth">
      <aside className="ui3-auth__brand" aria-hidden="true">
        <div className="ui3-brand ui3-brand--light">
          <span className="ui3-brand__mark">
            <Logo height={22} />
          </span>
          <span>Promo Display</span>
        </div>
        <div className="ui3-auth__body">
          <span className="ui3-auth__eyebrow">{t('Client area')}</span>
          <h2 className="ui3-auth__pitch">{t('Choose what each screen shows and add its promos.')}</h2>
          <p className="ui3-auth__sub">{t('Sign in to see your screen groups, screens and templates.')}</p>
        </div>
        <div className="ui3-auth__foot">
          <span>
            <Icon name="shield" size={14} />
            {t('Secure sign-in')}
          </span>
          <span>© {new Date().getFullYear()} Promo Display</span>
        </div>
      </aside>
      <section className="ui3-auth__panel">
        <div className="ui3-auth__form">
          <div className="ui3-brand ui3-brand--dark ui3-auth__mobile-brand">
            <span className="ui3-brand__mark">
              <Logo height={22} />
            </span>
            <span>Promo Display</span>
          </div>
          <div>
            <h1>{title}</h1>
            {subtitle && <p className="ui3-muted">{subtitle}</p>}
          </div>
          {children}
        </div>
      </section>
    </main>
  )
}
