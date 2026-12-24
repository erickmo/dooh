import type { BannerFormat, BannerPosition } from '../types'
import { t } from '../i18n'

// Words for the banner choices, shared by the form and the group page cards.
export const BN_FORMATS: { value: BannerFormat; label: string }[] = [
  { value: 'full', label: t('Whole screen') },
  { value: 'half', label: t('Half the screen') },
  { value: 'strip', label: t('A third of the screen') },
]

export const BN_POSITIONS: { value: BannerPosition; label: string; where: string }[] = [
  { value: 'top', label: t('Top'), where: t('at the top') },
  { value: 'left', label: t('Left'), where: t('on the left') },
  { value: 'center', label: t('Middle'), where: t('in the middle') },
  { value: 'right', label: t('Right'), where: t('on the right') },
  { value: 'bottom', label: t('Bottom'), where: t('at the bottom') },
]

// "Half the screen, at the top", or "Whole screen" (the position does not matter then).
export function bnPlaceText(format: string, position: string): string {
  const size = BN_FORMATS.find((f) => f.value === format)?.label ?? t('Whole screen')
  if (format !== 'half' && format !== 'strip') return size
  return `${size}, ${BN_POSITIONS.find((p) => p.value === position)?.where ?? t('at the bottom')}`
}

export type BnPlace = { banner_format: string; banner_position: string }

// A banner's box on the screen in percent: [left, top, width, height]. The same as bannerBox in the player (app.js).
export function bnBox({ banner_format, banner_position }: BnPlace): [number, number, number, number] {
  if (banner_format !== 'half' && banner_format !== 'strip') return [0, 0, 100, 100]
  const size = banner_format === 'half' ? 50 : 100 / 3
  if (banner_position === 'bottom') return [0, 100 - size, 100, size]
  if (banner_position === 'left') return [0, 0, size, 100]
  if (banner_position === 'right') return [100 - size, 0, size, 100]
  if (banner_position === 'center') return size === 50 ? [25, 25, 50, 50] : [0, 50 - size / 2, 100, size]
  return [0, 0, 100, size]
}

export function bnOverlap(a: BnPlace, b: BnPlace): boolean {
  const [al, at, aw, ah] = bnBox(a)
  const [bl, bt, bw, bh] = bnBox(b)
  const shared = (from: number, size: number, from2: number, size2: number) => Math.min(from + size, from2 + size2) - Math.max(from, from2) > 0.1
  return shared(al, aw, bl, bw) && shared(at, ah, bt, bh)
}

// A place of the same size, in line with this one, that no banner holds yet: the bottom half for a top half.
export function bnFreePlace(place: { banner_format: BannerFormat; banner_position: BannerPosition }, others: BnPlace[]) {
  if (place.banner_format === 'full') return undefined
  const line: BannerPosition[] = ['left', 'right'].includes(place.banner_position) ? ['left', 'right'] : ['top', 'center', 'bottom']
  return line
    .map((banner_position) => ({ banner_format: place.banner_format, banner_position }))
    .find((free) => [place, ...others].every((taken) => !bnOverlap(free, taken)))
}

// YouTube's own still picture of a video.
export const youtubePicture = (id: string) => `https://i.ytimg.com/vi/${id}/hqdefault.jpg`

// The video ID in a YouTube link, or "" when there is none yet. For the drawing only: the server checks the link.
export const youtubeIdOf = (link: string) => /(?:youtu\.be\/|[?&]v=|\/(?:embed|shorts|live)\/)([\w-]{11})/.exec(link)?.[1] ?? ''
