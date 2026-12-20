// @vitest-environment jsdom
// Every text passed to t() in the app must have an Indonesian entry in dict-a..d.
// Reads the source as text, so a label that is forgotten fails here, not on the screen.
import { describe, expect, it } from 'vitest'
import { hasTranslation } from './index'

const sources = import.meta.glob('../**/*.{ts,tsx}', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

// t('text') or t("text") with the text as a plain literal. The lookbehind skips names that end in t, such as format(.
const CALL = /(?<![\w.])t\(\s*(['"])((?:\\.|(?!\1).)*)\1/g
// t(cond ? 'a' : 'b'): a t() call whose arguments hold a question mark. Each quoted part there is a text too.
const TERNARY = /(?<![\w.])t\(([^()]*\?[^()]*)\)/g
const QUOTED = /(['"])((?:\\.|(?!\1).)*)\1/g

function unescape(text: string): string {
  return text.replace(/\\(['"])/g, '$1')
}

function keysIn(source: string): string[] {
  return [...source.matchAll(CALL)].map((m) => unescape(m[2]))
}

function branchKeysIn(source: string): string[] {
  // An empty branch (for example a default of '') is not a text to translate.
  return [...source.matchAll(TERNARY)].flatMap((m) => [...m[1].matchAll(QUOTED)].map((q) => unescape(q[2]))).filter((text) => text.trim() !== '')
}

describe('i18n coverage', () => {
  it('finds the literal t() calls and the texts in their ? : branches', () => {
    expect(keysIn("t('Save') t(\n  \"Don't\"\n)")).toEqual(['Save', "Don't"])
    expect(branchKeysIn("t(total === 1 ? 'item' : 'items')")).toEqual(['item', 'items'])
  })

  it('every t() text in the app has an Indonesian entry', () => {
    const missing: string[] = []
    for (const [path, source] of Object.entries(sources)) {
      if (path.includes('/i18n/') || path.includes('.test.')) continue
      for (const key of [...keysIn(source), ...branchKeysIn(source)]) {
        if (!hasTranslation(key)) missing.push(`${key}  (${path})`)
      }
    }
    expect(missing).toEqual([])
  })
})
