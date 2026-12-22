package store

import (
	"context"
	"testing"
)

// A grant of extra screens needs at least one month. With no month the grant would end at once, so the store refuses it
// and changes nothing.
func TestHandGrantNeedsAMonth(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	id := billedClient(t, s, 1)
	if err := s.SetScreenQuota(ctx, id, 2, 0); err == nil {
		t.Fatal("grant 2 for 0 months was accepted, want refusal")
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.ExtraScreens != 0 || b.ScreenCap != b.DefaultFreeScreens+b.ClientFreeScreens {
		t.Fatalf("after refused grant: extra %d, cap %d, err %v; want no extra screens", b.ExtraScreens, b.ScreenCap, err)
	}
}
