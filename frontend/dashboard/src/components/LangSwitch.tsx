import { lang, setLang, t, type Lang } from '../i18n'

// Two choices: Bahasa Indonesia and English. Each name is shown in its own language. The choice is kept in this browser.
export default function LangSwitch() {
  const current = lang()
  const option = (value: Lang, label: string) => (
    <button
      type="button"
      className={`lang-option${current === value ? ' on' : ''}`}
      aria-pressed={current === value}
      onClick={() => {
        if (current !== value) setLang(value)
      }}
    >
      {label}
    </button>
  )
  return (
    <div className="lang-switch" role="group" aria-label={t('Language')}>
      {option('id', 'Bahasa Indonesia')}
      {option('en', 'English')}
    </div>
  )
}
