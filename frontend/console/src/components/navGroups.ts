import { Users, type LucideIcon } from 'lucide-react'

export type NavItem = { to: string; label: string; icon: LucideIcon }
export type NavGroup = { title: string; items: NavItem[] }

// Menu for the developer console. The top bar shows every item in order. To add a page, add an item here.
export const NAV_GROUPS: NavGroup[] = [
  {
    title: 'Clients',
    items: [{ to: '/clients', label: 'Clients', icon: Users }],
  },
]
