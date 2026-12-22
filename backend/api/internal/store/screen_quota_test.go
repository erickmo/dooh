package store

import (
	"context"
	"errors"
	"testing"
)

// A client buys extra screens for a month. The cap is the free number plus the extra. The month renews from the
// wallet, and when the wallet is empty the extra screens go away. Screens already made stay.
func TestScreenQuotaRenewsFromTheWalletAndLapses(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 1)
	if _, err := s.BuyScreenQuota(ctx, id, 2); !errors.Is(err, ErrNotEnoughCredit) {
		t.Fatalf("buy with no credit: %v, want ErrNotEnoughCredit", err)
	}
	if err := s.AddCredit(ctx, id, 500000, "test"); err != nil {
		t.Fatal(err)
	}
	// cap after the buy is 1 free + 2 extra = 3; priced at the tier for the 2 bought screens: 50,000 x 2 slots x 1 month
	cost, err := s.BuyScreenQuota(ctx, id, 2)
	if err != nil || cost != 100000 {
		t.Fatalf("buy: cost %d, err %v, want 100000", cost, err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.ScreenCap != 3 || b.ExtraScreens != 2 || b.ExtraUntil == nil {
		t.Fatalf("billing after buy: cap %d, extra %d, until %v, err %v; want cap 3, extra 2", b.ScreenCap, b.ExtraScreens, b.ExtraUntil, err)
	}

	// the month runs out and the wallet pays the renewal: 2 slots at the same price, one more month
	if _, err := s.db.ExecContext(ctx, `UPDATE clients SET screen_quota_until = DATE_SUB(NOW(3), INTERVAL 1 SECOND) WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RenewDue(ctx); err != nil || n != 1 {
		t.Fatalf("renew with credit: %d renewed, err %v, want 1", n, err)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.Balance != 300000 || b.ScreenCap != 3 {
		t.Fatalf("after renewal: balance %d, cap %d, err %v; want balance 300000, cap 3", b.Balance, b.ScreenCap, err)
	}

	// the wallet is empty when the next month runs out: the extra screens go away
	if err := s.AddCredit(ctx, id, -300000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE clients SET screen_quota_until = DATE_SUB(NOW(3), INTERVAL 1 SECOND) WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.ScreenCap != 1 || b.ExtraScreens != 0 || b.ExtraUntil != nil {
		t.Fatalf("after lapse: cap %d, extra %d, until %v, err %v; want cap 1, no extra", b.ScreenCap, b.ExtraScreens, b.ExtraUntil, err)
	}
}

// The developer sets extra screens by hand: no charge, and zero clears them.
func TestDeveloperSetsScreenQuotaByHand(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	id := billedClient(t, s, 1)
	if err := s.SetScreenQuota(ctx, id, 4, 2); err != nil {
		t.Fatal(err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.ScreenCap != 5 || b.Balance != 0 {
		t.Fatalf("after set: cap %d, balance %d, err %v; want cap 5, balance 0", b.ScreenCap, b.Balance, err)
	}
	if err := s.SetScreenQuota(ctx, id, 0, 0); err != nil {
		t.Fatal(err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.ScreenCap != 1 {
		t.Fatalf("after clear: cap %d, err %v; want cap 1", b.ScreenCap, err)
	}
}
