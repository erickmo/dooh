package store

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// addPromo inserts one slide with the given dates. nil means no date.
func addPromo(t *testing.T, s *Store, groupID int64, start, end *string) {
	t.Helper()
	if _, err := s.db.ExecContext(context.Background(),
		`INSERT INTO contents (group_id, name, price, currency, promo_start, promo_end, picture_type) VALUES (?, 'promo', 1, 'IDR', ?, ?, 'image/png')`,
		groupID, start, end); err != nil {
		t.Fatal(err)
	}
}

// dayOff returns the date n days after day, as the database stores it.
func dayOff(day time.Time, n int) *string {
	v := day.AddDate(0, 0, n).Format("2006-01-02")
	return &v
}

func TestPromoSummaryCountsByDates(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	// A fixed day, so the test never depends on the clock or the database's time zone.
	day := time.Date(2030, 1, 10, 0, 0, 0, 0, time.UTC)

	clientID, err := s.CreateClient(ctx, "Promo client", uniq("p")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	empty, err := s.CreateClient(ctx, "No promos", uniq("q")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Lobby"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	other := Group{ClientID: clientID, Name: "Second floor"}
	if err := s.SaveGroup(ctx, &other); err != nil {
		t.Fatal(err)
	}

	addPromo(t, s, g.ID, dayOff(day, -5), dayOff(day, 5))      // running
	addPromo(t, s, g.ID, nil, nil)                             // no dates: running
	addPromo(t, s, g.ID, dayOff(day, -3), dayOff(day, 0))      // ends today: running
	addPromo(t, s, g.ID, dayOff(day, 0), dayOff(day, 2))       // starts today: running
	addPromo(t, s, g.ID, dayOff(day, -20), dayOff(day, -1))    // ended yesterday
	addPromo(t, s, other.ID, dayOff(day, 3), dayOff(day, 10))  // starting soon
	addPromo(t, s, other.ID, dayOff(day, 14), dayOff(day, 20)) // starts in 14 days: starting soon
	addPromo(t, s, other.ID, dayOff(day, 15), dayOff(day, 25)) // starts in 15 days: total only

	got, err := s.PromoSummary(ctx, clientID, day)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 8 || got.Running != 4 || got.Ended != 1 || got.StartingSoon != 2 {
		t.Fatalf("counts = %+v, want total 8, running 4, ended 1, starting soon 2", got)
	}
	if got.NewestAt == nil || time.Since(*got.NewestAt) > time.Hour {
		t.Fatalf("NewestAt = %v, want a time from just now", got.NewestAt)
	}

	// The same slides one day later: the day comes from the caller, not from the database.
	later, err := s.PromoSummary(ctx, clientID, day.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if later.Running != 3 || later.Ended != 2 || later.StartingSoon != 3 {
		t.Fatalf("next day counts = %+v, want running 3, ended 2, starting soon 3", later)
	}

	none, err := s.PromoSummary(ctx, empty, day)
	if err != nil {
		t.Fatal(err)
	}
	if none.Total != 0 || none.NewestAt != nil {
		t.Fatalf("empty client = %+v, want no promos and no newest time", none)
	}
}

func TestScreenCountsPerGroup(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	clientID, err := s.CreateClient(ctx, "Screens client", uniq("s")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	full := Group{ClientID: clientID, Name: "With screens"}
	if err := s.SaveGroup(ctx, &full); err != nil {
		t.Fatal(err)
	}
	bare := Group{ClientID: clientID, Name: "No screens"}
	if err := s.SaveGroup(ctx, &bare); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		key := fmt.Sprintf("%032d", time.Now().UnixNano()+int64(i))
		st := Station{ClientID: clientID, Name: fmt.Sprintf("screen %d", i), Template: "classic", Width: 1920, Height: 1080, GroupID: full.ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6, Key: key}
		if err := s.SaveStation(ctx, &st); err != nil {
			t.Fatal(err)
		}
	}

	counts, err := s.ScreenCounts(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	if counts[full.ID] != 2 {
		t.Fatalf("screens in full group = %d, want 2", counts[full.ID])
	}
	if _, ok := counts[bare.ID]; ok {
		t.Fatalf("group with no screens should be absent from the map, got %d", counts[bare.ID])
	}
}
