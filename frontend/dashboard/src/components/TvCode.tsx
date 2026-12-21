import { useEffect, useState } from 'react'
import { api, errorText } from '../api'
import { Button, Icon } from '../kit'
import { t } from '../i18n'

// What POST /admin/screens/{id}/tv-code answers.
type TvCodeReply = { code: string; expires_at: string; minutes: number }

// The short way to open a screen on a TV: the TV opens /tv on this site and types six digits, instead of the long
// screen link. A code is made when asked for, works once and for a few minutes, and the page forgets it when its
// time is up, so a stale code is never read off the screen.
export default function TvCode({ screenId }: { screenId: number }) {
  const [code, setCode] = useState<TvCodeReply>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  useEffect(() => {
    if (!code) return
    const timer = window.setTimeout(() => setCode(undefined), code.minutes * 60 * 1000)
    return () => window.clearTimeout(timer)
  }, [code])

  async function getCode() {
    setBusy(true)
    setError(undefined)
    try {
      setCode(await api<TvCodeReply>('POST', `/admin/screens/${screenId}/tv-code`))
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="st-tv">
      <p className="st-tv-title">{t('Easier with a TV remote: a 6-digit code')}</p>
      <p className="ui3-muted text-sm">
        {t('On the TV, open this address and type the code:')} <strong className="st-tv-address">{window.location.host}/tv</strong>
      </p>
      {code && (
        <>
          <p className="st-tv-code" aria-label={t('TV code {code}', { code: code.code.split('').join(' ') })}>
            {code.code.slice(0, 3)} {code.code.slice(3)}
          </p>
          <p className="ui3-muted text-xs" role="status">
            {t('The code works once, for {minutes} minutes. Then get a new one.', { minutes: code.minutes })}
          </p>
        </>
      )}
      {error && (
        <div className="ui3-error-box" role="alert">
          <Icon name="alert" size={15} />
          {error}
        </div>
      )}
      <div>
        <Button variant="secondary" busy={busy} onClick={getCode}>
          {code ? t('Get a new code') : t('Get a TV code')}
        </Button>
      </div>
    </div>
  )
}
