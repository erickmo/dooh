package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// QR scans. The QR code on a screen holds a short link of this server. A phone that opens it is counted here and sent on
// to the group's own link.

// SetQRCode gives a screen its short code when it has none yet, and returns the code it has now. The code never changes,
// so a photo or a print of the QR code keeps working.
func (s *Store) SetQRCode(ctx context.Context, screenID int64, code string) (string, error) {
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET qr_code = ?, updated_at = updated_at WHERE id = ? AND qr_code IS NULL`, code, screenID); err != nil {
		return "", err
	}
	var got sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT qr_code FROM screens WHERE id = ?`, screenID).Scan(&got)
	return got.String, notFound(err)
}

// QRTarget is where a QR code leads.
type QRTarget struct {
	ScreenID, GroupID int64
	URL               string
}

// QRTargetOf finds where a short code leads now. ErrNotFound when no screen has the code, its group has no link, or its
// client is turned off. The link still works while the QR code is switched off or the screen is not paid, because the code
// may be on a photo or a print.
func (s *Store) QRTargetOf(ctx context.Context, code string) (QRTarget, error) {
	var t QRTarget
	err := s.db.QueryRowContext(ctx, `SELECT s.id, s.group_id, g.qr_url FROM screens s JOIN screen_groups g ON g.id = s.group_id JOIN clients c ON c.id = s.client_id
		WHERE s.qr_code = ? AND g.qr_url <> '' AND c.active = 1`, code).Scan(&t.ScreenID, &t.GroupID, &t.URL)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	return t, err
}

// CountScan adds one scan to the hour of at.
func (s *Store) CountScan(ctx context.Context, t QRTarget, phone string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO qr_scans (group_id, hour, screen_id, phone, scans) VALUES (?, ?, ?, ?, 1) ON DUPLICATE KEY UPDATE scans = scans + 1`,
		t.GroupID, at.UTC().Truncate(time.Hour), t.ScreenID, phone)
	return err
}

// QRScans are the scans of one group over the last days, on the client's own clock.
type QRScans struct {
	Total   int            `json:"total"`
	Days    []DayScans     `json:"days"`   // every day, oldest first; the last one is today
	Hours   [24]int        `json:"hours"`  // by hour of the day
	Week    [7][24]int     `json:"week"`   // by day of the week, Monday first, and hour of the day
	Phones  map[string]int `json:"phones"` // "android", "iphone" and "other"
	Screens []ScreenScans  `json:"screens"`
}

type DayScans struct {
	Day   string `json:"day"` // "2026-12-24"
	Scans int    `json:"scans"`
}

type ScreenScans struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"` // "" when the screen was deleted
	Scans int    `json:"scans"`
}

// GroupScans reads the scans of a group for the last `days` days up to now, today included. The caller has checked that the
// group is the client's own.
func (s *Store) GroupScans(ctx context.Context, groupID int64, days int, zone *time.Location, now time.Time) (QRScans, error) {
	out := QRScans{Days: make([]DayScans, days), Phones: map[string]int{"android": 0, "iphone": 0, "other": 0}, Screens: []ScreenScans{}}
	local := now.In(zone)
	first := time.Date(local.Year(), local.Month(), local.Day()-days+1, 0, 0, 0, 0, zone)
	at := map[string]int{}
	for i := range out.Days {
		out.Days[i].Day = first.AddDate(0, 0, i).Format(time.DateOnly)
		at[out.Days[i].Day] = i
	}
	rows, err := s.db.QueryContext(ctx, `SELECT q.hour, q.screen_id, COALESCE(s.name, ''), q.phone, q.scans FROM qr_scans q LEFT JOIN screens s ON s.id = q.screen_id
		WHERE q.group_id = ? AND q.hour >= ? ORDER BY s.name, q.screen_id`, groupID, first.UTC())
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var hour time.Time
		var sc ScreenScans
		var phone string
		if err := rows.Scan(&hour, &sc.ID, &sc.Name, &phone, &sc.Scans); err != nil {
			return out, err
		}
		hour = hour.In(zone)
		i, ok := at[hour.Format(time.DateOnly)]
		if !ok {
			continue
		}
		out.Total += sc.Scans
		out.Days[i].Scans += sc.Scans
		out.Hours[hour.Hour()] += sc.Scans
		out.Week[(int(hour.Weekday())+6)%7][hour.Hour()] += sc.Scans
		out.Phones[phone] += sc.Scans
		if n := len(out.Screens); n > 0 && out.Screens[n-1].ID == sc.ID {
			out.Screens[n-1].Scans += sc.Scans
		} else {
			out.Screens = append(out.Screens, sc)
		}
	}
	return out, rows.Err()
}
