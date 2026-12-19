// The special events a group can show on its screens: a colored frame and the event's colors (see .ev- in the player's app.css).
// '' means no event. Keep the ids in step with specialEvents in backend/api/internal/server/server.go.
export const EVENTS: { value: string; label: string }[] = [
  { value: '', label: 'None' },
  { value: 'christmas', label: 'Christmas' },
  { value: 'new-year', label: 'New Year' },
  { value: 'eid', label: 'Eid' },
  { value: 'ramadan', label: 'Ramadan' },
  { value: 'valentine', label: "Valentine's Day" },
  { value: 'independence', label: 'Independence Day' },
  { value: 'double-date', label: 'Double Date' },
  { value: 'chinese-new-year', label: 'Chinese New Year' },
]
