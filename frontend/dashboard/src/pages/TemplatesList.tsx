import { useState } from 'react'
import { Eye, Layers, Monitor, Palette } from 'lucide-react'
import SectionFilter from '../components/SectionFilter'
import StyleFilter from '../components/StyleFilter'
import { sectionTag } from '../data/sections'
import { styleLabel, styleOf, type Style } from '../data/styles'
import { LoadMessage } from '../components/LoadMessage'
import TplPreviewDialog, { TplThumb } from '../components/TplPreviewDialog'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Template } from '../types'
import { Button, Card, Icon, PageHeader } from '../kit'
import { t } from '../i18n'

// Read only: templates are fixed looks, each tagged with its style and with how many sections of its group it shows. One card per template; its only action opens a bigger, read-only preview.
// What each look does on the screen, in plain words. Ids match the server.
const DESCRIPTIONS: Record<string, string> = {
  classic: t('One promo at a time. Each slides in from the right.'),
  bold: t('One promo at a time. Each slides up from the bottom.'),
  grid: t('A page of promos at once. Choose how many per page on each screen.'),
  hero: t('The full picture, with a white price card on it.'),
  sale: t('Red, with a big yellow panel for the discount (or SALE when there is none), then the picture and price.'),
  banner: t('The full picture, with a dark strip along the bottom for the name and price.'),
  spotlight: t('One promo at a time on a dark stage with red curtains. A light beam sweeps in and lands on the round picture and the price.'),
  cover: t('The full picture like a magazine cover, with the title in huge letters up the left side, a star sticker and a barcode.'),
  ticket: t('A big coupon ticket with the picture on it and a numbered stub with the discount and price.'),
  'hang-tag': t('The full picture with a paper price tag that hangs on a string from a nail. The name sits in big letters beside it.'),
  pinboard: t('A cork board: the picture is a taped photo print, the name is a label-maker strip, and the price is on a pinned sticky note.'),
  ribbon: t('The full picture with a satin ribbon across it for the name, a corner sash for the discount, and sparkles.'),
  'coin-flip': t('A big gold coin with the picture on its face, beside the name and price. Halfway through, the coin turns over to show the discount.'),
  neon: t('Neon signs on a brick wall: the name in pink light, the price in a blue light tube, the picture in a glowing arched window.'),
  doorway: t('Two wooden doors in a frame swing open to show the full picture, the name and a big price. The dates sit on a doormat.'),
  'caution-tape': t('Two yellow hazard tapes cross the picture with the promo title running along them. The name and a big price sit between them.'),
  'front-page': t('One promo as the front page of a newspaper, with the name as the headline and the price in its own column.'),
  comic: t('One promo as a comic panel, with the name in a speech balloon and the price in a bold box.'),
  'travel-poster': t("One promo as a vintage travel poster in flat colors from the promo's own hue."),
  receipt: t('One promo as a shop till receipt with the old price, the discount, the total and the saving.'),
  'menu-board': t('Two sections as the two pages of a printed menu, with dotted lines leading to each price.'),
  'film-strip': t('Two sections as two strips of film on a light box, one frame per promo.'),
  notebook: t('Two sections as the two pages of an open spiral notebook, written as a list.'),
  'stamp-sheet': t("Three sections as sheets of postage stamps, with each price printed as the stamp's value."),
  classifieds: t('Three sections as columns of short classified ads on a newspaper page.'),
  'riso-print': t('Three sections printed in three inks, pink, blue and green, one ink per section.'),
  split: t('Two grids. The screen is split in two, one grid for each section the group picks.'),
  'two-side': t('Two grids side by side, the same size. Each grid shows one section the group picks.'),
  'two-side-left': t('Two grids side by side. The left grid is bigger.'),
  'two-side-right': t('Two grids side by side. The right grid is bigger.'),
  'two-stack': t('Two grids, one above the other, the same size.'),
  'two-stack-top': t('Two grids, one above the other. The top grid is bigger.'),
  'two-stack-bottom': t('Two grids, one above the other. The bottom grid is bigger.'),
  'three-columns': t('Three grids side by side, the same size.'),
  'three-rows': t('Three grids, one above the other, the same size.'),
  'three-big-left': t('A big grid on the left, with two grids stacked on the right.'),
  'three-big-right': t('A big grid on the right, with two grids stacked on the left.'),
  'three-big-top': t('A big grid across the top, with two grids side by side below it.'),
  'three-big-bottom': t('Two grids side by side on top, with a big grid across the bottom.'),
  glass: t('One promo on a dark glass card over a soft glow of color, with the picture above it.'),
  'big-number': t('One promo with a huge price filling the screen, and the picture in a small square.'),
  bento: t('One promo in a grid of rounded tiles: the picture is the big tile, and the name, price, discount and dates sit in the others.'),
  aurora: t('One promo on a dark night sky with soft glowing colors, the picture in a rounded square and the price in a pill.'),
  pill: t('One promo with a round picture and a big purple pill that holds the discount and the price.'),
  'neo-brutal': t('One promo in bold black lines and hard shadows on yellow: the picture on the left, the name and a green price tag on the right.'),
  minimal: t('One promo on a clean white page with thin lines: the name in light type, and the price under a line.'),
  'gradient-photo': t('One promo over the full picture, with a dark fade at the bottom and the price in a bright text block.'),
  tilt: t('One promo on a white card, tilted in 3D, on a warm orange and pink background.'),
  'stripe-split': t('One promo with the picture on a slanted edge on the left, and the name and price on the cream side.'),
}

