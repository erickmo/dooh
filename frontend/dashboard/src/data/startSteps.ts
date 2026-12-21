import type { Group, Screen } from '../types'

// What a new client has done so far, read from its groups and screens. The TV step is done when any screen has
// connected at least once; waitingScreen is the first screen whose link still has to be opened on a TV.
export function startProgress(groups: Group[], screens: Screen[]) {
  return {
    hasGroup: groups.length > 0,
    hasSlides: groups.some((g) => g.content_count > 0),
    hasScreen: screens.length > 0,
    hasTv: screens.some((s) => s.last_seen_at !== null),
    waitingScreen: screens.find((s) => s.last_seen_at === null),
  }
}
