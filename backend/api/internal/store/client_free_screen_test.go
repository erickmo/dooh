package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// A new screen counts against the client's own free number. With free 0 and no extra, the client is full and a new screen is refused.
// When the developer sets free 2, the same client may add one more screen.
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

	zero := 0
	if err := s.SetClientFree(ctx, id, &zero, nil); err != nil {
		t.Fatalf("set free 0: %v", err)
	}
	var limit ScreenLimitError
	if err := s.AddScreen(ctx, newScreen()); !errors.As(err, &limit) || limit.Limit != 0 {
		t.Fatalf("add with free 0: err %v, want ScreenLimitError with limit 0", err)
	}

	two := 2
	if err := s.SetClientFree(ctx, id, &two, nil); err != nil {
		t.Fatalf("set free 2: %v", err)
	}
	if err := s.AddScreen(ctx, newScreen()); err != nil {
		t.Fatalf("add with free 2: %v", err)
	}
}
