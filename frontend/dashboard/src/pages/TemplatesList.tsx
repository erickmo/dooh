import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Template } from '../types'

// Read only: templates are fixed looks (Classic, Bold, Grid, Hero, Sale, Banner, Two grids). One card per template, no row click, no actions.
// What each look does on the screen, in plain words. Ids match the server (classic, bold, grid, hero, sale, banner, split).
const DESCRIPTIONS: Record<string, string> = {
  classic: 'One promo at a time. Each slides in from the right.',
  bold: 'One promo at a time. Each slides up from the bottom.',
  grid: 'A page of promos at once. Choose how many per page on each screen.',
  hero: 'The full picture, with a white price card on it.',
  sale: 'Red, with a big yellow panel for the discount (or SALE when there is none), then the picture and price.',
  banner: 'The full picture, with a dark strip along the bottom for the name and price.',
  split: 'Two grids. The screen is split in two, one grid for each section the group picks.',
}

export default function TemplatesList() {
  const templates = useLoad<Template[]>('/admin/templates')

  return (
    <>
      <Breadcrumbs items={[{ label: 'Templates' }]} />
      <PageHeader title="Templates" subtitle={templates.data && count(templates.data.length, 'template', 'templates')} />
      <p className="muted">A template is a look a screen can use. Pick one on a station group, or on a screen that does not use group settings.</p>
      <LoadMessage state={templates} failText="Could not load templates." />
      {templates.data?.length === 0 && <p className="muted">No templates found.</p>}
      <div className="design-cards">
        {templates.data?.map((t) => (
          <Card key={t.id} padding="none" className="design-card">
            {/* shortcut: thumbnails are PNGs of the real player with sample promos, remake them when a template changes */}
            <img className="design-thumb" src={`/thumbs/${t.id}.png`} alt={`Preview of the ${t.name} template`} />
            <div className="design-body">
              <h2>{t.name}</h2>
              <p>{DESCRIPTIONS[t.id] ?? ''}</p>
              <p className="muted">{t.station_count === 0 ? 'Not on any screen yet. Pick it on a station group, or on a screen that does not use group settings.' : `Used on ${count(t.station_count, 'screen', 'screens')}`}</p>
            </div>
          </Card>
        ))}
      </div>
    </>
  )
}
