package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// A new screen counts against the screen cap: the default free screens, plus the client's bonus, plus the extra screens
// bought. With no bonus the default of 1 is full after one screen. A bonus of 1 lets one more screen in.
func TestClientFreeScreensCapNewScreens(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.SaveFreeScreens(ctx, 1); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 1)
	g := Group{ClientID: id, Name: "Second"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	newScreen := func() *Screen {
		return &Screen{ClientID: id, Name: "new", Template: "classic", Width: 1920, Height: 1080, GroupID: g.ID,
			SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6, Key: fmt.Sprintf("%032d", time.Now().UnixNano())}
	}

	var limit ScreenLimitError
	if err := s.AddScreen(ctx, newScreen()); !errors.As(err, &limit) || limit.Limit != 1 {
		t.Fatalf("add with no bonus: err %v, want ScreenLimitError with limit 1", err)
	}

	if err := s.SetClientFree(ctx, id, 1, 0); err != nil {
		t.Fatalf("set bonus 1: %v", err)
	}
	if err := s.AddScreen(ctx, newScreen()); err != nil {
		t.Fatalf("add with bonus 1: %v", err)
	}

	if err := s.SetClientFree(ctx, id, 0, 0); err != nil {
		t.Fatalf("clear bonus: %v", err)
	}
	if err := s.AddScreen(ctx, newScreen()); !errors.As(err, &limit) || limit.Limit != 1 {
		t.Fatalf("add after clearing bonus: err %v, want ScreenLimitError with limit 1", err)
	}
}
