package store

import (
	"context"
	"errors"
	"testing"
)

// The developer adds a bonus of free screens to one client, on top of the default free screens. The screen cap is the
// default, plus the bonus, plus the extra screens bought. The price tier of the bought screens follows the bought count
// only, so the bonus does not change what the client pays.
func TestClientFreeScreensAddOnTopOfTheDefault(t *testing.T) {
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
	if err := s.SetClientFree(ctx, id, 2, 5); err != nil {
		t.Fatalf("set bonus 2 screens and 5 MB: %v", err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.ScreenCap != 3 || b.DefaultFreeScreens != 1 || b.ClientFreeScreens != 2 || b.ClientFreeStorageMB != 5 {
		t.Fatalf("billing with bonus 2: cap %d, default %d, bonus %d, storage bonus %d, err %v; want cap 3, default 1, bonus 2, storage bonus 5",
			b.ScreenCap, b.DefaultFreeScreens, b.ClientFreeScreens, b.ClientFreeStorageMB, err)
	}

	// 2 bought screens are priced at the first tier: 50,000 x 2. The bonus does not move them to the 4-screen tier.
	q, err := s.QuotePurchase(ctx, id, 0, 0, 2)
	if err != nil || q.ScreenCost != 100000 {
		t.Fatalf("quote: screen cost %d, err %v, want 100000", q.ScreenCost, err)
	}
	cost, err := s.BuyScreenQuota(ctx, id, 2)
	if err != nil || cost != q.ScreenCost {
		t.Fatalf("buy: cost %d, err %v, want the quoted %d", cost, err, q.ScreenCost)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.ScreenCap != 5 {
		t.Fatalf("cap after buying 2: %d, err %v, want 5 (1 default + 2 bonus + 2 bought)", b.ScreenCap, err)
	}

	if err := s.SetClientFree(ctx, id, 0, 0); err != nil {
		t.Fatalf("clear bonus: %v", err)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.ScreenCap != 3 || b.ClientFreeScreens != 0 {
		t.Fatalf("billing after clear: cap %d, bonus %d, err %v; want cap 3 (1 default + 0 bonus + 2 bought)", b.ScreenCap, b.ClientFreeScreens, err)
	}
}

// The screen cap may not go below the screens this client has paid for. A bonus that would leave it below is refused,
// and the saved bonus stays as it was.
func TestClientFreeScreensNeverGoBelowPaidScreens(t *testing.T) {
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

	// 3 paid screens. Default 1 plus bonus 1 is 2 screens: refused.
	var below FreeBelowPaidError
	if err := s.SetClientFree(ctx, id, 1, 0); !errors.As(err, &below) || below.Paid != 3 {
		t.Fatalf("bonus 1: err %v, want FreeBelowPaidError with Paid 3", err)
	}
	// bonus 2 gives 3 screens: allowed
	if err := s.SetClientFree(ctx, id, 2, 0); err != nil {
		t.Fatalf("bonus 2: %v", err)
	}
	// lowering the bonus from 2 to 1 would give 2 screens again: refused, and the bonus stays 2
	if err := s.SetClientFree(ctx, id, 1, 0); !errors.As(err, &below) {
		t.Fatalf("lower bonus to 1: err %v, want FreeBelowPaidError", err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.ClientFreeScreens != 2 || b.ScreenCap != 3 || b.Screens-b.Off != 3 {
		t.Fatalf("after refused lower: bonus %d, cap %d, paid %d, err %v; want bonus 2, cap 3, paid 3", b.ClientFreeScreens, b.ScreenCap, b.Screens-b.Off, err)
	}
}

// The bonus storage adds to the default storage. The limit is default + bonus + packs bought; clearing the bonus brings it back to the default.
func TestClientFreeStorageAddsOnTopOfTheDefault(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	id := billedClient(t, s, 1)
	def, _, err := s.GetStorageAllowance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetClientFree(ctx, id, 0, 49); err != nil {
		t.Fatal(err)
	}
	q, err := s.StorageQuotaOf(ctx, id)
	if err != nil || q.DefaultMB != def || q.BonusMB != 49 || q.LimitBytes != int64(def+49)*BytesPerMB {
		t.Fatalf("bonus 49 MB: default %d, bonus %d, limit %d, err %v; want default %d, bonus 49, limit %d MB", q.DefaultMB, q.BonusMB, q.LimitBytes, err, def, def+49)
	}
	if err := s.SetClientFree(ctx, id, 0, 0); err != nil {
		t.Fatal(err)
	}
	q, err = s.StorageQuotaOf(ctx, id)
	if err != nil || q.LimitBytes != int64(def)*BytesPerMB {
		t.Fatalf("cleared bonus: limit %d, err %v; want the default %d MB", q.LimitBytes, err, def)
	}
}
