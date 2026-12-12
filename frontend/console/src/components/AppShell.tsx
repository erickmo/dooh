import type { ReactNode } from 'react'
import { NavLink, useNavigate } from 'react-router'
import { LogOut } from 'lucide-react'
import { clearToken } from '../auth'
import { NAV_GROUPS } from './navGroups'

// Top bar layout from ui2 (components/AppShell.tsx, "Top bar layout (no sidebar)"). Removed: the ERP-only parts
// (command palette, notifications, company scope, account menu). Every menu item sits in the bar.
const ITEMS = NAV_GROUPS.flatMap((group) => group.items)

export default function AppShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate()

  function onLogout() {
    clearToken()
    navigate('/login', { replace: true })
  }

  return (
    <div className="frame">
      <div className="app-hero">
        <header className="app-head app-on-purple">
          <NavLink to="/clients" className="app-logo" aria-label="Home">
            <span className="logo-text">Promo Display console</span>
          </NavLink>
          <nav className="app-nav" aria-label="Main">
            {ITEMS.map((item) => (
              <NavLink key={item.to} to={item.to} title={item.label} className={({ isActive }) => (isActive ? 'active' : '')}>
                <span>{item.label}</span>
              </NavLink>
            ))}
          </nav>
          <div className="top-actions">
            <button type="button" className="btn-outline" onClick={onLogout}>
              <LogOut size={16} />
              <span>Log out</span>
            </button>
          </div>
        </header>
      </div>
      <main className="main">{children}</main>
    </div>
  )
}
