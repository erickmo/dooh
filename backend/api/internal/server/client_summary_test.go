package server

import (
	"testing"
	"time"
)

// Runs without a database. Promo days are Jakarta days: from 17:00 UTC the day is already the next one.
func TestTodayIsTheJakartaDay(t *testing.T) {
	cases := []struct {
		name string
		now  string // UTC
		want string
	}{
		{"just before Jakarta midnight", "2026-06-15T16:59:59Z", "2026-06-15"},
		{"Jakarta midnight", "2026-06-15T17:00:00Z", "2026-06-16"},
		{"late evening UTC is already tomorrow in Jakarta", "2026-06-15T18:00:00Z", "2026-06-16"},
		{"midday UTC", "2026-06-15T05:00:00Z", "2026-06-15"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, c.now)
			if err != nil {
				t.Fatal(err)
			}
			got := todayJakarta(now).Format("2006-01-02")
			if got != c.want {
				t.Fatalf("todayJakarta(%s) = %s, want %s", c.now, got, c.want)
			}
		})
	}
}