export default function TemplatesList() {
  const templates = useLoad<Template[]>('/admin/templates')
  const [sections, setSections] = useState(0)
  const [style, setStyle] = useState<Style | ''>('')
  const [preview, setPreview] = useState<Template | null>(null)
  const shown = templates.data?.filter((tpl) => (sections === 0 || tpl.sections === sections) && (style === '' || styleOf(tpl.id) === style))

  return (
    <div className="ui3-page">
      <PageHeader
        title={t('Templates')}
        count={templates.data?.length}
        subtitle={t('A template is a look a screen can use. Pick one on a screen group, or on a screen that does not use group settings.')}
      />
      {templates.data === undefined && (
        <Card>
          <LoadMessage state={templates} failText={t('Could not load templates.')} />
        </Card>
      )}
      {templates.data?.length === 0 && <p className="ui3-muted">{t('No templates found.')}</p>}
      {templates.data && templates.data.length > 0 && (
        <div className="grid gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <span className="w-20 text-xs font-medium text-muted">{t('Sections')}</span>
            <SectionFilter templates={templates.data} value={sections} onChange={setSections} />
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <span className="w-20 text-xs font-medium text-muted">{t('Style')}</span>
            <StyleFilter templates={templates.data} value={style} onChange={setStyle} />
          </div>
        </div>
      )}
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        {shown?.map((tpl) => {
          const s = styleOf(tpl.id)
          return (
            <Card key={tpl.id} className="grid overflow-hidden">
              {/* thumbnails are PNGs of the real player with sample promos, remake them when a template changes */}
              <button type="button" className="group relative block bg-sunken" onClick={() => setPreview(tpl)} aria-label={t('Preview the {name} template', { name: tpl.name })}>
                <TplThumb t={tpl} />
                <span className="absolute inset-0 hidden items-center justify-center gap-1.5 bg-ink/40 text-sm font-medium text-white group-hover:flex group-focus-visible:flex" aria-hidden>
                  <Eye size={16} /> {t('Preview')}
                </span>
              </button>
              <div className="grid gap-2 p-4">
                <h2 className="text-sm font-semibold text-ink">{tpl.name}</h2>
                <div className="flex flex-wrap gap-1.5">
                  {s && (
                    <span className="ui3-chip">
                      <Palette size={12} aria-hidden /> {styleLabel(s)}
                    </span>
                  )}
                  <span className="ui3-chip">
                    <Layers size={12} aria-hidden /> {sectionTag(tpl.sections)}
                  </span>
                </div>
                <p className="text-xs text-muted">{DESCRIPTIONS[tpl.id] ?? ''}</p>
              </div>
              <div className="flex items-center justify-between gap-2 border-t border-line px-4 py-3">
                <span className={`inline-flex items-center gap-1.5 text-xs ${tpl.screen_count === 0 ? 'text-muted' : 'text-body'}`}>
                  <Monitor size={14} aria-hidden />
                  {tpl.screen_count === 0 ? t('Not on any screen yet') : t('Used on {count}', { count: count(tpl.screen_count, 'screen', 'screens') })}
                </span>
                <Button variant="secondary" size="small" onClick={() => setPreview(tpl)}>
                  <Icon name="eye" size={14} /> {t('Preview')}
                </Button>
              </div>
            </Card>
          )
        })}
      </div>
      {templates.data && templates.data.length > 0 && shown?.length === 0 && (
        <div className="grid justify-items-start gap-2">
          <p className="ui3-muted">{t('No looks match these filters.')}</p>
          <Button
            variant="secondary"
            size="small"
            onClick={() => {
              setSections(0)
              setStyle('')
            }}
          >
            {t('Show all looks')}
          </Button>
        </div>
      )}
      <TplPreviewDialog template={preview} description={preview ? (DESCRIPTIONS[preview.id] ?? '') : ''} onClose={() => setPreview(null)} />
    </div>
  )
}
