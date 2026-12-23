import { type ReactNode } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { clearToken } from '../auth';
import { useDialogUrl } from '../data/dialogUrl';
import { Fingerprint } from 'lucide-react';
import { AppShell, Icon, type ShellCrumb, type ShellNavItem } from '../kit';
import { appConfig } from '../config/app.config';
import Logo from './Logo';
import PasswordDialog from './PasswordDialog';
import FingerprintDialog from './FingerprintDialog';

// The developer console's page frame: the UI3 kit AppShell with the TAMPILNO logo, the "Jump to page" search and the account menu
// (Change password, Fingerprint sign-in, Log out).
const NAV: ShellNavItem[] = [
  { to: '/dashboard', label: 'Dashboard', icon: 'home', group: 'Overview' },
  { to: '/reports', label: 'Reports', icon: 'invoice', group: 'Overview' },
  { to: '/clients', label: 'Clients', icon: 'users', group: 'Data' },
  { to: '/settings', label: 'Settings', icon: 'layout', group: 'System' },
];

function navActive(to: string, pathname: string) {
  return pathname === to || pathname.startsWith(`${to}/`);
}

export default function ConsoleShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const { dialog, open: openDialog, close: closeDialog } = useDialogUrl();
  const current = NAV.find((p) => navActive(p.to, pathname)) ?? NAV[0];
  const crumbs: ShellCrumb[] = current.group ? [{ label: current.group }, { label: current.label }] : [{ label: current.label }];

  function onLogout() {
    clearToken();
    navigate('/login', { replace: true });
  }

  return (
    <>
      <AppShell
        brandName="TAMPILNO"
        brand={<Logo height={appConfig.sizes.logo} />}
        nav={NAV}
        crumbs={crumbs}
        userName="Developer"
        onLogout={onLogout}
        userMenuItems={(close) => (
          <>
            <button
              type="button"
              role="menuitem"
              onClick={() => {
                close();
                openDialog('change-password');
              }}
            >
              <Icon name="lock" size={14} />
              Change password
            </button>
            <button
              type="button"
              role="menuitem"
              onClick={() => {
                close();
                openDialog('fingerprint');
              }}
            >
              <Fingerprint size={14} aria-hidden="true" />
              Fingerprint sign-in
            </button>
          </>
        )}
      >
        {children}
      </AppShell>
      {dialog === 'change-password' && <PasswordDialog onClose={closeDialog} />}
      {dialog === 'fingerprint' && <FingerprintDialog onClose={closeDialog} />}
    </>
  );
}
