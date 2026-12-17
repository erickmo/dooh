import type { BannerFormat, BannerPosition, TimeZone } from '../types'

// Words for the banner choices, shared by the form and the group page cards.
export const BN_FORMATS: { value: BannerFormat; label: string }[] = [
  { value: 'full', label: 'Whole screen' },
  { value: 'half', label: 'Half the screen' },
  { value: 'strip', label: 'A third of the screen' },
]

export const BN_POSITIONS: { value: BannerPosition; label: string; where: string }[] = [
  { value: 'top', label: 'Top', where: 'at the top' },
  { value: 'left', label: 'Left', where: 'on the left' },
  { value: 'center', label: 'Middle', where: 'in the middle' },
  { value: 'right', label: 'Right', where: 'on the right' },
  { value: 'bottom', label: 'Bottom', where: 'at the bottom' },
]

export const BN_ZONES: { value: TimeZone; label: string; short: string }[] = [
  { value: 'Asia/Jakarta', label: 'WIB (Jakarta, western Indonesia)', short: 'WIB' },
  { value: 'Asia/Makassar', label: 'WITA (Makassar, central Indonesia)', short: 'WITA' },
  { value: 'Asia/Jayapura', label: 'WIT (Jayapura, eastern Indonesia)', short: 'WIT' },
]

// "Half the screen, at the top", or "Whole screen" (the position does not matter then).
export function bnPlaceText(format: string, position: string): string {
  const size = BN_FORMATS.find((f) => f.value === format)?.label ?? 'Whole screen'
  if (format !== 'half' && format !== 'strip') return size
  return `${size}, ${BN_POSITIONS.find((p) => p.value === position)?.where ?? 'at the bottom'}`
}

// "WIB" for Asia/Jakarta; WIB when the zone is missing or unknown.
export const bnZoneShort = (zone: string | undefined) => BN_ZONES.find((z) => z.value === zone)?.short ?? 'WIB'
