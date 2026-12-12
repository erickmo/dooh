import { KeyRound, LayoutTemplate, Monitor, Plug, type LucideIcon } from 'lucide-react'

export type NavItem = { to: string; label: string; icon: LucideIcon }
export type NavGroup = { title: string; items: NavItem[] }

// Sidebar groups for the promo admin, in the order the work flows: set up the data first, then the screens.
// Each group is a section of menu items. The top bar shows every item in order. To add a page, add an item here.
export const NAV_GROUPS: NavGroup[] = [
  {
    title: 'Data sources',
    items: [{ to: '/connections', label: 'Connections', icon: Plug }],
  },
  {
    title: 'Screens',
    items: [
      { to: '/stations', label: 'Stations', icon: Monitor },
      { to: '/designs', label: 'Designs', icon: LayoutTemplate },
    ],
  },
  {
    title: 'Account',
    items: [{ to: '/password', label: 'Password', icon: KeyRound }],
  },
]
