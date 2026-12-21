import { describe, expect, it } from 'vitest'
import type { Group, Screen } from '../types'
import { startProgress } from './startSteps'

const group = (content_count: number) => ({ id: 1, content_count }) as Group
const screen = (id: number, last_seen_at: string | null) => ({ id, last_seen_at }) as Screen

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
})
