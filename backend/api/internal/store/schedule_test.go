package store

import (
	"database/sql"
	"testing"
	"time"
)

func TestShowsAt(t *testing.T) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	// 2026-12-21 is a Monday. Jakarta is UTC+7, so 02:00 UTC is 09:00 there.
	if time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC).Weekday() != time.Monday {
		t.Fatal("test date is not a Monday")
	}
	at := func(day, hour, min int) time.Time { // Jakarta wall-clock time on December 2026
		return time.Date(2026, 12, day, hour, min, 0, 0, jakarta)
	}
	work := Content{ShowDays: AllDays, ShowFrom: 9 * 60, ShowUntil: 17 * 60}
	weekdays := Content{ShowDays: 0b0011111, ShowFrom: 0, ShowUntil: DayMinutes} // Monday to Friday, all day

	typed := func(day, hour, min int) sql.NullTime { // as the database gives it: no zone
		return sql.NullTime{Time: time.Date(2026, 12, day, hour, min, 0, 0, time.UTC), Valid: true}
	}
	dated := func(start, end sql.NullTime) Content {
		return Content{ShowDays: AllDays, ShowUntil: DayMinutes, PromoStart: start, PromoEnd: end}
	}
	none := sql.NullTime{}

	night := Content{ShowDays: 1 << 4, ShowFrom: 22 * 60, ShowUntil: 2 * 60} // Friday 22:00 to Saturday 02:00

	cases := []struct {
		name string
		c    Content
		now  time.Time
		want bool
	}{
		{"always shows when nothing is set", Content{ShowDays: AllDays, ShowUntil: DayMinutes}, at(21, 3, 15), true},
		{"start time is included", work, at(21, 9, 0), true},
		{"one minute before start is out", work, at(21, 8, 59), false},
		{"last minute before end is in", work, at(21, 16, 59), true},
		{"end time is excluded", work, at(21, 17, 0), false},
		{"Monday in the day mask", weekdays, at(21, 12, 0), true},
		{"Saturday not in weekday mask", weekdays, at(26, 12, 0), false},
		{"Sunday not in weekday mask", weekdays, at(27, 12, 0), false},
		{"Sunday in an all-days mask", work, at(27, 10, 0), true},
		{"time is taken in the client zone, not UTC", work, time.Date(2026, 12, 21, 2, 0, 0, 0, time.UTC), true},
		{"UTC 09:00 is 16:00 in Jakarta, still in", work, time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC), true},
		{"UTC 10:30 is 17:30 in Jakarta, out", work, time.Date(2026, 12, 21, 10, 30, 0, 0, time.UTC), false},
		{"one minute before the first date and time", dated(typed(21, 9, 30), none), at(21, 9, 29), false},
		{"on the first minute", dated(typed(21, 9, 30), none), at(21, 9, 30), true},
		{"on the last minute", dated(none, typed(21, 18, 45)), at(21, 18, 44), true},
		{"stops at the end minute", dated(none, typed(21, 18, 45)), at(21, 18, 45), false},
		{"an end with only a date keeps that whole day", dated(none, typed(21, 0, 0)), at(21, 23, 59), true},
		{"an end with only a date stops at midnight", dated(none, typed(21, 0, 0)), at(22, 0, 0), false},
		{"Friday night before midnight", night, at(25, 23, 59), true},
		{"Friday night after midnight, on Saturday", night, at(26, 1, 59), true},
		{"Friday night stops on Saturday", night, at(26, 2, 0), false},
		{"Friday morning belongs to Thursday night", night, at(25, 1, 0), false},
		{"Saturday evening is not picked", night, at(26, 22, 0), false},
		{"Friday evening before the start", night, at(25, 21, 59), false},
		{"Sunday night runs into Monday", Content{ShowDays: 1 << 6, ShowFrom: 22 * 60, ShowUntil: 2 * 60}, at(21, 1, 0), true},
		{"the last date and time cuts the night", Content{ShowDays: AllDays, ShowFrom: 22 * 60, ShowUntil: 2 * 60, PromoEnd: typed(21, 0, 0)}, at(22, 0, 30), false},
		{"inside the dates but outside the hours", Content{ShowDays: AllDays, ShowFrom: 540, ShowUntil: 1020, PromoStart: typed(20, 0, 0)}, at(21, 8, 0), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ShowsAt(tc.c, jakarta, tc.now); got != tc.want {
				t.Fatalf("ShowsAt = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNextChange(t *testing.T) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	at := func(day, hour, min int) time.Time { return time.Date(2026, 12, day, hour, min, 0, 0, jakarta) }
	typed := func(day, hour, min int) sql.NullTime {
		return sql.NullTime{Time: time.Date(2026, 12, day, hour, min, 0, 0, time.UTC), Valid: true}
	}
	list := []Content{
		{ShowDays: AllDays, ShowFrom: 9*60 + 5, ShowUntil: 17 * 60},
		{ShowDays: AllDays, ShowUntil: DayMinutes, PromoStart: typed(21, 11, 20), PromoEnd: typed(21, 18, 45)},
		{ShowDays: AllDays, ShowUntil: DayMinutes, PromoStart: typed(25, 8, 0)},
		{ShowDays: AllDays, ShowFrom: 22*60 + 10, ShowUntil: 2*60 + 5}, // past midnight
	}
	for _, c := range []struct{ now, want time.Time }{
		{at(21, 8, 0), at(21, 9, 5)},
		{at(21, 9, 5), at(21, 11, 20)},
		{at(21, 12, 0), at(21, 17, 0)},
		{at(21, 17, 0), at(21, 18, 45)},
		{at(21, 20, 0), at(21, 22, 10)},
		{at(21, 1, 0), at(21, 2, 5)},
		{at(21, 22, 10), at(22, 0, 0)}, // nothing more today: midnight
	} {
		if got := NextChange(list, jakarta, c.now); !got.Equal(c.want) {
			t.Errorf("NextChange at %s = %s, want %s", c.now, got, c.want)
		}
	}
	if got := NextChange(nil, jakarta, at(21, 20, 0)); !got.Equal(at(22, 0, 0)) {
		t.Errorf("NextChange with no contents = %s, want midnight", got)
	}
}
