package store

import (
	"context"
	"database/sql"
	"time"
)

// What the screens really showed, and when they were connected. A screen counts what is on it and sends the numbers about
// once a minute; the server notes the times a screen is connected by itself (TouchScreen).

// ScreenOnlineGap is the longest silence inside one connected time. A longer silence is a time the screen was not connected.
const ScreenOnlineGap = 3 * time.Minute

// markOnline makes the screen's last connected time run on to now, or starts a new one after a silence.
func (s *Store) markOnline(ctx context.Context, screenID int64, now time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE screen_online SET until_at = ? WHERE screen_id = ? AND until_at >= ? ORDER BY from_at DESC LIMIT 1`,
		now, screenID, now.Add(-ScreenOnlineGap))
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n > 0 {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT IGNORE INTO screen_online (screen_id, from_at, until_at) VALUES (?, ?, ?)`, screenID, now, now)
	return err
}

// Shown is how often one slide or banner came on a screen, and for how many seconds in all.
type Shown struct{ Times, Seconds int }

// AddShown adds what one screen showed to that day (a date in the client's zone). An id that is not a content of the
// screen's group is left out: it was deleted a moment ago, or never was one.
func (s *Store) AddShown(ctx context.Context, screenID, groupID int64, day string, shown map[int64]Shown) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT id, kind, IF(name <> '', name, caption) FROM contents WHERE group_id = ? ORDER BY id`, groupID)
		if err != nil {
			return err
		}
		defer rows.Close()
		var args [][]any
		for rows.Next() {
			var id int64
			var kind, name string
			if err := rows.Scan(&id, &kind, &name); err != nil {
				return err
			}
			if n, ok := shown[id]; ok {
				args = append(args, []any{groupID, day, screenID, id, kind, name, n.Times, n.Seconds})
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, a := range args {
			if _, err := tx.ExecContext(ctx, `INSERT INTO content_shown (group_id, day, screen_id, content_id, kind, name, times, seconds) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
				ON DUPLICATE KEY UPDATE kind = VALUES(kind), name = VALUES(name), times = times + VALUES(times), seconds = seconds + VALUES(seconds)`, a...); err != nil {
				return err
			}
		}
		return nil
	})
}

// GroupShown is one month of a group: what its screens showed, and how long they were connected.
type GroupShown struct {
	Month    string         `json:"month"` // "2026-12"
	Since    *string        `json:"since"` // the first day with numbers, in any month; null when there is none
	Contents []ContentShown `json:"contents"`
	Days     []DayShown     `json:"days"` // every day of the month
	Screens  []ScreenShown  `json:"screens"`
}

type ContentShown struct {
	ID      int64  `json:"id"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`    // its last name, also after it was deleted
	Deleted bool   `json:"deleted"` // it is no longer in the group
	Times   int    `json:"times"`   // 0 for a banner: it stays on, over the slides
	Seconds int    `json:"seconds"`
	Days    int    `json:"days"` // the number of days it was shown
}

type DayShown struct {
	Day   string `json:"day"`
	Times int    `json:"times"`
}

type ScreenShown struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"` // "" when the screen was deleted
	Times     int    `json:"times"`
	Connected int    `json:"connected"` // seconds
}

