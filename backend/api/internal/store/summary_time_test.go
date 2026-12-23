package store

import (
	"context"
	"testing"
	"time"
)

// The counts follow the minute, not only the date.
func TestPromoSummaryCountsToTheMinute(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	now := time.Date(2030, 1, 10, 12, 0, 0, 0, time.UTC)

	clientID, err := s.CreateClient(ctx, "Time of day client", uniq("t")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Lobby"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	text := func(v string) *string { return &v }

	addPromo(t, s, g.ID, text("2030-01-10 15:00:00"), nil) // starts later today: starting soon
	addPromo(t, s, g.ID, nil, text("2030-01-10 10:00:00")) // ended this morning
	addPromo(t, s, g.ID, text("2030-01-11 00:30:00"), nil) // starts tomorrow: starting soon
	addPromo(t, s, g.ID, text("2030-01-10 12:00:00"), nil) // starts this minute: running
	addPromo(t, s, g.ID, nil, text("2030-01-10 12:01:00")) // ends in a minute: running
	addPromo(t, s, g.ID, nil, text("2030-01-10 12:00:00")) // ends this minute: ended
	addPromo(t, s, g.ID, nil, text("2030-01-10 00:00:00")) // only a date: the whole day counts, so running

	got, err := s.PromoSummary(ctx, clientID, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 7 || got.Running != 3 || got.Ended != 2 || got.StartingSoon != 2 {
		t.Fatalf("counts = %+v, want total 7, running 3, ended 2, starting soon 2", got)
	}
}
