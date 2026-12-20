// @vitest-environment jsdom
// Every text passed to t('...') in the app must have an Indonesian entry in dict-a..d.
// Reads the source as text, so a new label that is forgotten fails here, not on the screen.
import { describe, expect, it } from 'vitest'
import { hasTranslation } from './index'

const sources = import.meta.glob('../**/*.{ts,tsx}', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

// t('text') or t("text") with the text as a plain literal. The lookbehind skips names that end in t, such as format(.
const CALL = /(?<![\w.])t\(\s*(['"])((?:\\.|(?!\1).)*)\1/g

function keysIn(source: string): string[] {
  return [...source.matchAll(CALL)].map((m) => m[2].replace(/\\(['"])/g, '$1'))
}

describe('i18n coverage', () => {
  it('finds the literal t() calls', () => {
    expect(keysIn("t('Save') t(\n  \"Don't\"\n)")).toEqual(['Save', "Don't"])
  })

  it('every t() text in the app has an Indonesian entry', () => {
    const missing: string[] = []
    for (const [path, source] of Object.entries(sources)) {
      if (path.includes('/i18n/') || path.includes('.test.')) continue
      for (const key of keysIn(source)) {
        if (!hasTranslation(key)) missing.push(`${key}  (${path})`)
      }
    }
    expect(missing).toEqual([])
  })
})
