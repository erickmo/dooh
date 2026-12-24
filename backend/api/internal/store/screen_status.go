package store

import (
	"context"
	"time"
)

// ScreenSeenGap is the least time between two saved connections of one screen. A screen that connects often
// writes to the database at most once per gap.
const ScreenSeenGap = time.Minute

// TouchScreen records that a screen connected at now. It writes only when the saved time is older than ScreenSeenGap.
// The same write also goes into the screen's connected times (markOnline).
// updated_at is set to itself, so a connection does not look like a change to the screen's settings.
func (s *Store) TouchScreen(ctx context.Context, id int64, now time.Time) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE screens SET last_seen_at = ?, updated_at = updated_at WHERE id = ? AND (last_seen_at IS NULL OR last_seen_at < ?)`,
		now, id, now.Add(-ScreenSeenGap))
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return err
	}
	return s.markOnline(ctx, id, now)
}
