import { useState } from 'react'
import Breadcrumbs from '../components/Breadcrumbs'
import SectionFilter from '../components/SectionFilter'
import { sectionTag } from '../data/sections'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Template } from '../types'

// Read only: templates are fixed looks, each tagged with how many sections of its group it shows. One card per template, no row click, no actions.
// What each look does on the screen, in plain words. Ids match the server.
const DESCRIPTIONS: Record<string, string> = {
  classic: 'One promo at a time. Each slides in from the right.',
  bold: 'One promo at a time. Each slides up from the bottom.',
  grid: 'A page of promos at once. Choose how many per page on each screen.',
  hero: 'The full picture, with a white price card on it.',
  sale: 'Red, with a big yellow panel for the discount (or SALE when there is none), then the picture and price.',
  banner: 'The full picture, with a dark strip along the bottom for the name and price.',
  split: 'Two grids. The screen is split in two, one grid for each section the group picks.',
  'two-side': 'Two grids side by side, the same size. Each grid shows one section the group picks.',
  'two-side-left': 'Two grids side by side. The left grid is bigger.',
  'two-side-right': 'Two grids side by side. The right grid is bigger.',
  'two-stack': 'Two grids, one above the other, the same size.',
  'two-stack-top': 'Two grids, one above the other. The top grid is bigger.',
  'two-stack-bottom': 'Two grids, one above the other. The bottom grid is bigger.',
  'three-columns': 'Three grids side by side, the same size.',
  'three-rows': 'Three grids, one above the other, the same size.',
  'three-big-left': 'A big grid on the left, with two grids stacked on the right.',
  'three-big-right': 'A big grid on the right, with two grids stacked on the left.',
  'three-big-top': 'A big grid across the top, with two grids side by side below it.',
  'three-big-bottom': 'Two grids side by side on top, with a big grid across the bottom.',
}

export default function TemplatesList() {
  const templates = useLoad<Template[]>('/admin/templates')
  const [sections, setSections] = useState(0)

  return (
    <>
      <Breadcrumbs items={[{ label: 'Templates' }]} />
      <PageHeader title="Templates" subtitle={templates.data && count(templates.data.length, 'template', 'templates')} />
      <p className="muted">A template is a look a screen can use. Pick one on a station group, or on a screen that does not use group settings.</p>
      <LoadMessage state={templates} failText="Could not load templates." />
      {templates.data?.length === 0 && <p className="muted">No templates found.</p>}
      {templates.data && <SectionFilter templates={templates.data} value={sections} onChange={setSections} />}
      <div className="design-cards">
        {templates.data?.filter((t) => sections === 0 || t.sections === sections).map((t) => (
          <Card key={t.id} padding="none" className="design-card">
            {/* shortcut: thumbnails are PNGs of the real player with sample promos, remake them when a template changes */}
            <img className="design-thumb" src={`/thumbs/${t.id}.png`} alt={`Preview of the ${t.name} template`} />
            <div className="design-body">
              <h2>{t.name}</h2>
              <p className="muted template-tag">{sectionTag(t.sections)}</p>
              <p>{DESCRIPTIONS[t.id] ?? ''}</p>
              <p className="muted">{t.station_count === 0 ? 'Not on any screen yet. Pick it on a station group, or on a screen that does not use group settings.' : `Used on ${count(t.station_count, 'screen', 'screens')}`}</p>
            </div>
          </Card>
        ))}
      </div>
    </>
  )
}
