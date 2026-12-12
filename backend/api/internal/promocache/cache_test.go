package promocache

import (
	"context"
	"errors"
	"testing"
	"time"

	"promodisplay/internal/source"
)

func TestCacheReusesFreshListAndKeepsLastGoodOnError(t *testing.T) {
	c := New(time.Hour)
	calls := 0
	good := []source.Promo{{ID: "a"}}
	load := func(ctx context.Context) ([]source.Promo, error) {
		calls++
		if calls == 1 {
			return good, nil
		}
		return nil, errors.New("source down")
	}

	p, _, err := c.Get(context.Background(), 1, load)
	if err != nil || len(p) != 1 {
		t.Fatalf("first load: %v %v", p, err)
	}
	// still fresh: no second load
	if _, _, err := c.Get(context.Background(), 1, load); err != nil || calls != 1 {
		t.Fatalf("fresh list should be reused, calls=%d err=%v", calls, err)
	}

	// force the entry to look old, then fail the reload: the old list is returned
	c.entries[1].at = time.Now().Add(-2 * time.Hour)
	p, _, err = c.Get(context.Background(), 1, load)
	if err != nil || len(p) != 1 || p[0].ID != "a" {
		t.Fatalf("stale list should be kept when the source fails: %v %v", p, err)
	}
	if calls != 2 {
		t.Fatalf("expected a reload attempt, calls=%d", calls)
	}
}

func TestCacheFailsWhenNothingSavedYet(t *testing.T) {
	c := New(time.Hour)
	_, _, err := c.Get(context.Background(), 2, func(ctx context.Context) ([]source.Promo, error) {
		return nil, errors.New("down")
	})
	if err == nil {
		t.Fatal("expected an error when there is no saved list")
	}
}

func TestForgetDropsTheList(t *testing.T) {
	c := New(time.Hour)
	c.Get(context.Background(), 3, func(ctx context.Context) ([]source.Promo, error) {
		return []source.Promo{{ID: "x"}}, nil
	})
	c.Forget(3)
	calls := 0
	c.Get(context.Background(), 3, func(ctx context.Context) ([]source.Promo, error) {
		calls++
		return nil, nil
	})
	if calls != 1 {
		t.Fatalf("after Forget the source must be asked again, calls=%d", calls)
	}
}
