import { useState } from 'react'
import { Eye, Layers, Monitor } from 'lucide-react'
import Breadcrumbs from '../components/Breadcrumbs'
import SectionFilter from '../components/SectionFilter'
import { sectionTag } from '../data/sections'
import { LoadMessage } from '../components/AsyncCard'
import { Badge, PageHeader } from '../components/ui'
import TplPreviewDialog, { TplThumb } from '../components/TplPreviewDialog'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Template } from '../types'

// Read only: templates are fixed looks, each tagged with how many sections of its group it shows. One card per template; its only action opens a bigger, read-only preview.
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
  const [preview, setPreview] = useState<Template | null>(null)
  const shown = templates.data?.filter((t) => sections === 0 || t.sections === sections)

  return (
    <div className="tpl-page">
      <Breadcrumbs items={[{ label: 'Templates' }]} />
      <PageHeader
        title="Templates"
        badge={templates.data && <Badge>{count(templates.data.length, 'look', 'looks')}</Badge>}
        subtitle="A template is a look a screen can use. Pick one on a station group, or on a screen that does not use group settings."
      />
      <LoadMessage state={templates} failText="Could not load templates." />
      {templates.data?.length === 0 && <p className="muted">No templates found.</p>}
      {templates.data && templates.data.length > 0 && (
        <div className="tpl-toolbar">
          <SectionFilter templates={templates.data} value={sections} onChange={setSections} />
        </div>
      )}
      <div className="tpl-grid">
        {shown?.map((t) => (
          <article key={t.id} className="tpl-card">
            {/* shortcut: thumbnails are PNGs of the real player with sample promos, remake them when a template changes */}
            <button type="button" className="tpl-card-media" onClick={() => setPreview(t)} aria-label={`Preview the ${t.name} template`}>
              <TplThumb t={t} />
              <span className="tpl-card-hover" aria-hidden>
                <Eye size={16} /> Preview
              </span>
            </button>
            <div className="tpl-card-body">
              <div className="tpl-card-title">
                <h2>{t.name}</h2>
                <span className="tpl-chip">
                  <Layers size={12} aria-hidden /> {sectionTag(t.sections)}
                </span>
              </div>
              <p className="tpl-card-desc">{DESCRIPTIONS[t.id] ?? ''}</p>
            </div>
            <footer className="tpl-card-foot">
              <span className={t.station_count === 0 ? 'tpl-usage tpl-usage-none' : 'tpl-usage'}>
                <Monitor size={14} aria-hidden />
                {t.station_count === 0 ? 'Not on any screen yet' : `Used on ${count(t.station_count, 'screen', 'screens')}`}
              </span>
              <button type="button" className="btn-outline btn-small" onClick={() => setPreview(t)}>
                <Eye size={14} aria-hidden /> Preview
              </button>
            </footer>
          </article>
        ))}
      </div>
      <TplPreviewDialog template={preview} description={preview ? (DESCRIPTIONS[preview.id] ?? '') : ''} onClose={() => setPreview(null)} />
    </div>
  )
}
