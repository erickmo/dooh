package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// A client buys places before it makes the screens. New screens take the places and are on at once; the next one after
// them has to be paid for. Unused places are renewed, and can be dropped.
func TestScreenQuotaIsBoughtFirstAndUsedLater(t *testing.T) {
	s := openTest(t)
	ctx, id, _ := paymentSetup(t, s)
	groups, err := s.ListGroups(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	add := func(name string) Screen {
		t.Helper()
		st := Screen{ClientID: id, Name: name, Template: "classic", Width: 1920, Height: 1080, GroupID: groups[0].ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6,
			Key: fmt.Sprintf("%032d", time.Now().UnixNano())}
		if err := s.AddScreen(ctx, &st); err != nil {
			t.Fatal(err)
		}
		got, err := s.GetScreenByKey(ctx, st.Key)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	check := func(when string, screens, unused, off int, balance int64) {
		t.Helper()
		b, err := s.BillingFor(ctx, id)
		if err != nil || b.Screens != screens || b.Unused != unused || b.Off != off || b.Balance != balance {
			t.Fatalf("%s: %d screens, %d unused, %d off, balance %d, %v; want %d, %d, %d, %d", when, b.Screens, b.Unused, b.Off, b.Balance, err, screens, unused, off, balance)
		}
	}
	if _, err := s.BuyQuota(ctx, id, 2, 0, 0); !errors.Is(err, ErrNotEnoughCredit) {
		t.Fatalf("empty wallet: %v, want ErrNotEnoughCredit", err)
	}
	check("after a refused purchase", 1, 0, 0, 0)

	// an order: 2 places, paid by QR code; reported twice, bought once
	q, err := s.QuoteQuota(ctx, id, 2)
	if err != nil || q.Total != 100000 {
		t.Fatalf("quote %+v, %v; want 100000", q, err)
	}
	p := Payment{ClientID: id, OrderID: uniq("DOOH-quota"), Amount: q.Total, Screens: 2}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if got, err := s.SettleOrder(ctx, p.OrderID, "settlement", "tx"); err != nil || got.Status != PaymentDone {
			t.Fatalf("settle: %+v, %v", got, err)
		}
	}
	check("after the payment", 3, 2, 0, 0)
	if list, err := s.ListScreens(ctx, id); err != nil || len(list) != 1 {
		t.Fatalf("%d screens in the list, %v; want only the real one", len(list), err)
	}
	if err := s.Migrate(ctx); err != nil { // a restart leaves the places alone
		t.Fatal(err)
	}
	check("after a restart", 3, 2, 0, 0)

	if !add("Second").Paid || !add("Third").Paid {
		t.Fatal("a screen on a paid place is off")
	}
	check("places in use", 3, 0, 0, 0)
	if add("Fourth").Paid {
		t.Fatal("a screen without a place is on")
	}
	// buying one place now pays for the screen that is off, and adds no empty place
	if err := s.AddCredit(ctx, id, 200000, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.BuyQuota(ctx, id, 1, 0, 0); err != nil {
		t.Fatal(err)
	}
	check("the screen that was off is paid", 4, 0, 0, 150000)

	// an unused place is renewed like a screen; dropped, it is gone and nothing else changes
	if _, err := s.BuyQuota(ctx, id, 1, 0, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_SUB(NOW(3), INTERVAL 1 MINUTE) WHERE client_id = ? AND group_id IS NULL`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	check("renewed", 5, 1, 0, 50000)
	if err := s.DropUnusedQuota(ctx, id); err != nil {
		t.Fatal(err)
	}
	check("dropped", 4, 0, 0, 50000)
}

// A client with no screen yet keeps its free place: the first screen is the free one, and the bought places are the paid ones.
func TestScreenQuotaKeepsTheFreePlace(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}, {FromScreens: 3, PricePerMonth: 40000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 0)
	if err := s.AddCredit(ctx, id, 200000, "", false); err != nil {
		t.Fatal(err)
	}
	if cost, err := s.BuyQuota(ctx, id, 3, 0, 0); err != nil || cost != 120000 {
		t.Fatalf("3 places: %d, %v; want 120000, the price for 3", cost, err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.Screens != 4 || b.Unused != 4 || b.FreeScreens != 1 || b.BillableScreens != 3 || b.Off != 0 {
		t.Fatalf("billing %+v, %v; want 1 free and 3 paid places, none in use", b, err)
	}
	list, _, err := s.ClientReports(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		if c.ID == id && (c.Screens != 0 || c.FreeScreens != 1 || c.Billable != 3 || c.Paid != 3 || c.quietPaid != 0) {
			t.Fatalf("report %+v; want no screens, and 3 paid places", c)
		}
	}
}

// Screens and storage in one purchase, from the wallet or by QR code: both are bought, or neither is.
func TestScreensAndStorageAreBoughtTogether(t *testing.T) {
	s := openTest(t)
	ctx, id, pack := paymentSetup(t, s) // 50,000 a screen, 20,000 a pack
	check := func(when string, unused, storageMB int, balance int64) {
		t.Helper()
		b, err := s.BillingFor(ctx, id)
		if err != nil || b.Unused != unused || b.StorageExtraMB != storageMB || b.Balance != balance {
			t.Fatalf("%s: %d unused, %d MB, balance %d, %v; want %d, %d, %d", when, b.Unused, b.StorageExtraMB, b.Balance, err, unused, storageMB, balance)
		}
	}
	if err := s.AddCredit(ctx, id, 60000, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.BuyQuota(ctx, id, 1, pack, 1); !errors.Is(err, ErrNotEnoughCredit) {
		t.Fatalf("money for the screen only: %v, want ErrNotEnoughCredit", err)
	}
	check("after a refused purchase", 0, 0, 60000)
	if err := s.AddCredit(ctx, id, 30000, "", false); err != nil {
		t.Fatal(err)
	}
	if cost, err := s.BuyQuota(ctx, id, 1, pack, 2); err != nil || cost != 90000 {
		t.Fatalf("both from the wallet: %d, %v; want 90000", cost, err)
	}
	check("after the wallet purchase", 1, 200, 0)
	p := Payment{ClientID: id, OrderID: uniq("DOOH-both"), Amount: 120000, Screens: 2, PackID: pack, PackQty: 1}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	if got, err := s.SettleOrder(ctx, p.OrderID, "settlement", "tx"); err != nil || got.Status != PaymentDone {
		t.Fatalf("settle: %+v, %v", got, err)
	}
	check("after the QR payment", 3, 300, 0)
}
