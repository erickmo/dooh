import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Link, useLocation, useNavigate } from 'react-router';
import { ChevronDown, Gauge, HardDrive, LayoutDashboard, LogOut, Mail, Receipt, Search, User, Users, type LucideIcon } from 'lucide-react';
import { clearToken } from '../auth';
import { Drawer, Icon, useMediaQuery } from '../kit';
import Logo from './Logo';

// Page frame from the UI3 standard, for the developer console: sidebar menu, "Jump to page" search, and the account menu (Log out).
// The sidebar folds to icons on wide screens. The choice is kept in this browser.
const SIDEBAR_KEY = 'promo.console.sidebar';

type NavItem = { to: string; label: string; icon: LucideIcon };

const MENU: NavItem[] = [
  { to: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { to: '/clients', label: 'Clients', icon: Users },
  { to: '/pricing', label: 'Pricing', icon: Receipt },
  { to: '/quotas', label: 'Quotas', icon: Gauge },
  { to: '/storage', label: 'Storage', icon: HardDrive },
  { to: '/sign-up', label: 'Sign-up', icon: Mail },
];

function navActive(to: string, pathname: string) {
  return pathname === to || pathname.startsWith(`${to}/`);
}

function readCollapsed() {
  try {
    return localStorage.getItem(SIDEBAR_KEY) === 'collapsed';
  } catch {
    return false;
  }
}

export default function AppShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const [menuOpen, setMenuOpen] = useState(false);
  const [collapsed, setCollapsed] = useState(readCollapsed);
  const [query, setQuery] = useState('');
  const small = useMediaQuery('(max-width: 899px)');
  const folded = collapsed && !small;

  const q = query.trim().toLowerCase();
  const matches = q ? MENU.filter((p) => p.label.toLowerCase().includes(q)) : [];
  const current = MENU.find((p) => navActive(p.to, pathname)) ?? MENU[0];

  function toggleSidebar() {
    setCollapsed((c) => {
      try {
        localStorage.setItem(SIDEBAR_KEY, c ? 'open' : 'collapsed');
      } catch {
        // storage blocked: the choice lasts for this page view only
      }
      return !c;
    });
  }

  function jump(to: string) {
    setQuery('');
    navigate(to);
  }

  function onLogout() {
    clearToken();
    navigate('/login', { replace: true });
  }

  const sidebar = (onNavigate?: () => void) => (
    <>
      <div className="ui3-brand">
        <span className="ui3-brand__mark" aria-hidden="true">
          <Logo height={22} />
        </span>
        <span className="ui3-brand__text">
          <span>Promo Display</span>
          <small>Developer console</small>
        </span>
      </div>
      <nav className="ui3-nav" aria-label="Main menu">
        <div className="ui3-nav__group">
          {MENU.map((item) => (
            <Link key={item.to} to={item.to} title={item.label} aria-label={item.label} onClick={onNavigate} aria-current={navActive(item.to, pathname) ? 'page' : undefined}>
              <span className="ui3-nav__icon">
                <item.icon size={16} />
              </span>
              <span>{item.label}</span>
            </Link>
          ))}
        </div>
      </nav>
      <div className="mt-auto border-t border-line p-3">
        <button type="button" onClick={onLogout} className="flex w-full items-center gap-3 rounded-md px-3 py-2 text-left text-sm text-body hover:bg-sunken">
          <span className="ui3-nav__icon">
            <LogOut size={16} />
          </span>
          <span>Log out</span>
        </button>
      </div>
    </>
  );

  return (
    <div className={folded ? 'ui3-shell ui3-shell--collapsed' : 'ui3-shell'}>
      {!small && <aside className="ui3-sidebar" aria-label="Sidebar">{sidebar()}</aside>}
      <Drawer open={small && menuOpen} onClose={() => setMenuOpen(false)} title="Promo Display" side="left">
        <div className="ui3-sidebar ui3-sidebar--drawer">{sidebar(() => setMenuOpen(false))}</div>
      </Drawer>
      <div className="ui3-main">
        <header className="ui3-topbar">
          <div className="ui3-topbar__left">
            <button type="button" className="ui3-btn ui3-btn--secondary ui3-btn--icon ui3-menu-btn" aria-label="Open menu" onClick={() => setMenuOpen(true)}>
              <Icon name="menu" size={16} />
            </button>
            {!small && (
              <button
                type="button"
                className="ui3-btn ui3-btn--secondary ui3-btn--icon"
                aria-label={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                aria-expanded={!collapsed}
                title={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                onClick={toggleSidebar}
              >
                <Icon name={collapsed ? 'right' : 'left'} size={16} />
              </button>
            )}
            <span className="ui3-topbar__title" aria-current="page">
              {current.label}
            </span>
          </div>
          <div className="ui3-topbar__right">
            <div className="jump">
              <label className="ui3-topsearch">
                <Search size={14} aria-hidden="true" />
                <span className="ui3-sr-only">Jump to page</span>
                <input
                  type="search"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && matches[0]) jump(matches[0].to);
                    if (e.key === 'Escape') setQuery('');
                  }}
                  placeholder="Jump to page"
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
            <AccountMenu onLogout={onLogout} />
          </div>
        </header>
        {children}
      </div>
    </div>
  );
}

function AccountMenu({ onLogout }: { onLogout: () => void }) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  // Closes on a click outside the menu, or on Escape.
  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      if (!ref.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false);
    };
    document.addEventListener('mousedown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  return (
    <div className="ui3-user" ref={ref}>
      <button type="button" className="ui3-user__btn" aria-label="Account menu" aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen((o) => !o)}>
        <span className="ui3-avatar" aria-hidden="true">
          <User size={16} />
        </span>
        <span className="ui3-user__meta">
          <strong>Developer</strong>
        </span>
        <ChevronDown size={16} aria-hidden="true" />
      </button>
      {open && (
        <div className="ui3-user__menu" role="menu">
          <button role="menuitem" type="button" className="danger" onClick={onLogout}>
            <LogOut size={16} aria-hidden="true" />
            Log out
          </button>
        </div>
      )}
    </div>
  );
}
