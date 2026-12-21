import { useState, type ReactNode } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { clearToken, getRole } from '../auth'
import { useDialogUrl } from '../data/dialogUrl'
import { t } from '../i18n'
import { AppShell, Icon, type ShellCrumb, type ShellNavItem } from '../kit'
import Logo from './Logo'
import LangSwitch from './LangSwitch'
import QuotaBar from './QuotaBar'
import PasswordDialog from './PasswordDialog'
import { NAV_GROUPS } from './navGroups'

// The client area's page frame: the UI3 kit AppShell with the TAMPILNO logo, the "Jump to page" search, the storage and
// screens chips, and the account menu (language, Change password, Log out).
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
        brand={<Logo height={30} />}
        nav={nav}
        crumbs={crumbs}
        userName={t('Your account')}
        onLogout={onLogout}
        search={<JumpSearch pages={pages} />}
        topbarExtra={<QuotaBar />}
        userMenuItems={(close) => (
          <>
            <div className="dropdown-lang" role="none">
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
              <Icon name="lock" size={14} />
              {t('Change password')}
            </button>
          </>
        )}
      >
        {children}
      </AppShell>
      {dialog === 'change-password' && <PasswordDialog onClose={closeDialog} />}
    </>
  )
}

// "Jump to page": type a page name, press Enter to open the first match.
function JumpSearch({ pages }: { pages: ShellNavItem[] }) {
  const navigate = useNavigate()
  const [query, setQuery] = useState('')
  const q = query.trim().toLowerCase()
  const matches = q ? pages.filter((p) => p.label.toLowerCase().includes(q)) : []

  function jump(to: string) {
    setQuery('')
    navigate(to)
  }

  return (
    <div className="jump">
      <label className="ui3-topsearch">
        <Icon name="search" size={14} />
        <span className="ui3-sr-only">{t('Jump to page')}</span>
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && matches[0]) jump(matches[0].to)
            if (e.key === 'Escape') setQuery('')
          }}
          placeholder={t('Jump to page')}
        />
      </label>
      {matches.length > 0 && (
        <ul className="ui3-user__menu jump-list" role="menu">
          {matches.map((p) => (
            <li key={p.to}>
              <button type="button" role="menuitem" onClick={() => jump(p.to)}>
                {p.label}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
