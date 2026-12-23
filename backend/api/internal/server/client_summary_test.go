package server

import (
	"testing"
	_ "time/tzdata" // the test machine may have no zone files
)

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
