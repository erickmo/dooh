import { Code, Globe, KeyRound, Layers, LayoutTemplate, Monitor, type LucideIcon } from 'lucide-react'

export type NavItem = { to: string; label: string; icon: LucideIcon }
export type NavGroup = { title: string; items: NavItem[] }

// Sidebar groups for the client area: the screens first, then the account.
// Dashboard is the menu item above the groups (see AppShell). Each group is a collapsible section (see SidebarGroup).
export const NAV_GROUPS: NavGroup[] = [
  {
    title: 'Set up',
    items: [
      { to: '/groups', label: 'Station groups', icon: Layers },
      { to: '/stations', label: 'Screens', icon: Monitor },
      { to: '/templates', label: 'Templates', icon: LayoutTemplate },
    ],
  },
  {
    title: 'Account',
    items: [
      { to: '/api-access', label: 'API access', icon: Code },
      { to: '/time-zone', label: 'Time zone', icon: Globe },
      { to: '/password', label: 'Password', icon: KeyRound },
    ],
  },
]
