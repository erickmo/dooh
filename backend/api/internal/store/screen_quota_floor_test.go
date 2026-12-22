package store

import (
	"context"
	"errors"
	"testing"
)

// The hand grant may not put the screen cap below the screens with a paid month. A refused grant changes nothing.
// Default 1 plus grant 2 is 3, equal to the 3 paid screens: allowed. A grant of 1 gives 2: refused. Clearing gives 1: refused.
func TestHandGrantCannotGoBelowPaidScreens(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.SaveFreeScreens(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 3)
	if err := s.AddCredit(ctx, id, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 1); err != nil {
		t.Fatalf("pay a month for all 3 screens: %v", err)
	}

	if err := s.SetScreenQuota(ctx, id, 2, 1); err != nil {
		t.Fatalf("grant 2 to reach 3 screens: %v", err)
	}
	var below FreeBelowPaidError
	if err := s.SetScreenQuota(ctx, id, 1, 1); !errors.As(err, &below) || below.Paid != 3 {
		t.Fatalf("lower grant to 1: err %v, want FreeBelowPaidError with Paid 3", err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.ScreenCap != 3 || b.ExtraScreens != 2 {
		t.Fatalf("after refused grant: cap %d, extra %d, err %v; want cap 3, extra 2", b.ScreenCap, b.ExtraScreens, err)
	}
	if err := s.SetScreenQuota(ctx, id, 0, 0); !errors.As(err, &below) {
		t.Fatalf("clear grant: err %v, want FreeBelowPaidError", err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.ScreenCap != 3 {
		t.Fatalf("after refused clear: cap %d, err %v; want cap 3", b.ScreenCap, err)
	}
}
