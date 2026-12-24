package server

import (
	"net/url"
	"testing"

	"promodisplay/internal/store"
)

func TestDaysFrom(t *testing.T) {
	cases := map[string]struct {
		want uint8
		ok   bool
	}{
		"":           {store.AllDays, true},
		"all":        {store.AllDays, true},
		"mon,tue":    {0b0000011, true},
		"Sun, Mon":   {0b1000001, true},
		"fri":        {0b0010000, true},
		"mon,,fri,":  {0b0010001, true},
		"funday":     {0, false},
		",":          {0, false},
		"mon,sunday": {0, false},
	}
	for in, tc := range cases {
		got, ok := daysFrom(in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("daysFrom(%q) = %b, %v; want %b, %v", in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestDaysTextRoundTrip(t *testing.T) {
	if got := daysText(store.AllDays); got != "all" {
		t.Errorf("daysText(all) = %q", got)
	}
	if got := daysText(0b0010001); got != "mon,fri" {
		t.Errorf("daysText(mon,fri) = %q", got)
	}
	mask, ok := daysFrom(daysText(0b1100010))
	if !ok || mask != 0b1100010 {
		t.Errorf("round trip lost the days: %b, %v", mask, ok)
	}
}

func TestClockMinutes(t *testing.T) {
	cases := []struct {
		in       string
		endOfDay bool
		want     int
		ok       bool
	}{
		{"00:00", false, 0, true},
		{"09:30", false, 570, true},
		{"23:59", false, 1439, true},
		{"24:00", false, 0, false},
		{"24:00", true, 1440, true},
		{"24:01", true, 0, false},
		{"9:30", false, 0, false},
		{"09:60", false, 0, false},
		{"0930", false, 0, false},
		{"", false, 0, false},
	}
	for _, tc := range cases {
		got, ok := clockMinutes(tc.in, tc.endOfDay)
		if got != tc.want || ok != tc.ok {
			t.Errorf("clockMinutes(%q, %v) = %d, %v; want %d, %v", tc.in, tc.endOfDay, got, ok, tc.want, tc.ok)
		}
	}
	if got := clockText(1440); got != "24:00" {
		t.Errorf("clockText(1440) = %q", got)
	}
	if got := clockText(570); got != "09:30" {
		t.Errorf("clockText(570) = %q", got)
	}
}

func TestReadContentFormSchedule(t *testing.T) {
	base := func() url.Values {
		return url.Values{"name": {"Kopi"}, "price": {"15000"}}
	}

	// a new promo with no schedule fields shows every day, all day
	c := store.Content{Currency: "IDR", TimeZone: "Asia/Jakarta"}
	if msg := readContentForm(&c, base(), true); msg != "" {
		t.Fatalf("create without schedule: %s", msg)
	}
	if c.ShowDays != store.AllDays || c.ShowFrom != 0 || c.ShowUntil != store.DayMinutes {
		t.Fatalf("defaults = %b %d %d", c.ShowDays, c.ShowFrom, c.ShowUntil)
	}

	// a schedule is kept as sent
	f := base()
	f.Set("show_days", "mon,tue,wed,thu,fri")
	f.Set("show_from", "09:00")
	f.Set("show_until", "17:00")
	c = store.Content{Currency: "IDR", TimeZone: "Asia/Jakarta"}
	if msg := readContentForm(&c, f, true); msg != "" {
		t.Fatalf("schedule: %s", msg)
	}
	if c.ShowDays != 0b0011111 || c.ShowFrom != 540 || c.ShowUntil != 1020 {
		t.Fatalf("schedule = %b %d %d", c.ShowDays, c.ShowFrom, c.ShowUntil)
	}

	// an update changes only the fields that are sent
	f = url.Values{"show_until": {"24:00"}}
	if msg := readContentForm(&c, f, false); msg != "" {
		t.Fatalf("update until: %s", msg)
	}
	if c.ShowFrom != 540 || c.ShowUntil != store.DayMinutes {
		t.Fatalf("update changed the wrong fields: %d %d", c.ShowFrom, c.ShowUntil)
	}

	// an end before the start is on the next day
	f = url.Values{"show_from": {"22:15"}, "show_until": {"02:45"}}
	if msg := readContentForm(&c, f, false); msg != "" || c.ShowFrom != 1335 || c.ShowUntil != 165 {
		t.Fatalf("past midnight: %q %d %d", msg, c.ShowFrom, c.ShowUntil)
	}

	bad := map[string]url.Values{
		"unknown day":       {"show_days": {"funday"}},
		"bad start":         {"show_from": {"9:00"}},
		"start at midnight": {"show_from": {"24:00"}},
		"end equals start":  {"show_from": {"09:00"}, "show_until": {"09:00"}},
		"end out of range":  {"show_until": {"25:00"}},
	}
	for name, extra := range bad {
		f := base()
		for k, v := range extra {
			f[k] = v
		}
		c := store.Content{Currency: "IDR", TimeZone: "Asia/Jakarta"}
		if msg := readContentForm(&c, f, true); msg == "" {
			t.Errorf("%s: accepted, want an error", name)
		}
	}
}
