package store

import (
	"context"
	"errors"
	"testing"
)

// The developer gives one client its own free screens. The client's cap is that number plus the extra it bought, and
// the price of its purchase follows the same cap, so the quote and the charge agree. Clearing the number goes back to the global one.
func TestClientFreeScreensSetTheCapAndThePrice(t *testing.T) {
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
	three := 3
	if err := s.SetClientFree(ctx, id, &three, nil); err != nil {
		t.Fatalf("set free 3: %v", err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.ScreenCap != 3 || b.FreeScreens != 3 || b.FreeScreensOwn == nil || *b.FreeScreensOwn != 3 || b.DefaultFreeScreens != 1 {
		t.Fatalf("billing with own free 3: cap %d, free %d, own %v, default %d, err %v", b.ScreenCap, b.FreeScreens, b.FreeScreensOwn, b.DefaultFreeScreens, err)
	}

	// 3 free + 0 extra + 2 slots = 5 screens, so the tier for 4 and up applies: 30,000 x 2
	q, err := s.QuotePurchase(ctx, id, 0, 0, 2)
	if err != nil || q.ScreenCost != 60000 {
		t.Fatalf("quote: screen cost %d, err %v, want 60000", q.ScreenCost, err)
	}
	cost, err := s.BuyScreenQuota(ctx, id, 2)
	if err != nil || cost != q.ScreenCost {
		t.Fatalf("buy: cost %d, err %v, want the quoted %d", cost, err, q.ScreenCost)
	}

	if err := s.SetClientFree(ctx, id, nil, nil); err != nil {
		t.Fatalf("clear free: %v", err)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.FreeScreensOwn != nil || b.FreeScreens != 1 || b.ScreenCap != 3 {
		t.Fatalf("billing after clear: own %v, free %d, cap %d, err %v; want own nil, free 1, cap 3 (1 + 2 extra)", b.FreeScreensOwn, b.FreeScreens, b.ScreenCap, err)
	}
}

// A save may not take the screen cap below the screens that have a paid month now. Clearing the number counts too.
func TestClientFreeScreensNeverGoBelowPaidScreens(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.SaveFreeScreens(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 2)
	if err := s.AddCredit(ctx, id, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 1); err != nil {
		t.Fatalf("pay a month for both screens: %v", err)
	}
	if _, err := s.BuyScreenQuota(ctx, id, 1); err != nil {
		t.Fatalf("buy one extra screen: %v", err)
	}
	// 2 paid screens. Free 0 plus 1 extra is 1 screen: refused.
	zero := 0
	var below FreeBelowPaidError
	if err := s.SetClientFree(ctx, id, &zero, nil); !errors.As(err, &below) || below.Paid != 2 {
		t.Fatalf("free 0: err %v, want FreeBelowPaidError with Paid 2", err)
	}
	// clearing gives the global 1 free plus 1 extra: 2 screens, enough for the 2 paid
	if err := s.SetClientFree(ctx, id, nil, nil); err != nil {
		t.Fatalf("clear to the default: %v", err)
	}
	two := 2
	if err := s.SetClientFree(ctx, id, &two, nil); err != nil {
		t.Fatalf("free 2: %v", err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.ScreenCap != 3 || b.Screens-b.Off != 2 {
		t.Fatalf("after free 2: cap %d, paid %d, err %v; want cap 3, paid 2", b.ScreenCap, b.Screens-b.Off, err)
	}
}

// The developer gives one client its own free storage. The limit is that number plus the packs it bought; clearing goes back to the global number.
func TestClientFreeStorageSetsTheLimit(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	id := billedClient(t, s, 1)
	fifty := 50
	if err := s.SetClientFree(ctx, id, nil, &fifty); err != nil {
		t.Fatal(err)
	}
	q, err := s.StorageQuotaOf(ctx, id)
	if err != nil || q.FreeMB != 50 || q.LimitBytes != 50*BytesPerMB {
		t.Fatalf("own storage 50 MB: free %d, limit %d, err %v; want 50 MB", q.FreeMB, q.LimitBytes, err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.FreeStorageMB != 50 || b.FreeStorageMBOwn == nil || *b.FreeStorageMBOwn != 50 {
		t.Fatalf("billing with own storage: free %d, own %v, err %v", b.FreeStorageMB, b.FreeStorageMBOwn, err)
	}
	if err := s.SetClientFree(ctx, id, nil, nil); err != nil {
		t.Fatal(err)
	}
	globalMB, _, err := s.GetStorageAllowance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	q, err = s.StorageQuotaOf(ctx, id)
	if err != nil || q.FreeMB != globalMB || q.LimitBytes != int64(globalMB)*BytesPerMB {
		t.Fatalf("cleared storage: free %d, limit %d, err %v; want the global %d MB", q.FreeMB, q.LimitBytes, err, globalMB)
	}
}
