import { Code, Globe, Layers, LayoutTemplate, type LucideIcon, Wallet } from 'lucide-react'

export type NavItem = { to: string; label: string; icon: LucideIcon }
export type NavGroup = { title: string; items: NavItem[] }

// Sidebar groups for the client area: set up first, then the account. Password is in the top-bar account menu.
// Dashboard is the menu item above the groups (see AppShell). Each group is a collapsible section (see SidebarGroup).
export const NAV_GROUPS: NavGroup[] = [
  {
    title: 'Set up',
    items: [
      { to: '/groups', label: 'Screen groups', icon: Layers },
      { to: '/templates', label: 'Templates', icon: LayoutTemplate },
    ],
  },
  {
    title: 'Account',
    items: [
      { to: '/billing', label: 'Billing', icon: Wallet },
      { to: '/api-access', label: 'API access', icon: Code },
      { to: '/time-zone', label: 'Time zone', icon: Globe },
    ],
  },
]
