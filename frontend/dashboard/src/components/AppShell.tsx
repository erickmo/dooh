import { useEffect, useRef, useState, type ReactNode } from 'react'
import { NavLink, useNavigate } from 'react-router'
import { ChevronDown, KeyRound, LayoutDashboard, LogOut, Menu, Search, User, X } from 'lucide-react'
import { clearToken } from '../auth'
import { t } from '../i18n'
import Logo from './Logo'
import LangSwitch from './LangSwitch'
import QuotaBar from './QuotaBar'
import SidebarGroup from './SidebarGroup'
import { NAV_GROUPS } from './navGroups'
import PasswordDialog from './PasswordDialog'
import { useDialogUrl } from '../data/dialogUrl'

// Sidebar and top bar from the ui1 template (ui1/desktop components/AppShell.tsx), trimmed to this client area.
// Top bar: "Jump to page" search, and the account menu (language, Password, Log out).
// Messages and notifications are not in this app yet, so they are not shown.
const PAGES = [
  { to: '/dashboard', label: t('Dashboard') },
  ...NAV_GROUPS.flatMap((group) => group.items.map((item) => ({ to: item.to, label: item.label }))),
  { to: '/password', label: t('Password') },
]

export default function AppShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate()
  const { dialog, open: openDialog, close: closeDialog } = useDialogUrl()
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [menuOpen, setMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)

  const q = query.trim().toLowerCase()
  const matches = q ? PAGES.filter((p) => p.label.toLowerCase().includes(q)) : []

  // The account menu closes on a click outside it, or on Escape.
  useEffect(() => {
    if (!menuOpen) return
    function onDown(e: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) setMenuOpen(false)
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setMenuOpen(false)
    }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDown)
      document.removeEventListener('keydown', onKey)
    }
  }, [menuOpen])

  function jump(to: string) {
    setQuery('')
    navigate(to)
  }

  function onLogout() {
    clearToken()
    navigate('/login', { replace: true })
  }

  return (
    <div className="frame">
      <aside className={`sidebar ${open ? 'open' : ''}`}>
        <div className="sidebar-head">
          <div>
            <Logo />
            <p className="muted small">Promo Display</p>
          </div>
          <button type="button" className="icon-btn mobile-only" onClick={() => setOpen(false)} aria-label={t('Close menu')}>
            <X size={18} />
          </button>
        </div>

        <p className="nav-label">{t('Menu')}</p>
        <nav>
          <NavLink to="/dashboard" title={t('Dashboard')} className={({ isActive }) => `nav-item ${isActive ? 'active' : ''}`} onClick={() => setOpen(false)}>
            <LayoutDashboard size={18} />
            <span>{t('Dashboard')}</span>
          </NavLink>
        </nav>

        {NAV_GROUPS.map((group) => (
          <SidebarGroup key={group.title} group={group} onNavigate={() => setOpen(false)} />
        ))}

        <p className="nav-label">{t('General')}</p>
        <nav>
          <button type="button" className="nav-item" onClick={onLogout} title={t('Log out')}>
            <LogOut size={18} />
            <span>{t('Log out')}</span>
          </button>
        </nav>
      </aside>
      {open && <button type="button" className="scrim" aria-label={t('Close menu')} onClick={() => setOpen(false)} />}

      <main className="main">
        <header className="topbar">
          <button type="button" className="icon-btn mobile-only" onClick={() => setOpen(true)} aria-label={t('Open menu')}>
            <Menu size={18} />
          </button>
          <div className="jump">
            <label className="search">
              <Search size={16} />
              <input
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && matches[0]) jump(matches[0].to)
                  if (e.key === 'Escape') setQuery('')
                }}
                placeholder={t('Jump to page')}
                aria-label={t('Jump to page')}
              />
            </label>
            {matches.length > 0 && (
              <ul className="jump-list">
                {matches.map((p) => (
                  <li key={p.to}>
                    <button type="button" onClick={() => jump(p.to)}>
                      {p.label}
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </div>
          <div className="top-actions">
            <QuotaBar />
            <div className="user-menu" ref={menuRef}>
              <button
                type="button"
                className="user-trigger"
                aria-label={t('Account menu')}
                aria-haspopup="menu"
                aria-expanded={menuOpen}
                onClick={() => setMenuOpen((o) => !o)}
              >
                <span className="avatar" aria-hidden="true">
                  <User size={18} />
                </span>
                <span className="user-trigger-label">{t('Your account')}</span>
                <ChevronDown size={16} className="user-trigger-chev" aria-hidden="true" />
              </button>
              {menuOpen && (
                <div className="user-dropdown" role="menu">
                  <p className="dropdown-head">{t('Your account')}</p>
                  <div className="dropdown-lang" role="none">
                    <LangSwitch />
                  </div>
                  <button
                    role="menuitem"
                    type="button"
                    onClick={() => {
                      setMenuOpen(false)
                      openDialog('change-password')
                    }}
                  >
                    <KeyRound size={16} aria-hidden="true" />
                    {t('Change password')}
                  </button>
                  <button role="menuitem" type="button" className="danger" onClick={onLogout}>
                    <LogOut size={16} aria-hidden="true" />
                    {t('Log out')}
                  </button>
                </div>
              )}
            </div>
          </div>
        </header>
        {children}
      </main>
      {dialog === 'change-password' && <PasswordDialog onClose={closeDialog} />}
    </div>
  )
}
