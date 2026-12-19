import { useEffect, useRef, useState, type ReactNode } from 'react'
import { NavLink, useNavigate } from 'react-router'
import { Gauge, HardDrive, LayoutDashboard, LogOut, Mail, Menu, Receipt, Search, User, Users, X, type LucideIcon } from 'lucide-react'
import { clearToken } from '../auth'
import Logo from './Logo'

// Sidebar and top bar from the ui1 template (ui1/desktop components/AppShell.tsx), trimmed to this console's menu.
// Top bar: "Jump to page" search, and the account menu (role, Log out).
// Messages and notifications are not in this app yet, so they are not shown.
type NavItem = { to: string; label: string; icon: LucideIcon }

const MENU: NavItem[] = [
  { to: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { to: '/clients', label: 'Clients', icon: Users },
  { to: '/pricing', label: 'Pricing', icon: Receipt },
  { to: '/quotas', label: 'Quotas', icon: Gauge },
  { to: '/storage', label: 'Storage', icon: HardDrive },
  { to: '/sign-up', label: 'Sign-up', icon: Mail },
]

export default function AppShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [menuOpen, setMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)

  const q = query.trim().toLowerCase()
  const matches = q ? MENU.filter((p) => p.label.toLowerCase().includes(q)) : []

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
            <p className="muted small">Promo Display console</p>
          </div>
          <button type="button" className="icon-btn mobile-only" onClick={() => setOpen(false)} aria-label="Close menu">
            <X size={18} />
          </button>
        </div>

        <p className="nav-label">Menu</p>
        <nav>
          {MENU.map((item) => (
            <NavLink key={item.to} to={item.to} title={item.label} className={({ isActive }) => `nav-item ${isActive ? 'active' : ''}`} onClick={() => setOpen(false)}>
              <item.icon size={18} />
              <span>{item.label}</span>
            </NavLink>
          ))}
        </nav>

        <p className="nav-label">General</p>
        <nav>
          <button type="button" className="nav-item" onClick={onLogout} title="Log out">
            <LogOut size={18} />
            <span>Log out</span>
          </button>
        </nav>
      </aside>
      {open && <button type="button" className="scrim" aria-label="Close menu" onClick={() => setOpen(false)} />}

      <main className="main">
        <header className="topbar">
          <button type="button" className="icon-btn mobile-only" onClick={() => setOpen(true)} aria-label="Open menu">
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
                placeholder="Jump to page"
                aria-label="Jump to page"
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
            <div className="user-menu" ref={menuRef}>
              <button
                type="button"
                className="user-trigger"
                aria-label="Account menu"
                aria-haspopup="menu"
                aria-expanded={menuOpen}
                onClick={() => setMenuOpen((o) => !o)}
              >
                <User size={18} />
                <span>Developer</span>
              </button>
              {menuOpen && (
                <div className="user-dropdown" role="menu">
                  <button role="menuitem" type="button" onClick={onLogout}>
                    Log out
                  </button>
                </div>
              )}
            </div>
          </div>
        </header>
        {children}
      </main>
    </div>
  )
}
