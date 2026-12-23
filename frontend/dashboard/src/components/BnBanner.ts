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

// YouTube's own still picture of a video.
export const youtubePicture = (id: string) => `https://i.ytimg.com/vi/${id}/hqdefault.jpg`

// The video ID in a YouTube link, or "" when there is none yet. For the drawing only: the server checks the link.
export const youtubeIdOf = (link: string) => /(?:youtu\.be\/|[?&]v=|\/(?:embed|shorts|live)\/)([\w-]{11})/.exec(link)?.[1] ?? ''
