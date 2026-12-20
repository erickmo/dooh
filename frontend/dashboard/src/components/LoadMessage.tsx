import { Button } from '../kit'
import { t } from '../i18n'

export type LoadState<T> = { data?: T; error?: string; loading: boolean; reload: () => void }

// The loading and failure line for a card or a screen that cannot draw without its data.
export function LoadMessage({ state, failText = t('Could not load.') }: { state: LoadState<unknown>; failText?: string }) {
  if (state.error) {
    return (
      <p className="ui3-muted p-5">
        {failText} <Button variant="secondary" size="small" onClick={state.reload}>{t('Try again')}</Button>
      </p>
    )
  }
  if (state.data === undefined) return <p className="ui3-muted p-5">{t('Loading…')}</p>
  return null
}
