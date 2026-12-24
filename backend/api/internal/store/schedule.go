package store

import (
	"database/sql"
	"time"
)

// AllDays is the day mask for every day: bit 0 is Monday, bit 6 is Sunday.
const AllDays uint8 = 127

// DayMinutes is the end of the day, as minutes after midnight. A content with ShowUntil DayMinutes shows until midnight.
const DayMinutes = 1440

// EndsAt is the moment a content stops, as typed. An end at 00:00 is an end with only a date: that whole day still counts,
// so the content stops at the next midnight.
func EndsAt(end sql.NullTime) sql.NullTime {
	if end.Valid && end.Time.Hour() == 0 && end.Time.Minute() == 0 {
		end.Time = end.Time.AddDate(0, 0, 1)
	}
	return end
}

// inZone reads a date and time as typed (the database keeps no zone) on the clock of zone.
func inZone(t time.Time, zone *time.Location) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, zone)
}

// ShowsAt reports whether a content shows at now, to the minute, on the clock of zone (the client's own).
// It must be inside its first and last date and time, on one of its days, and between its hours.
// A start is included and an end is not: 09:00 to 17:00 shows from 09:00 up to 16:59.
// Hours that end before they start run past midnight: 22:00 to 02:00 on Friday shows until Saturday 01:59.
func ShowsAt(c Content, zone *time.Location, now time.Time) bool {
	if c.PromoStart.Valid && now.Before(inZone(c.PromoStart.Time, zone)) {
		return false
	}
	if end := EndsAt(c.PromoEnd); end.Valid && !now.Before(inZone(end.Time, zone)) {
		return false
	}
	n := now.In(zone)
	day := (int(n.Weekday()) + 6) % 7 // time.Sunday is 0; bit 6 is Sunday
	picked := func(day int) bool { return c.ShowDays&(1<<day) != 0 }
	minute := n.Hour()*60 + n.Minute()
	if c.ShowUntil < c.ShowFrom {
		return minute >= c.ShowFrom && picked(day) || minute < c.ShowUntil && picked((day+6)%7) // or it started yesterday
	}
	return picked(day) && minute >= c.ShowFrom && minute < c.ShowUntil
}

// NextChange is the first moment after now when the list of contents that show may be different.
// It is never later than the next midnight, so a screen that waits for it also sees each new day.
func NextChange(list []Content, zone *time.Location, now time.Time) time.Time {
	n := now.In(zone)
	next := time.Date(n.Year(), n.Month(), n.Day()+1, 0, 0, 0, 0, zone)
	sooner := func(t time.Time) {
		if t.After(now) && t.Before(next) {
			next = t
		}
	}
	for _, c := range list {
		sooner(time.Date(n.Year(), n.Month(), n.Day(), 0, c.ShowFrom, 0, 0, zone))
		sooner(time.Date(n.Year(), n.Month(), n.Day(), 0, c.ShowUntil, 0, 0, zone))
		if c.PromoStart.Valid {
			sooner(inZone(c.PromoStart.Time, zone))
		}
		if end := EndsAt(c.PromoEnd); end.Valid {
			sooner(inZone(end.Time, zone))
		}
	}
	return next
}
