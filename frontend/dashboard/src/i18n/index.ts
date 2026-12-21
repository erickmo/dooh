// Language of the client dashboard: Bahasa Indonesia (the default) or English.
// t() takes the English text as its key and returns the Indonesian text when the language is id.
// The choice is kept in this browser. Changing it reloads the page, so every label is read again.
import dictA from './dict-a'
import dictB from './dict-b'
import dictC from './dict-c'
import dictD from './dict-d'

export type Lang = 'id' | 'en'

const KEY = 'dooh.lang'
const dict: Record<string, string> = { ...dictA, ...dictB, ...dictC, ...dictD }

function stored(): Lang {
  try {
    return localStorage.getItem(KEY) === 'en' ? 'en' : 'id'
  } catch {
    return 'id'
  }
}

let current: Lang = stored()
document.documentElement.lang = current

export function lang(): Lang {
  return current
}

// Saves the language, then reloads the page so every label shows in it.
export function setLang(next: Lang) {
  try {
    localStorage.setItem(KEY, next)
  } catch {
    // storage is blocked: the choice lasts this visit only
  }
  window.location.reload()
}

// True when the text has an Indonesian entry. The coverage test uses it to find missing translations.
export function hasTranslation(text: string): boolean {
  return Object.hasOwn(dict, text)
}

// t('Save') gives the Indonesian word when the language is id. Values go in {name} places:
// t('Showing {n} of {total}', { n, total }). A text with no translation stays English.
export function t(text: string, values?: Record<string, string | number>): string {
  // Own entries only: the text can come from the server, and a word such as "constructor" must not find a built-in.
  let out = current === 'id' && Object.hasOwn(dict, text) ? dict[text] : text
  if (values) {
    for (const [name, value] of Object.entries(values)) {
      out = out.split(`{${name}}`).join(String(value))
    }
  }
  return out
}
