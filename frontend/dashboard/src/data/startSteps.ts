import type { Group, Screen } from '../types'

// What a new client has done so far, read from its groups and screens. The TV step is done when any screen has
// connected at least once; waitingScreen is the screen whose link should be opened on a TV next: the first one
// that never connected and is not off (a screen that is off cannot connect), or an off one when all of them are off.
export function startProgress(groups: Group[], screens: Screen[]) {
  const never = screens.filter((s) => s.last_seen_at === null)
  return {
    hasGroup: groups.length > 0,
    hasSlides: groups.some((g) => g.content_count > 0),
    hasScreen: screens.length > 0,
    hasTv: never.length < screens.length,
    waitingScreen: never.find((s) => s.connection !== 'off') ?? never[0],
  }
}
