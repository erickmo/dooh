import { t } from '../i18n'
// The special events a group can show on its screens: a colored frame and the event's colors (see .ev- in the player's app.css).
// '' means no event. Keep the ids in step with specialEvents in backend/api/internal/server/server.go.
export const EVENTS: { value: string; label: string }[] = [
  { value: '', label: t('None') },
  { value: 'christmas', label: t('Christmas') },
  { value: 'new-year', label: t('New Year') },
  { value: 'eid', label: t('Eid') },
  { value: 'ramadan', label: t('Ramadan') },
  { value: 'valentine', label: t("Valentine's Day") },
  { value: 'independence', label: t('Independence Day') },
  { value: 'double-date', label: t('Double Date') },
  { value: 'chinese-new-year', label: t('Chinese New Year') },
]
