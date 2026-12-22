package store

import (
	"context"
	"testing"
)

// Bought screens are priced by the bought count only. With a bonus of 3 the cap is 5, but 1 bought screen stays at the
// first tier, on purchase, on renewal and in the upcoming charge.
func TestBoughtScreensPriceFollowsTheBoughtCountNotTheBonus(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.SaveFreeScreens(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}, {FromScreens: 4, PricePerMonth: 30000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 1)
	if err := s.AddCredit(ctx, id, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetClientFree(ctx, id, 3, 0); err != nil {
		t.Fatalf("set bonus 3: %v", err)
	}

	cost, err := s.BuyScreenQuota(ctx, id, 1)
	if err != nil || cost != 50000 {
		t.Fatalf("buy 1 with bonus 3: cost %d, err %v, want 50000 (first tier for 1 bought screen)", cost, err)
	}

	// renewal: the month runs out and the wallet pays one more month at the same price
	if _, err := s.db.ExecContext(ctx, `UPDATE clients SET screen_quota_until = DATE_SUB(NOW(3), INTERVAL 1 SECOND) WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.Balance != 900000 {
		t.Fatalf("balance after renewal: %d, err %v, want 900000 (1,000,000 - 50,000 - 50,000)", b.Balance, err)
	}

	// upcoming: the month ends within 30 days, so the charge is listed at the same price
	if _, err := s.db.ExecContext(ctx, `UPDATE clients SET screen_quota_until = DATE_ADD(NOW(3), INTERVAL 10 DAY) WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range b.Upcoming {
		if c.Kind == "extra_screens" {
			found = true
			if c.Amount != 50000 {
				t.Fatalf("upcoming extra screens: %d, want 50000", c.Amount)
			}
		}
	}
	if !found {
		t.Fatalf("upcoming charges %v: no extra_screens charge listed", b.Upcoming)
	}
}
