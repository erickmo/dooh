package store

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// TestTouchScreenWritesOncePerGapAndKeepsUpdatedAt: a connection is saved, a second one inside the gap is not, and
// neither changes the screen's updated_at (so a connection does not look like an edit to the settings).
func TestTouchScreenWritesOncePerGapAndKeepsUpdatedAt(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	clientID, err := s.CreateClient(ctx, "Seen client", uniq("seen")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Lobby"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	st := Screen{ClientID: clientID, Name: "seen screen", Template: "classic", Width: 1920, Height: 1080, GroupID: g.ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6,
		Key: fmt.Sprintf("%032d", time.Now().UnixNano())}
	if err := s.SaveScreen(ctx, &st); err != nil {
		t.Fatal(err)
	}
	before, err := s.GetScreenByKey(ctx, st.Key)
	if err != nil {
		t.Fatal(err)
	}
	if before.LastSeenAt.Valid {
		t.Fatal("a new screen has a connection time before it connects")
	}

	first := time.Now().Truncate(time.Millisecond)
	if err := s.TouchScreen(ctx, st.ID, first); err != nil {
		t.Fatal(err)
	}
	afterFirst, err := s.GetScreenByKey(ctx, st.Key)
	if err != nil {
		t.Fatal(err)
	}
	if !afterFirst.LastSeenAt.Valid {
		t.Fatal("first connection not saved")
	}
	if d := afterFirst.LastSeenAt.Time.Sub(first); d < -time.Second || d > time.Second {
		t.Fatalf("saved connection time %v is not the time given %v", afterFirst.LastSeenAt.Time, first)
	}
	if !afterFirst.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("updated_at changed on a connection: %v -> %v", before.UpdatedAt, afterFirst.UpdatedAt)
	}

	// 30 seconds later is inside the gap: nothing is written
	if err := s.TouchScreen(ctx, st.ID, first.Add(30*time.Second)); err != nil {
		t.Fatal(err)
	}
	inGap, err := s.GetScreenByKey(ctx, st.Key)
	if err != nil {
		t.Fatal(err)
	}
	if !inGap.LastSeenAt.Time.Equal(afterFirst.LastSeenAt.Time) {
		t.Fatalf("a connection inside the gap was written: %v", inGap.LastSeenAt.Time)
	}

	// two minutes later is past the gap: the time is written
	later := first.Add(2 * time.Minute)
	if err := s.TouchScreen(ctx, st.ID, later); err != nil {
		t.Fatal(err)
	}
	past, err := s.GetScreenByKey(ctx, st.Key)
	if err != nil {
		t.Fatal(err)
	}
	if d := past.LastSeenAt.Time.Sub(later); d < -time.Second || d > time.Second {
		t.Fatalf("a connection past the gap was not written: %v, want about %v", past.LastSeenAt.Time, later)
	}
}
