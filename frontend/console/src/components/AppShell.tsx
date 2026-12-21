import { useState, type ReactNode } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { clearToken } from '../auth';
import { AppShell, Icon, type ShellCrumb, type ShellNavItem } from '../kit';
import Logo from './Logo';

// The developer console's page frame: the UI3 kit AppShell with the TAMPILNO logo, the "Jump to page" search and the account menu.
const NAV: ShellNavItem[] = [
  { to: '/dashboard', label: 'Dashboard', icon: 'home', group: 'Overview' },
  { to: '/clients', label: 'Clients', icon: 'users', group: 'Data' },
  { to: '/pricing', label: 'Pricing', icon: 'invoice', group: 'Billing' },
  { to: '/quotas', label: 'Quotas', icon: 'layout', group: 'Billing' },
  { to: '/storage', label: 'Storage', icon: 'components', group: 'Billing' },
  { to: '/sign-up', label: 'Sign-up', icon: 'mail', group: 'System' },
];

function navActive(to: string, pathname: string) {
  return pathname === to || pathname.startsWith(`${to}/`);
}

export default function ConsoleShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const current = NAV.find((p) => navActive(p.to, pathname)) ?? NAV[0];
  const crumbs: ShellCrumb[] = current.group ? [{ label: current.group }, { label: current.label }] : [{ label: current.label }];

  function onLogout() {
    clearToken();
    navigate('/login', { replace: true });
  }

  return (
    <AppShell
      brandName="TAMPILNO"
      brand={<Logo height={30} />}
      nav={NAV}
      crumbs={crumbs}
      userName="Developer"
      onLogout={onLogout}
      search={<JumpSearch />}
    >
      {children}
    </AppShell>
  );
}

// "Jump to page": type a menu name, press Enter to open the first match.
function JumpSearch() {
  const navigate = useNavigate();
  const [query, setQuery] = useState('');
  const q = query.trim().toLowerCase();
  const matches = q ? NAV.filter((p) => p.label.toLowerCase().includes(q)) : [];

  function jump(to: string) {
    setQuery('');
    navigate(to);
  }

  return (
    <div className="jump">
      <label className="ui3-topsearch">
        <Icon name="search" size={14} />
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
  );
}
