import { describe, expect, it } from 'vitest'
import type { Group, Screen } from '../types'
import { startProgress } from './startSteps'

const group = (content_count: number) => ({ id: 1, content_count }) as Group
const screen = (id: number, last_seen_at: string | null, connection: Screen['connection'] = last_seen_at ? 'online' : 'never') => ({ id, last_seen_at, connection }) as Screen

describe('startProgress', () => {
  it('has nothing done for a new client', () => {
    expect(startProgress([], [])).toEqual({ hasGroup: false, hasSlides: false, hasScreen: false, hasTv: false, waitingScreen: undefined })
  })

  it('counts slides only when a group holds some', () => {
    expect(startProgress([group(0)], []).hasSlides).toBe(false)
    expect(startProgress([group(0), group(2)], []).hasSlides).toBe(true)
  })

  it('keeps the TV step open until a screen has connected once', () => {
    const waiting = startProgress([group(1)], [screen(7, null)])
    expect(waiting.hasScreen).toBe(true)
    expect(waiting.hasTv).toBe(false)
    expect(waiting.waitingScreen?.id).toBe(7)

    const connected = startProgress([group(1)], [screen(7, '2026-12-21T05:00:00Z'), screen(8, null)])
    expect(connected.hasTv).toBe(true)
    expect(connected.waitingScreen?.id).toBe(8)
  })

  it('waits for a screen that can connect, not for one that is off', () => {
    // 7 is first but off (its paid month has ended); 8 is on and has not connected yet
    expect(startProgress([group(1)], [screen(7, null, 'off'), screen(8, null)]).waitingScreen?.id).toBe(8)
    // every waiting screen is off: the first one is named, so the page can say it is off
    const allOff = startProgress([group(1)], [screen(7, null, 'off'), screen(8, null, 'off')]).waitingScreen
    expect(allOff?.id).toBe(7)
    expect(allOff?.connection).toBe('off')
  })
})
