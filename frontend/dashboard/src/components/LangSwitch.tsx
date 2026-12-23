import { lang, setLang, t, type Lang } from '../i18n'

const LANGS: { value: Lang; short: string; name: string }[] = [
  { value: 'id', short: 'ID', name: 'Bahasa Indonesia' },
  { value: 'en', short: 'EN', name: 'English' },
]

// The language toggle: ID or EN, with a knob that sits on the one in use. The choice is kept in this browser.
export default function LangSwitch() {
  const current = lang()
  return (
    <span className="lang-toggle" data-lang={current} role="group" aria-label={t('Language')}>
      {LANGS.map((l) => (
        <button key={l.value} type="button" lang={l.value} aria-label={l.name} title={l.name} aria-pressed={current === l.value} onClick={() => current !== l.value && setLang(l.value)}>
          {l.short}
        </button>
      ))}
    </span>
  )
}
