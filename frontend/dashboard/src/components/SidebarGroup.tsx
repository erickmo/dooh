import { useId, useState } from 'react'
import { NavLink, useLocation } from 'react-router'
import { ChevronDown } from 'lucide-react'
import type { NavGroup } from './navGroups'

const STORAGE_KEY = 'vernon.sidebar.groups'

// Which groups the user left open. Per browser only, so storage can be blocked: every access is guarded.
function readOpen(): Record<string, boolean> {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '{}') as Record<string, boolean>
  } catch {
    return {}
  }
}

function saveOpen(title: string, open: boolean) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({ ...readOpen(), [title]: open }))
  } catch {
    // storage blocked: the setting lasts for this page view only
  }
}

// Collapsible sidebar group. Items stay in the DOM; the icon-only sidebar shows them all (see index.css).
export default function SidebarGroup({ group, onNavigate }: { group: NavGroup; onNavigate: () => void }) {
  const { pathname } = useLocation()
  const id = useId()
  const active = group.items.some((item) => pathname === item.to || pathname.startsWith(`${item.to}/`))
  const [open, setOpen] = useState(() => readOpen()[group.title] ?? active)
  const [wasActive, setWasActive] = useState(active)

  // Going to a page of this group from outside the sidebar (palette, link) opens the group.
  if (active !== wasActive) {
    setWasActive(active)
    if (active) setOpen(true)
  }

  function toggle() {
    setOpen(!open)
    saveOpen(group.title, !open)
  }

  return (
    <div className={`nav-group ${open ? 'open' : ''}`}>
      <button type="button" className="nav-label nav-toggle" aria-expanded={open} aria-controls={id} onClick={toggle}>
        <span>{group.title}</span>
        <ChevronDown size={14} aria-hidden="true" />
      </button>
      <nav id={id} className="nav-items">
        {group.items.map((item) => (
          <NavLink key={item.to} to={item.to} title={item.label} className={({ isActive }) => `nav-item ${isActive ? 'active' : ''}`} onClick={onNavigate}>
            <item.icon size={18} />
            <span>{item.label}</span>
          </NavLink>
        ))}
      </nav>
    </div>
  )
}
