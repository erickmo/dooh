import { type ReactNode } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { clearToken, getRole } from '../auth'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { money } from '../format'
import { t } from '../i18n'
import { Fingerprint, Languages, Wallet } from 'lucide-react'
import { AppShell, Button, Icon, type ShellCrumb, type ShellNavItem } from '../kit'
import { appConfig } from '../config/app.config'
import Logo from './Logo'
import LangSwitch from './LangSwitch'
import QuotaBar from './QuotaBar'
import PasswordDialog from './PasswordDialog'
import FingerprintDialog from './FingerprintDialog'
import { NAV_GROUPS } from './navGroups'

// The client area's page frame: the UI3 kit AppShell with the TAMPILNO logo, the "Jump to page" search, the storage and
// screens chips, and the account menu (wallet, language, Change password, Fingerprint sign-in, Log out).
// Labels here are already translated (navGroups.ts translates when it loads), so they are not translated again.
const DASHBOARD: ShellNavItem = { to: '/dashboard', label: t('Dashboard'), icon: 'home', group: t('Overview') }
// Not in the menu: reached from the account menu, and found by "Jump to page".
const PASSWORD: ShellNavItem = { to: '/password', label: t('Password') }

// Owner-only items are left out of the menu for editors and viewers.
function menuItems(): ShellNavItem[] {
  const owner = getRole() === 'owner'
  return [
    DASHBOARD,
    ...NAV_GROUPS.flatMap((g) => g.items.filter((i) => !i.ownerOnly || owner).map((i) => ({ to: i.to, label: i.label, icon: i.icon, group: g.title }))),
  ]
}

function navActive(to: string, pathname: string) {
  return pathname === to || pathname.startsWith(`${to}/`)
}

// The wallet line of the account menu. It loads when the menu opens, and is left out while billing is off for the client.
function WalletRow({ onTopUp }: { onTopUp: () => void }) {
  const { data } = useLoad<{ billed: boolean; balance: number }>('/admin/billing')
  if (!data?.billed) return null
  return (
    <div className="ui3-user__row" role="none">
      <Wallet aria-hidden="true" />
      <span>
        {t('Wallet')} <strong className="ml-1 text-ink">{money(data.balance, 'IDR')}</strong>
      </span>
      <Button size="small" onClick={onTopUp}>
        {t('Top up')}
      </Button>
    </div>
  )
}

export default function ClientShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const { dialog, close: closeDialog, open: openDialog } = useDialogUrl()
  const nav = menuItems()
  const pages = [...nav, PASSWORD]
  const current = pages.find((p) => navActive(p.to, pathname)) ?? DASHBOARD
  const crumbs: ShellCrumb[] = current.group ? [{ label: current.group }, { label: current.label }] : [{ label: current.label }]

  function onLogout() {
    clearToken()
    navigate('/login', { replace: true })
  }

  return (
    <>
      <AppShell
        brandName={t('TAMPILNO')}
        brand={<Logo height={appConfig.sizes.logo} />}
        nav={nav}
        crumbs={crumbs}
        userName={t('Your account')}
        onLogout={onLogout}
        searchPages={pages}
        topbarExtra={<QuotaBar />}
        userMenuItems={(close) => (
          <>
            {getRole() === 'owner' && (
              <WalletRow
                onTopUp={() => {
                  close()
                  openDialog('top-up')
                }}
              />
            )}
            <div className="ui3-user__row" role="none">
              <Languages aria-hidden="true" />
              <span>{t('Language')}</span>
              <LangSwitch />
            </div>
            <button
              type="button"
              role="menuitem"
              onClick={() => {
                close()
                openDialog('change-password')
              }}
            >
              <Icon name="lock" size={18} />
              {t('Change password')}
            </button>
            <button
              type="button"
              role="menuitem"
              onClick={() => {
                close()
                openDialog('fingerprint')
              }}
            >
              <Fingerprint aria-hidden="true" />
              {t('Fingerprint sign-in')}
            </button>
          </>
        )}
      >
        {children}
      </AppShell>
      {dialog === 'change-password' && <PasswordDialog onClose={closeDialog} />}
      {dialog === 'fingerprint' && <FingerprintDialog onClose={closeDialog} />}
    </>
  )
}
