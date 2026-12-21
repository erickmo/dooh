import { useShellCrumbs } from '../kit'

export type Crumb = { label: string; to?: string }

// The trail for a page, like Screens > Billing. It shows in the top bar, the UI3 way, not above the title.
// This component only hands its items to the page frame (AppShell), and draws nothing itself.
export default function Breadcrumbs({ items }: { items: Crumb[] }) {
  useShellCrumbs(items)
  return null
}
