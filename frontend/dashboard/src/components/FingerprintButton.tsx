import { useEffect, useState } from 'react'
import { Fingerprint } from 'lucide-react'
import { t } from '../i18n'
import { Button } from '../kit'
import { fingerprintReady } from '../passkey'

// The sign-in page's second way in. It shows only on a device that can check a fingerprint, face or screen lock.
// The console has its own copy of this file.
export default function FingerprintButton({ disabled, onClick }: { disabled: boolean; onClick: () => void }) {
  const [ready, setReady] = useState(false)
  useEffect(() => {
    void fingerprintReady().then(setReady)
  }, [])
  if (!ready) return null
  return (
    <Button variant="secondary" className="ui3-btn--block mt-3" disabled={disabled} onClick={onClick}>
      <Fingerprint size={18} aria-hidden="true" />
      {t('Sign in with fingerprint')}
    </Button>
  )
}
