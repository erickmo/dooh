package store

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// Runs without a database. A slide shows on every day from its start date to its end date, whatever the hour.
func TestRunningOnUsesDatesOnly(t *testing.T) {
	day := time.Date(2030, 1, 10, 0, 0, 0, 0, time.UTC)
	at := func(v string) sql.NullTime {
		tm, err := time.Parse("2006-01-02 15:04:05", v)
		if err != nil {
			t.Fatal(err)
		}
		return sql.NullTime{Time: tm, Valid: true}
	}
	cases := []struct {
		name string
		c    Content
		want bool
	}{
		{"no dates", Content{}, true},
		{"starts today late in the day", Content{PromoStart: at("2030-01-10 23:59:00")}, true},
		{"starts tomorrow early in the day", Content{PromoStart: at("2030-01-11 00:00:00")}, false},
		{"ends today early in the day", Content{PromoEnd: at("2030-01-10 00:00:00")}, true},
		{"ended yesterday late in the day", Content{PromoEnd: at("2030-01-09 23:59:59")}, false},
	}
	for _, c := range cases {
		if got := RunningOn(c.c, day); got != c.want {
			t.Errorf("%s: RunningOn = %v, want %v", c.name, got, c.want)
		}
	}
}

// Only the dates of a slide count, not its time of day: a slide that starts at 15:00 today is running today.
func TestPromoSummaryIgnoresTimeOfDay(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	day := time.Date(2030, 1, 10, 0, 0, 0, 0, time.UTC)

	clientID, err := s.CreateClient(ctx, "Time of day client", uniq("t")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Lobby"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	text := func(v string) *string { return &v }

	addPromo(t, s, g.ID, text("2030-01-10 15:00:00"), nil) // starts today at 15:00: running
	addPromo(t, s, g.ID, nil, text("2030-01-10 10:00:00")) // ends today at 10:00: running
	addPromo(t, s, g.ID, text("2030-01-11 00:30:00"), nil) // starts tomorrow at 00:30: starting soon

	got, err := s.PromoSummary(ctx, clientID, day)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 3 || got.Running != 2 || got.Ended != 0 || got.StartingSoon != 1 {
		t.Fatalf("counts = %+v, want total 3, running 2, ended 0, starting soon 1", got)
	}
}
