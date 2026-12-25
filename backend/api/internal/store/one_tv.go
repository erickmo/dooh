package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// One screen is for one TV. The TV that shows a screen holds it, and renews that with every request and ping. Another TV
// that opens the same link is refused until the first one has been silent for TVHoldFor.

// TVHoldFor is how long a silent TV keeps its screen. A TV pings every 25 seconds.
const TVHoldFor = 90 * time.Second

// HoldScreen lets one page hold the screen with this key. With an old key it returns "device": the client made a new key, so
// the screen is for another TV now. device names the browser, tab the page in it; both are "" for a player from
// before 2026-12-25, which does not send them. open is true when the page starts: a page that starts takes the screen over
// from an older page in the same browser, so a reload works at once. It returns "" when the page may show the screen, "tab"
// when a newer page in the same browser took over, and "device" when another TV holds it.
func (s *Store) HoldScreen(ctx context.Context, key, device, tab string, open bool, now time.Time) (string, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE screens SET tv_device = ?, tv_tab = ?, tv_held_at = ?, updated_at = updated_at
		WHERE screen_key = ? AND (tv_held_at IS NULL OR tv_held_at < ? OR (tv_device = ? AND (tv_tab = ? OR ?)) OR (tv_device = '' AND ?))`,
		device, tab, now, key, now.Add(-TVHoldFor), device, tab, open, open)
	if err != nil {
		return "", err
	}
	if n, err := res.RowsAffected(); err != nil || n > 0 {
		return "", err
	}
	// no row changed: another page holds it, or this page wrote the same moment already
	var heldBy, heldTab string
	err = s.db.QueryRowContext(ctx, `SELECT tv_device, tv_tab FROM screens WHERE screen_key = ?`, key).Scan(&heldBy, &heldTab)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "device", nil
	case err != nil:
		return "", err
	case heldBy != device:
		return "device", nil
	case heldTab != tab:
		return "tab", nil
	}
	return "", nil
}
