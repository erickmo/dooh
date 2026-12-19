import { useState } from 'react'
import { Eye, Layers, Monitor, Palette } from 'lucide-react'
import Breadcrumbs from '../components/Breadcrumbs'
import SectionFilter from '../components/SectionFilter'
import StyleFilter from '../components/StyleFilter'
import { sectionTag } from '../data/sections'
import { styleLabel, styleOf, type Style } from '../data/styles'
import { LoadMessage } from '../components/AsyncCard'
import { Badge, PageHeader } from '../components/ui'
import TplPreviewDialog, { TplThumb } from '../components/TplPreviewDialog'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Template } from '../types'

// Read only: templates are fixed looks, each tagged with its style and with how many sections of its group it shows. One card per template; its only action opens a bigger, read-only preview.
// What each look does on the screen, in plain words. Ids match the server.
const DESCRIPTIONS: Record<string, string> = {
  classic: 'One promo at a time. Each slides in from the right.',
  bold: 'One promo at a time. Each slides up from the bottom.',
  grid: 'A page of promos at once. Choose how many per page on each screen.',
  hero: 'The full picture, with a white price card on it.',
  sale: 'Red, with a big yellow panel for the discount (or SALE when there is none), then the picture and price.',
  banner: 'The full picture, with a dark strip along the bottom for the name and price.',
  spotlight: 'One promo at a time on a dark stage with red curtains. A light beam sweeps in and lands on the round picture and the price.',
  cover: 'The full picture like a magazine cover, with the title in huge letters up the left side, a star sticker and a barcode.',
  ticket: 'A big coupon ticket with the picture on it and a numbered stub with the discount and price.',
  'hang-tag': 'The full picture with a paper price tag that hangs on a string from a nail. The name sits in big letters beside it.',
  pinboard: 'A cork board: the picture is a taped photo print, the name is a label-maker strip, and the price is on a pinned sticky note.',
  ribbon: 'The full picture with a satin ribbon across it for the name, a corner sash for the discount, and sparkles.',
  'coin-flip': 'A big gold coin with the picture on its face, beside the name and price. Halfway through, the coin turns over to show the discount.',
  neon: 'Neon signs on a brick wall: the name in pink light, the price in a blue light tube, the picture in a glowing arched window.',
  doorway: 'Two wooden doors in a frame swing open to show the full picture, the name and a big price. The dates sit on a doormat.',
  'caution-tape': 'Two yellow hazard tapes cross the picture with the promo title running along them. The name and a big price sit between them.',
  'front-page': 'One promo as the front page of a newspaper, with the name as the headline and the price in its own column.',
  comic: 'One promo as a comic panel, with the name in a speech balloon and the price in a bold box.',
  'travel-poster': 'One promo as a vintage travel poster in flat colors from the promo\'s own hue.',
  receipt: 'One promo as a shop till receipt with the old price, the discount, the total and the saving.',
  'menu-board': 'Two sections as the two pages of a printed menu, with dotted lines leading to each price.',
  'film-strip': 'Two sections as two strips of film on a light box, one frame per promo.',
  notebook: 'Two sections as the two pages of an open spiral notebook, written as a list.',
  'stamp-sheet': 'Three sections as sheets of postage stamps, with each price printed as the stamp\'s value.',
  classifieds: 'Three sections as columns of short classified ads on a newspaper page.',
  'riso-print': 'Three sections printed in three inks, pink, blue and green, one ink per section.',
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
  glass: 'One promo on a dark glass card over a soft glow of color, with the picture above it.',
  'big-number': 'One promo with a huge price filling the screen, and the picture in a small square.',
  bento: 'One promo in a grid of rounded tiles: the picture is the big tile, and the name, price, discount and dates sit in the others.',
  aurora: 'One promo on a dark night sky with soft glowing colors, the picture in a rounded square and the price in a pill.',
  pill: 'One promo with a round picture and a big purple pill that holds the discount and the price.',
  'neo-brutal': 'One promo in bold black lines and hard shadows on yellow: the picture on the left, the name and a green price tag on the right.',
  minimal: 'One promo on a clean white page with thin lines: the name in light type, and the price under a line.',
  'gradient-photo': 'One promo over the full picture, with a dark fade at the bottom and the price in a bright text block.',
  tilt: 'One promo on a white card, tilted in 3D, on a warm orange and pink background.',
  'stripe-split': 'One promo with the picture on a slanted edge on the left, and the name and price on the cream side.',
}

export default function TemplatesList() {
  const templates = useLoad<Template[]>('/admin/templates')
  const [sections, setSections] = useState(0)
  const [style, setStyle] = useState<Style | ''>('')
  const [preview, setPreview] = useState<Template | null>(null)
  const shown = templates.data?.filter((t) => (sections === 0 || t.sections === sections) && (style === '' || styleOf(t.id) === style))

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
          <div className="tpl-filter">
            <span className="tpl-filter-label">Sections</span>
            <SectionFilter templates={templates.data} value={sections} onChange={setSections} />
          </div>
          <div className="tpl-filter">
            <span className="tpl-filter-label">Style</span>
            <StyleFilter templates={templates.data} value={style} onChange={setStyle} />
          </div>
        </div>
      )}
      <div className="tpl-grid">
        {shown?.map((t) => {
          const s = styleOf(t.id)
          return (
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
              </div>
              <div className="tpl-tags">
                {s && (
                  <span className={`tpl-chip tpl-style-${s}`}>
                    <Palette size={12} aria-hidden /> {styleLabel(s)}
                  </span>
                )}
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
          )
        })}
      </div>
      {templates.data && templates.data.length > 0 && shown?.length === 0 && (
        <div className="tpl-empty">
          <p className="muted">No looks match these filters.</p>
          <button type="button" className="btn-outline btn-small" onClick={() => { setSections(0); setStyle('') }}>
            Show all looks
          </button>
        </div>
      )}
      <TplPreviewDialog template={preview} description={preview ? (DESCRIPTIONS[preview.id] ?? '') : ''} onClose={() => setPreview(null)} />
    </div>
  )
}
