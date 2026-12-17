package store

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// addPromo inserts one slide. start and end are SQL date expressions, for example "NULL" or "CURDATE() - INTERVAL 5 DAY".
func addPromo(t *testing.T, s *Store, groupID int64, start, end string) {
	t.Helper()
	q := fmt.Sprintf(`INSERT INTO contents (group_id, name, price, currency, promo_start, promo_end, picture_type) VALUES (?, 'promo', 1, 'IDR', %s, %s, 'image/png')`, start, end)
	if _, err := s.db.ExecContext(context.Background(), q, groupID); err != nil {
		t.Fatal(err)
	}
}

func TestPromoSummaryCountsByDates(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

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

	addPromo(t, s, g.ID, "CURDATE() - INTERVAL 5 DAY", "CURDATE() + INTERVAL 5 DAY")       // running
	addPromo(t, s, g.ID, "NULL", "NULL")                                                   // no dates: running
	addPromo(t, s, g.ID, "CURDATE() - INTERVAL 20 DAY", "CURDATE() - INTERVAL 1 DAY")      // ended
	addPromo(t, s, other.ID, "CURDATE() + INTERVAL 3 DAY", "CURDATE() + INTERVAL 10 DAY")  // starting soon
	addPromo(t, s, other.ID, "CURDATE() + INTERVAL 30 DAY", "CURDATE() + INTERVAL 40 DAY") // later: counted in total only

	got, err := s.PromoSummary(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 5 || got.Running != 2 || got.Ended != 1 || got.StartingSoon != 1 {
		t.Fatalf("counts = %+v, want total 5, running 2, ended 1, starting soon 1", got)
	}
	if got.NewestAt == nil || time.Since(*got.NewestAt) > time.Hour {
		t.Fatalf("NewestAt = %v, want a time from just now", got.NewestAt)
	}

	none, err := s.PromoSummary(ctx, empty)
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
