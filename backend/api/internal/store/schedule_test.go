package store

import (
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
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ShowsAt(tc.c, jakarta, tc.now); got != tc.want {
				t.Fatalf("ShowsAt = %v, want %v", got, tc.want)
			}
		})
	}
}
