// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'
import { bnFreePlace, bnOverlap } from './BnBanner'

const at = (banner_format: 'full' | 'half' | 'strip', banner_position: 'top' | 'bottom' | 'left' | 'right' | 'center') => ({ banner_format, banner_position })

describe('banner places', () => {
  it('knows which banners cover each other', () => {
    expect(bnOverlap(at('half', 'top'), at('half', 'bottom'))).toBe(false)
    expect(bnOverlap(at('half', 'top'), at('half', 'left'))).toBe(true)
    expect(bnOverlap(at('strip', 'top'), at('strip', 'center'))).toBe(false)
    expect(bnOverlap(at('full', 'top'), at('strip', 'bottom'))).toBe(true)
  })
  it('finds the free place beside a banner', () => {
    expect(bnFreePlace(at('half', 'bottom'), [])).toEqual(at('half', 'top'))
    expect(bnFreePlace(at('half', 'left'), [])).toEqual(at('half', 'right'))
    expect(bnFreePlace(at('strip', 'top'), [at('strip', 'center')])).toEqual(at('strip', 'bottom'))
    expect(bnFreePlace(at('half', 'bottom'), [at('half', 'top')])).toBeUndefined()
    expect(bnFreePlace(at('half', 'center'), [])).toBeUndefined()
    expect(bnFreePlace(at('full', 'top'), [])).toBeUndefined()
  })
})
