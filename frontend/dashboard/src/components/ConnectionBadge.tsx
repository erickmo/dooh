import { StatusBadge } from '../kit'
import type { Screen } from '../types'
import { t } from '../i18n'

// How a screen connects now, as the server reports it: online, offline, not connected yet, or turned off.
export default function ConnectionBadge({ connection }: { connection: Screen['connection'] }) {
  switch (connection) {
    case 'online':
      return <StatusBadge label={t('Online')} tone="success" />
    case 'offline':
      return <StatusBadge label={t('Offline')} tone="danger" />
    case 'never':
      return <StatusBadge label={t('Not connected yet')} tone="neutral" />
    default:
      return <StatusBadge label={t('Turned off')} tone="neutral" />
  }
}
