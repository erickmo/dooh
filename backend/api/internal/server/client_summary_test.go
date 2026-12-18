package server

import (
	"testing"
	"time"
	_ "time/tzdata" // the test machine may have no zone files
)

// Runs without a database. Each client's day is its own zone's day: Jakarta (WIB, UTC+7) and Bali (WITA, UTC+8) differ by an hour.
func TestTodayIsTheClientsDay(t *testing.T) {
	cases := []struct {
		name string
		zone string
		now  string // UTC
		want string
	}{
		{"Jakarta before midnight", "Asia/Jakarta", "2026-06-15T16:59:59Z", "2026-06-15"},
		{"Jakarta midnight", "Asia/Jakarta", "2026-06-15T17:00:00Z", "2026-06-16"},
		{"Bali before midnight", "Asia/Makassar", "2026-06-15T15:59:59Z", "2026-06-15"},
		{"Bali midnight", "Asia/Makassar", "2026-06-15T16:00:00Z", "2026-06-16"},
		{"Jakarta is still today when Bali is already tomorrow", "Asia/Jakarta", "2026-06-15T16:30:00Z", "2026-06-15"},
		{"midday UTC in Papua", "Asia/Jayapura", "2026-06-15T05:00:00Z", "2026-06-15"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			zone, err := time.LoadLocation(c.zone)
			if err != nil {
				t.Fatal(err)
			}
			now, err := time.Parse(time.RFC3339, c.now)
			if err != nil {
				t.Fatal(err)
			}
			got := todayIn(zone, now).Format("2006-01-02")
			if got != c.want {
				t.Fatalf("todayIn(%s, %s) = %s, want %s", c.zone, c.now, got, c.want)
			}
		})
	}
}

// Runs without a database. A client may pick any zone name Go knows, but not "Local" or junk.
func TestValidTimeZone(t *testing.T) {
	good := []string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura", "Europe/London", "UTC"}
	for _, name := range good {
		if !validTimeZone(name) {
			t.Errorf("%q should be accepted", name)
		}
	}
	bad := []string{"", "Local", "Mars/Olympus", "asia/jakarta ", "../etc/passwd"}
	for _, name := range bad {
		if validTimeZone(name) {
			t.Errorf("%q should be refused", name)
		}
	}
}

// Runs without a database. A client with no saved zone counts days in Jakarta, not UTC.
func TestClientLocationDefaultsToJakarta(t *testing.T) {
	cases := map[string]string{"": "Asia/Jakarta", "Asia/Makassar": "Asia/Makassar"}
	for name, want := range cases {
		zone, err := clientLocation(name)
		if err != nil {
			t.Fatalf("clientLocation(%q): %v", name, err)
		}
		if zone.String() != want {
			t.Errorf("clientLocation(%q) = %s, want %s", name, zone, want)
		}
	}
	if _, err := clientLocation("Mars/Olympus"); err == nil {
		t.Error("unknown zone should fail")
	}
}