// GroupShown reads the month that starts at first (midnight on the client's clock). The caller has checked that the group
// is the client's own.
func (s *Store) GroupShown(ctx context.Context, groupID int64, first time.Time) (GroupShown, error) {
	next := first.AddDate(0, 1, 0)
	from, to := first.Format(time.DateOnly), next.Format(time.DateOnly)
	out := GroupShown{Month: first.Format("2006-01"), Contents: []ContentShown{}, Days: []DayShown{}, Screens: []ScreenShown{}}
	for d := first; d.Before(next); d = d.AddDate(0, 0, 1) {
		out.Days = append(out.Days, DayShown{Day: d.Format(time.DateOnly)})
	}
	var since sql.NullTime
	if err := s.db.QueryRowContext(ctx, `SELECT MIN(day) FROM content_shown WHERE group_id = ?`, groupID).Scan(&since); err != nil {
		return out, err
	}
	if since.Valid {
		day := since.Time.Format(time.DateOnly)
		out.Since = &day
	}
	// the newest row of a content has its last name
	err := s.each(ctx, func(rows *sql.Rows) error {
		var c ContentShown
		err := rows.Scan(&c.ID, &c.Kind, &c.Name, &c.Deleted, &c.Times, &c.Seconds, &c.Days)
		out.Contents = append(out.Contents, c)
		return err
	}, `SELECT x.content_id, COALESCE(MAX(c.kind), SUBSTRING_INDEX(GROUP_CONCAT(x.kind ORDER BY x.day DESC), ',', 1)),
			COALESCE(MAX(IF(c.name <> '', c.name, c.caption)), SUBSTRING_INDEX(GROUP_CONCAT(x.name ORDER BY x.day DESC SEPARATOR '\n'), '\n', 1)),
			MAX(c.id) IS NULL, SUM(x.times), SUM(x.seconds), COUNT(DISTINCT x.day)
		FROM content_shown x LEFT JOIN contents c ON c.id = x.content_id
		WHERE x.group_id = ? AND x.day >= ? AND x.day < ? GROUP BY x.content_id ORDER BY SUM(x.times) DESC, SUM(x.seconds) DESC, x.content_id`, groupID, from, to)
	if err != nil {
		return out, err
	}
	err = s.each(ctx, func(rows *sql.Rows) error {
		var day time.Time
		var times int
		err := rows.Scan(&day, &times)
		if err == nil {
			out.Days[day.Day()-1].Times = times
		}
		return err
	}, `SELECT day, SUM(times) FROM content_shown WHERE group_id = ? AND day >= ? AND day < ? GROUP BY day`, groupID, from, to)
	if err != nil {
		return out, err
	}
	// the group's screens of now, and the screens that showed its slides this month and were deleted or moved
	at := map[int64]int{}
	err = s.each(ctx, func(rows *sql.Rows) error {
		var c ScreenShown
		err := rows.Scan(&c.ID, &c.Name, &c.Times)
		at[c.ID] = len(out.Screens)
		out.Screens = append(out.Screens, c)
		return err
	}, `SELECT i.id, COALESCE(s.name, ''), COALESCE(x.times, 0)
		FROM (SELECT id FROM screens WHERE group_id = ? UNION SELECT screen_id FROM content_shown WHERE group_id = ? AND day >= ? AND day < ?) i
		LEFT JOIN screens s ON s.id = i.id
		LEFT JOIN (SELECT screen_id, SUM(times) AS times FROM content_shown WHERE group_id = ? AND day >= ? AND day < ? GROUP BY screen_id) x ON x.screen_id = i.id
		ORDER BY s.name IS NULL, s.name, i.id`, groupID, groupID, from, to, groupID, from, to)
	if err != nil {
		return out, err
	}
	for id, i := range at {
		spans, err := s.onlineSpans(ctx, id, first, next)
		if err != nil {
			return out, err
		}
		for _, sp := range spans {
			out.Screens[i].Connected += int(sp[1].Sub(sp[0]).Seconds())
		}
	}
	return out, nil
}

// each runs a query and calls fn on each row.
func (s *Store) each(ctx context.Context, fn func(*sql.Rows) error, query string, args ...any) error {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// onlineSpans reads the times a screen was connected between two moments, cut to those moments, oldest first.
func (s *Store) onlineSpans(ctx context.Context, screenID int64, from, to time.Time) ([][2]time.Time, error) {
	var out [][2]time.Time
	err := s.each(ctx, func(rows *sql.Rows) error {
		var a, b time.Time
		if err := rows.Scan(&a, &b); err != nil {
			return err
		}
		if a.Before(from) {
			a = from
		}
		if b.After(to) {
			b = to
		}
		out = append(out, [2]time.Time{a, b})
		return nil
	}, `SELECT from_at, until_at FROM screen_online WHERE screen_id = ? AND from_at < ? AND until_at >= ? ORDER BY from_at`, screenID, to.UTC(), from.UTC())
	return out, err
}

// ScreenOnline is when one screen was connected, day by day on the client's own clock.
type ScreenOnline struct {
	Since *time.Time  `json:"since"` // the first connection that was noted; null when there is none
	Days  []DayOnline `json:"days"`  // newest first; the first one is today
}

type DayOnline struct {
	Day     string   `json:"day"`
	Minutes int      `json:"minutes"`
	Spans   [][2]int `json:"spans"` // from and until, as minutes after midnight on the clock; 1440 is the end of the day
}

// ScreenOnline reads the last `days` days of a screen up to now, today included. The caller has checked that the screen is
// the client's own.
func (s *Store) ScreenOnline(ctx context.Context, screenID int64, days int, zone *time.Location, now time.Time) (ScreenOnline, error) {
	out := ScreenOnline{Days: make([]DayOnline, days)}
	var since sql.NullTime
	if err := s.db.QueryRowContext(ctx, `SELECT MIN(from_at) FROM screen_online WHERE screen_id = ?`, screenID).Scan(&since); err != nil {
		return out, err
	}
	if since.Valid {
		out.Since = &since.Time
	}
	local := now.In(zone)
	midnight := func(back int) time.Time {
		return time.Date(local.Year(), local.Month(), local.Day()-back, 0, 0, 0, 0, zone)
	}
	spans, err := s.onlineSpans(ctx, screenID, midnight(days-1), midnight(-1))
	if err != nil {
		return out, err
	}
	for i := range out.Days {
		start, end := midnight(i), midnight(i-1)
		d := DayOnline{Day: start.Format(time.DateOnly), Spans: [][2]int{}}
		var total time.Duration
		for _, sp := range spans {
			a, b := sp[0].In(zone), sp[1].In(zone)
			if !a.Before(end) || b.Before(start) {
				continue
			}
			from, until := 0, 1440
			if a.After(start) {
				from = a.Hour()*60 + a.Minute()
			} else {
				a = start
			}
			if b.Before(end) {
				until = b.Hour()*60 + b.Minute()
			} else {
				b = end
			}
			total += b.Sub(a)
			d.Spans = append(d.Spans, [2]int{from, until})
		}
		d.Minutes = int(total.Minutes())
		out.Days[i] = d
	}
	return out, nil
}
