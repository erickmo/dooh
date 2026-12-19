import type { Template } from '../types'
import { t } from '../i18n'

// How many sections a look shows, in plain words: "1 section", "2 sections".
export const sectionTag = (n: number) => (n === 1 ? t('1 section') : t('{n} sections', { n }))

// How many sections of the group a look shows. 1 for a look that shows one, or when the list is not loaded yet.
export const sectionsOf = (templates: Template[] | undefined, id: string) => templates?.find((t) => t.id === id)?.sections ?? 1
