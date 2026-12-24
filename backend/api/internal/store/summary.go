package store

import (
	"context"
	"database/sql"
	"time"
)

// PromoSummary counts one client's promo slides by their first and last date and time, against now (see EndsAt).
// The days of the week and the hours of a slide do not count here.
// Running: started (or no start) and not ended (or no end). Ended: the end has passed.
// Starting soon: the start is still to come, within the next 14 days. NewestAt is when the newest slide was added (nil when there are none).
type PromoSummary struct {
	Total        int
	Running      int
	Ended        int
	StartingSoon int
	NewestAt     *time.Time
}

// PromoSummary returns the promo counts of one client. Slides of other clients are not counted.
// now is passed in on the client's own clock, so the database's own clock and time zone do not matter.
func (s *Store) PromoSummary(ctx context.Context, clientID int64, now time.Time) (PromoSummary, error) {
	at := now.Format("2006-01-02 15:04:05")
	soon := now.AddDate(0, 0, 15).Format("2006-01-02")                                                             // the midnight after the 14th day
	const ends = `CASE WHEN TIME(k.promo_end) < '00:01:00' THEN k.promo_end + INTERVAL 1 DAY ELSE k.promo_end END` // as EndsAt
	var out PromoSummary
	var newest sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),
		COALESCE(SUM(CASE WHEN (k.promo_start IS NULL OR k.promo_start <= ?) AND (k.promo_end IS NULL OR `+ends+` > ?) THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN `+ends+` <= ? THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN k.promo_start > ? AND k.promo_start < ? THEN 1 ELSE 0 END), 0),
		MAX(k.created_at)
		FROM contents k JOIN screen_groups g ON g.id = k.group_id WHERE g.client_id = ?`,
		at, at, at, at, soon, clientID).
		Scan(&out.Total, &out.Running, &out.Ended, &out.StartingSoon, &newest)
	if err != nil {
		return PromoSummary{}, err
	}
	if newest.Valid {
		t := newest.Time
		out.NewestAt = &t
	}
	return out, nil
}

// ScreenCounts returns how many screens each group of a client has, keyed by group id. A group with no screens is not in the map.
func (s *Store) ScreenCounts(ctx context.Context, clientID int64) (map[int64]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT group_id, COUNT(*) FROM screens WHERE client_id = ? AND group_id IS NOT NULL GROUP BY group_id`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		var groupID int64
		var n int
		if err := rows.Scan(&groupID, &n); err != nil {
			return nil, err
		}
		out[groupID] = n
	}
	return out, rows.Err()
}
