import { createContext, Fragment, useContext, useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { Link, useLocation } from 'react-router';
import { t } from '../i18n';
import { Button } from './Button';
import { Drawer } from './Drawer';
import { Icon } from './Icon';
import { useMediaQuery } from './hooks';

// Page frame: sidebar on wide screens, a menu drawer on small screens.
// Copied from the UI3 kit (ui3/src/kit/AppShell.tsx, synced to d4226e9). The local changes are listed in UI3_SOURCE.md.
export interface ShellNavItem {
  label: string;
  to: string;
  icon?: string;
  group?: string;
}

export interface ShellCrumb {
  label: string;
  to?: string;
}

export interface AppShellProps {
  brandName: string;
  // Local: the app's own brand (its logo). Replaces the UI3 mark and name.
  brand: ReactNode;
  nav: ShellNavItem[];
  crumbs: ShellCrumb[];
  userName: string;
  onLogout: () => void;
  // Local: the app's own search. Default: the UI3 search, which does nothing yet.
  search?: ReactNode;
  // Local: extra chips in the top bar, before the bell.
  topbarExtra?: ReactNode;
  // Local: extra items in the account menu, above Log out. Gets a close function.
  userMenuItems?: (close: () => void) => ReactNode;
  children: ReactNode;
}

type CrumbLabel = { from: string; to: string } | undefined;
const CrumbLabelContext = createContext<(v: CrumbLabel) => void>(() => {});

// Lets a screen show a nicer name in the breadcrumb, like "BK-2519" in place of the record id.
export function useCrumbLabel(from?: string, to?: string) {
  const set = useContext(CrumbLabelContext);
  useEffect(() => {
    if (!from || !to) return;
    set({ from, to });
    return () => set(undefined);
  }, [set, from, to]);
}

type PageCrumbs = ShellCrumb[] | undefined;
const PageCrumbsContext = createContext<(v: PageCrumbs) => void>(() => {});

// Local: a page's own trail (its Breadcrumbs) shows in the top bar in place of the menu trail.
export function useShellCrumbs(items?: ShellCrumb[]) {
  const set = useContext(PageCrumbsContext);
  const key = items ? JSON.stringify(items) : '';
  useEffect(() => {
    if (!key) return;
    set(JSON.parse(key) as ShellCrumb[]);
    return () => set(undefined);
  }, [set, key]);
}

// True when the menu item's page is open, or its split view for the same list.
function navActive(to: string, pathname: string) {
  const split = to.replace(/^\/r\//, '/split/');
  if (to === '/') return pathname === '/';
  return [to, split].some((p) => pathname === p || pathname.startsWith(p + '/'));
}

// Keeps menu order; items without a group share one unlabelled section.
function groupNav(nav: ShellNavItem[]) {
  const groups: { name: string; items: ShellNavItem[] }[] = [];
  for (const item of nav) {
    const name = item.group ?? '';
    const g = groups.find((x) => x.name === name);
    if (g) g.items.push(item);
    else groups.push({ name, items: [item] });
  }
  return groups;
}

// The sidebar can fold to an icon strip on wide screens. The choice is kept in this browser.
const SIDEBAR_KEY = 'ui3.sidebar';

// The menu groups the user folded. Stored by each group's first link, in this browser.
const NAV_CLOSED_KEY = 'ui3.nav.closed';
function readClosed(): string[] {
  try {
    const list: unknown = JSON.parse(localStorage.getItem(NAV_CLOSED_KEY) ?? '[]');
    return Array.isArray(list) ? list.filter((k): k is string => typeof k === 'string') : [];
  } catch {
    return [];
  }
}

export function AppShell({ brandName, brand, nav, crumbs, userName, onLogout, search, topbarExtra, userMenuItems, children }: AppShellProps) {
  const [menuOpen, setMenuOpen] = useState(false);
  const [crumbLabel, setCrumbLabel] = useState<CrumbLabel>();
  const [pageCrumbs, setPageCrumbs] = useState<PageCrumbs>();
  const [collapsed, setCollapsed] = useState(() => localStorage.getItem(SIDEBAR_KEY) === 'collapsed');
  const toggleSidebar = () => {
    setCollapsed((c) => {
      localStorage.setItem(SIDEBAR_KEY, c ? 'open' : 'collapsed');
      return !c;
    });
  };
  const small = useMediaQuery('(max-width: 899px)');
  const folded = collapsed && !small;
  const shown = (label: string) => (crumbLabel?.from === label ? crumbLabel.to : label);
  const trail = pageCrumbs ?? crumbs;
  const initial = userName.charAt(0).toUpperCase();

  const { pathname } = useLocation();
  // Menu groups fold. Only the folded groups are stored.
  const navId = useId();
  const [closed, setClosed] = useState<string[]>(readClosed);
  const holdingKey = groupNav(nav).find((g) => g.name && g.items.some((i) => navActive(i.to, pathname)))?.items[0]?.to;
  useEffect(() => {
    try {
      localStorage.setItem(NAV_CLOSED_KEY, JSON.stringify(closed));
    } catch {
      // Storage blocked: the folds still work until the page is closed.
    }
  }, [closed]);
  // The group that holds the open page opens, also on first load.
  useEffect(() => {
    if (holdingKey) setClosed((c) => c.filter((k) => k !== holdingKey));
  }, [holdingKey]);
  const toggleGroup = (key: string) => setClosed((c) => (c.includes(key) ? c.filter((k) => k !== key) : [...c, key]));
  const links = (onNavigate?: () => void) => (
    <nav className="ui3-nav" aria-label={t('Main menu')}>
      {groupNav(nav).map((g, i) => {
        const key = g.items[0]?.to ?? '';
        const open = folded || !g.name || !closed.includes(key);
        const listId = `${navId}-${i}`;
        return (
        <div key={key} className="ui3-nav__group">
          {g.name && (
            <button type="button" className="ui3-nav__label" aria-expanded={open} aria-controls={listId} onClick={() => toggleGroup(key)}>
              {g.name}
              <Icon name="chevron" size={12} />
            </button>
          )}
          <div id={listId} className="ui3-nav__items" hidden={!open}>
          {g.items.map((item) => (
            // A list's page and its split view both light up the list's menu item.
            <Link key={item.to} to={item.to} title={item.label} aria-label={item.label} onClick={onNavigate} aria-current={navActive(item.to, pathname) ? 'page' : undefined}>
              <span className="ui3-nav__icon">{item.icon && <Icon name={item.icon} size={16} />}</span>
              <span>{item.label}</span>
            </Link>
          ))}
          </div>
        </div>
        );
      })}
    </nav>
  );
  const sidebar = (onNavigate?: () => void) => (
    <>
      <div className="ui3-brand">{brand}</div>
      {links(onNavigate)}
    </>
  );

  return (
    <div className={folded ? 'ui3-shell ui3-shell--collapsed' : 'ui3-shell'}>
      {!small && (
        <aside className="ui3-sidebar" aria-label={t('Sidebar')}>
          {sidebar()}
        </aside>
      )}
      <Drawer open={small && menuOpen} onClose={() => setMenuOpen(false)} title={brandName} side="left">
        <div className="ui3-sidebar ui3-sidebar--drawer">{sidebar(() => setMenuOpen(false))}</div>
      </Drawer>
      <div className="ui3-main">
        <header className="ui3-topbar">
          <div className="ui3-topbar__left">
            <Button variant="secondary" size="small" iconOnly className="ui3-menu-btn" aria-label={t('Open menu')} onClick={() => setMenuOpen(true)}>
              <Icon name="menu" size={16} />
            </Button>
            {!small && (
              <Button
                variant="secondary"
                size="small"
                iconOnly
                aria-label={collapsed ? t('Expand sidebar') : t('Collapse sidebar')}
                aria-expanded={!collapsed}
                title={collapsed ? t('Expand sidebar') : t('Collapse sidebar')}
                onClick={toggleSidebar}
              >
                <Icon name={collapsed ? 'right' : 'left'} size={16} />
              </Button>
            )}
            <nav className="ui3-crumbs" aria-label={t('Breadcrumb')}>
              {trail.map((c, i) => (
                <Fragment key={i}>
                  {i > 0 && <span className="ui3-crumbs__sep" aria-hidden="true">/</span>}
                  {i === trail.length - 1 ? (
                    <span className="ui3-topbar__title" aria-current="page">
                      {shown(c.label)}
                    </span>
                  ) : c.to ? (
                    <Link to={c.to}>{shown(c.label)}</Link>
                  ) : (
                    <span>{shown(c.label)}</span>
                  )}
                </Fragment>
              ))}
            </nav>
          </div>
          <div className="ui3-topbar__right">
            {search ?? (
              // The UI3 default search. It does nothing yet.
              <label className="ui3-topsearch">
                <Icon name="search" size={14} />
                <span className="ui3-sr-only">{t('Search anything')}</span>
                <input type="search" placeholder={t('Search anything')} />
                <kbd>/</kbd>
              </label>
            )}
            {topbarExtra}
            <Button variant="secondary" size="small" iconOnly aria-label={t('Notifications')}>
              <Icon name="bell" size={16} />
            </Button>
            <UserMenu userName={userName} initial={initial} onLogout={onLogout} userMenuItems={userMenuItems} />
          </div>
        </header>
        <CrumbLabelContext.Provider value={setCrumbLabel}>
          <PageCrumbsContext.Provider value={setPageCrumbs}>{children}</PageCrumbsContext.Provider>
        </CrumbLabelContext.Provider>
      </div>
    </div>
  );
}

function UserMenu({ userName, initial, onLogout, userMenuItems }: { userName: string; initial: string; onLogout: () => void; userMenuItems?: (close: () => void) => ReactNode }) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => !ref.current?.contains(e.target as Node) && setOpen(false);
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false);
    document.addEventListener('mousedown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);
  return (
    <div className="ui3-user" ref={ref}>
      <button type="button" className="ui3-user__btn" aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen((o) => !o)}>
        <span className="ui3-avatar" aria-hidden="true">
          {initial}
        </span>
        <span className="ui3-user__meta">
          <strong>{userName}</strong>
          <span>{t('Signed in')}</span>
        </span>
        <Icon name="chevron" size={14} />
      </button>
      {open && (
        <div className="ui3-user__menu" role="menu">
          <div className="ui3-user__menu-head">
            <strong>{userName}</strong>
            <span>{t('Signed in')}</span>
          </div>
          {userMenuItems?.(() => setOpen(false))}
          <button type="button" role="menuitem" onClick={onLogout}>
            <Icon name="logout" size={14} />
            {t('Log out')}
          </button>
        </div>
      )}
    </div>
  );
}
