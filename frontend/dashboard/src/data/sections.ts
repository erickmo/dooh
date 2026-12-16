import type { Template } from '../types'

// How many sections a look shows, in plain words: "1 section", "2 sections".
export const sectionTag = (n: number) => (n === 1 ? '1 section' : `${n} sections`)

// How many sections of the group a look shows. 1 for a look that shows one, or when the list is not loaded yet.
export const sectionsOf = (templates: Template[] | undefined, id: string) => templates?.find((t) => t.id === id)?.sections ?? 1
