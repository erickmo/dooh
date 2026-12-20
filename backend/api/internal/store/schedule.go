package store

import "time"

// AllDays is the day mask for every day: bit 0 is Monday, bit 6 is Sunday.
const AllDays uint8 = 127

// DayMinutes is the end of the day, as minutes after midnight. A content with ShowUntil DayMinutes shows until midnight.
const DayMinutes = 1440

// ShowsAt reports whether a content shows at now, on the weekday and time of day in zone.
// It only looks at the day of the week and the time: the dates are checked by RunningOn.
// The time includes ShowFrom and excludes ShowUntil, so 09:00 to 17:00 shows from 09:00 up to 16:59.
func ShowsAt(c Content, zone *time.Location, now time.Time) bool {
	n := now.In(zone)
	bit := uint8(1) << ((int(n.Weekday()) + 6) % 7) // time.Sunday is 0; bit 6 is Sunday
	if c.ShowDays&bit == 0 {
		return false
	}
	minute := n.Hour()*60 + n.Minute()
	return minute >= c.ShowFrom && minute < c.ShowUntil
}
