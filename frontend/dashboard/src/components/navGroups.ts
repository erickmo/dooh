import { Code, Globe, Layers, LayoutTemplate, type LucideIcon, Wallet } from 'lucide-react'
import { t } from '../i18n'

export type NavItem = { to: string; label: string; icon: LucideIcon }
export type NavGroup = { title: string; items: NavItem[] }

// Sidebar groups for the client area: set up first, then the account. Password is in the top-bar account menu.
// Dashboard is the menu item above the groups (see AppShell). Each group is a collapsible section (see SidebarGroup).
export const NAV_GROUPS: NavGroup[] = [
  {
    title: t('Set up'),
    items: [
      { to: '/groups', label: t('Screen groups'), icon: Layers },
      { to: '/templates', label: t('Templates'), icon: LayoutTemplate },
    ],
  },
  {
    title: t('Account'),
    items: [
      { to: '/billing', label: t('Billing'), icon: Wallet },
      { to: '/api-access', label: t('API access'), icon: Code },
      { to: '/time-zone', label: t('Time zone'), icon: Globe },
    ],
  },
]
