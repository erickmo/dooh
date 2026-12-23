import { useEffect, useState, type FormEvent } from 'react'
import { Fingerprint } from 'lucide-react'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { dateTime } from '../format'
import { t } from '../i18n'
import { Button, Dialog, FormField, Icon, TextInput } from '../kit'
import { addFingerprint, fingerprintReady } from '../passkey'

const BASE = '/account'

type Device = { id: number; name: string; created_at: string; last_used_at: string | null }

// The devices that may sign in with a fingerprint. Adding this one asks for the password first.
// The console has its own copy of this file.
export default function FingerprintDialog({ onClose }: { onClose: () => void }) {
  const { data: devices, error: loadError, reload } = useLoad<Device[]>(`${BASE}/passkeys`)
  const [ready, setReady] = useState<boolean>()
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string>()
  const [added, setAdded] = useState(false)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    void fingerprintReady().then(setReady)
  }, [])

  async function run(work: () => Promise<unknown>, isAdd: boolean) {
    setBusy(true)
    setError(undefined)
    setAdded(false)
    try {
      await work()
      setAdded(isAdd)
      setPassword('')
      reload()
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBusy(false)
    }
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!password) {
      setError(t('Enter your current password.'))
      return
    }
    void run(() => addFingerprint(BASE, password), true)
  }

  return (
    <Dialog
      open
      title={t('Fingerprint sign-in')}
      onClose={onClose}
      footer={<Button data-cancel variant="secondary" onClick={onClose}>{t('Close')}</Button>}
    >
      <p className="ui3-muted mb-4">{t('Sign in with your fingerprint, face or screen lock instead of your password. Your fingerprint stays on your device.')}</p>
      {devices && devices.length > 0 && (
        <ul className="mb-5 grid gap-2">
          {devices.map((d) => (
            <li key={d.id} className="flex items-center gap-3">
              <Fingerprint size={20} aria-hidden="true" className="shrink-0 text-brand" />
              <div className="min-w-0 flex-1">
                <strong>{d.name}</strong>
                <div className="ui3-muted text-xs">
                  {d.last_used_at ? t('Last used {when}', { when: dateTime(d.last_used_at) }) : t('Added {when}', { when: dateTime(d.created_at) })}
                </div>
              </div>
              <Button variant="secondary" size="small" disabled={busy} aria-label={t('Remove {name}', { name: d.name })} onClick={() => run(() => api('DELETE', `${BASE}/passkeys/${d.id}`), false)}>
                {t('Remove')}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {ready === false && <p>{t('This device has no fingerprint, face or screen lock that the browser can use. Turn it on in the device settings, or open this page on your phone.')}</p>}
      {ready && (
        <form onSubmit={onSubmit} noValidate className="grid gap-4">
          <FormField id="fp-password" label={t('Current password')} help={t('To make sure it is you.')}>
            <TextInput id="fp-password" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </FormField>
          <Button type="submit" busy={busy} className="ui3-btn--block">
            {t('Add this device')}
          </Button>
        </form>
      )}
      {added && <p role="status" className="mt-4 font-semibold text-emerald-700">{t('Done. Next time, choose fingerprint on the sign-in page.')}</p>}
      {(error ?? loadError) && (
        <p className="ui3-error-box mt-4" role="alert">
          <Icon name="alert" size={15} />
          {error ?? loadError}
        </p>
      )}
    </Dialog>
  )
}
