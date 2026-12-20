import { lang, setLang, t, type Lang } from '../i18n'

// Two choices: Bahasa Indonesia and English. Each name is shown in its own language. The choice is kept in this browser.
export default function LangSwitch() {
  const current = lang()
  const option = (value: Lang, label: string) => (
    <button
      type="button"
      className={`px-2.5 py-1 text-xs font-medium rounded ${current === value ? 'bg-brand text-white' : 'text-body hover:bg-sunken'}`}
      aria-pressed={current === value}
      onClick={() => {
        if (current !== value) setLang(value)
      }}
    >
      {label}
    </button>
  )
  return (
    <div className="inline-flex gap-0.5 rounded-md border border-line bg-surface p-0.5" role="group" aria-label={t('Language')}>
      {option('id', 'Bahasa Indonesia')}
      {option('en', 'English')}
    </div>
  )
}
