import { t } from '../i18n'

// ownerOnly items are hidden from the sidebar for editors and viewers (the page still answers for everyone; the server decides).
// icon: a name from the UI3 kit icon set (kit/Icon.tsx).
export type NavItem = { to: string; label: string; icon: string; ownerOnly?: boolean }
export type NavGroup = { title: string; items: NavItem[] }

// Sidebar groups for the client area: set up first, then the account. Password is in the top-bar account menu.
// Dashboard is the first menu item (see components/AppShell.tsx). Group titles are plain labels, as in the UI3 kit.
export const NAV_GROUPS: NavGroup[] = [
  {
    title: t('Set up'),
    items: [
      { to: '/groups', label: t('Screen groups'), icon: 'components' },
      { to: '/templates', label: t('Templates'), icon: 'layout' },
    ],
  },
  {
    title: t('Account'),
    items: [
      { to: '/billing', label: t('Billing'), icon: 'invoice' },
      { to: '/api-access', label: t('API access'), icon: 'ticket' },
      { to: '/time-zone', label: t('Time zone'), icon: 'clock' },
      { to: '/team', label: t('Team'), icon: 'users', ownerOnly: true },
    ],
  },
]
