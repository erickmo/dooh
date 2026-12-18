package store

import (
	"context"
	"database/sql"
	"time"
)

// PromoSummary counts one client's promo slides by their dates, against day. Only the calendar date of day is used.
// Running: started (or no start date) and not ended (or no end date). Ended: end date before day.
// Starting soon: start date after day, within the next 14 days. NewestAt is when the newest slide was added (nil when there are none).
type PromoSummary struct {
	Total        int
	Running      int
	Ended        int
	StartingSoon int
	NewestAt     *time.Time
}

// PromoSummary returns the promo counts of one client. Slides of other clients are not counted.
// The day is passed in (the server gives Jakarta's date), so the database's own clock and time zone do not matter.
func (s *Store) PromoSummary(ctx context.Context, clientID int64, day time.Time) (PromoSummary, error) {
	today := day.Format("2006-01-02")
	soon := day.AddDate(0, 0, 14).Format("2006-01-02")
	var out PromoSummary
	var newest sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),
		COALESCE(SUM(CASE WHEN (k.promo_start IS NULL OR DATE(k.promo_start) <= ?) AND (k.promo_end IS NULL OR DATE(k.promo_end) >= ?) THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN DATE(k.promo_end) < ? THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN DATE(k.promo_start) > ? AND DATE(k.promo_start) <= ? THEN 1 ELSE 0 END), 0),
		MAX(k.created_at)
		FROM contents k JOIN station_groups g ON g.id = k.group_id WHERE g.client_id = ?`,
		today, today, today, today, soon, clientID).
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

// RunningOn reports whether a slide shows on the calendar date of day. Only the dates count, never the time of day:
// a slide starting on day at 15:00 shows that whole day. A missing start or end date means no limit on that side.
func RunningOn(c Content, day time.Time) bool {
	today := day.Format("2006-01-02")
	if c.PromoStart.Valid && c.PromoStart.Time.Format("2006-01-02") > today {
		return false
	}
	if c.PromoEnd.Valid && c.PromoEnd.Time.Format("2006-01-02") < today {
		return false
	}
	return true
}

// ScreenCounts returns how many screens each group of a client has, keyed by group id. A group with no screens is not in the map.
func (s *Store) ScreenCounts(ctx context.Context, clientID int64) (map[int64]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT group_id, COUNT(*) FROM stations WHERE client_id = ? GROUP BY group_id`, clientID)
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
