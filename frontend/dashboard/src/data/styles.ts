// The style of a look: what the screen looks like overall. Ids match the server's template ids.
// Light: a white or grey background. Dark: a dark background. Photo: the picture fills the screen behind the text.
// Color: a bold color behind the promo. A look that is not in this list has no style yet.
import { t } from '../i18n'

export type Style = 'light' | 'dark' | 'photo' | 'color'

export const STYLES: { id: Style; label: string }[] = [
  { id: 'light', label: t('Light') },
  { id: 'dark', label: t('Dark') },
  { id: 'photo', label: t('Photo') },
  { id: 'color', label: t('Color') },
]

const STYLE_OF: Record<string, Style> = {
  classic: 'light', grid: 'light',
  split: 'light', 'two-side': 'light', 'two-side-left': 'light', 'two-side-right': 'light',
  'two-stack': 'light', 'two-stack-top': 'light', 'two-stack-bottom': 'light',
  'three-columns': 'light', 'three-rows': 'light', 'three-big-left': 'light', 'three-big-right': 'light',
  'three-big-top': 'light', 'three-big-bottom': 'light',
  'menu-board': 'light', notebook: 'light',
  bento: 'light', minimal: 'light', 'stripe-split': 'light',
  spotlight: 'dark', ticket: 'dark', neon: 'dark',
  glass: 'dark',
  bold: 'photo', hero: 'photo', banner: 'photo', 'hang-tag': 'photo', ribbon: 'photo', doorway: 'photo', 'caution-tape': 'photo',
  'gradient-photo': 'photo',
  sale: 'color', pinboard: 'color', 'travel-poster': 'color',
  'neo-brutal': 'color', tilt: 'color',
  // advertising looks
  'prime-time': 'photo', seoul: 'light', tokyo: 'color', shibuya: 'photo', 'mega-sale': 'color', 'gold-reserve': 'dark',
  'fresh-table': 'color', 'idol-stage': 'color', lookbook: 'light', nusantara: 'dark', keynote: 'dark', 'led-corner': 'dark',
}

export const styleOf = (id: string): Style | undefined => STYLE_OF[id]
export const styleLabel = (s: Style) => STYLES.find((x) => x.id === s)?.label ?? ''
