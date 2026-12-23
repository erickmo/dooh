package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// billedClient makes a client with the given number of screens, all in one group.
func billedClient(t *testing.T, s *Store, screens int) int64 {
	t.Helper()
	ctx := context.Background()
	id, err := s.CreateClient(ctx, "Billing client", uniq("bill")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetBilled(ctx, id, true); err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: id, Name: "Lobby"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < screens; i++ {
		sc := Screen{ClientID: id, Name: fmt.Sprintf("screen %d", i), Template: "classic", Width: 1920, Height: 1080, GroupID: g.ID,
			SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6, Key: fmt.Sprintf("%032d", time.Now().UnixNano()+int64(i))}
		if err := s.SaveScreen(ctx, &sc); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func TestPriceFollowsTheScreenCount(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 0) // every screen is billable here
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}, {FromScreens: 3, PricePerMonth: 40000}}); err != nil {
		t.Fatal(err)
	}
	for n, want := range map[int]int64{1: 50000, 2: 50000, 3: 40000, 5: 40000} {
		b, err := s.BillingFor(ctx, billedClient(t, s, n))
		if err != nil {
			t.Fatal(err)
		}
		if b.PricePerMonth != want {
			t.Fatalf("%d screens: price %d, want %d", n, b.PricePerMonth, want)
		}
	}
}

func TestBuyTakesMonthsFromTheWallet(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 0) // every screen is billable here
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 2)
	if _, err := s.Buy(ctx, id, 1); !errors.Is(err, ErrNotEnoughCredit) {
		t.Fatalf("buy with no credit: %v, want ErrNotEnoughCredit", err)
	}
	if err := s.AddCredit(ctx, id, 150000, "test top-up", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 2); !errors.Is(err, ErrNotEnoughCredit) { // 2 screens x 2 months = 200000, more than 150000
		t.Fatalf("buy too much: %v, want ErrNotEnoughCredit", err)
	}
	cost, err := s.Buy(ctx, id, 1) // 2 screens x 1 month = 100000
	if err != nil || cost != 100000 {
		t.Fatalf("buy one month: cost %d, err %v", cost, err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if b.Balance != 50000 || b.Off != 0 || b.NextEnd == nil {
		t.Fatalf("after buying: balance %d, off %d, next end %v", b.Balance, b.Off, b.NextEnd)
	}
	// only the credit and the one purchase are in the ledger; the refused buys wrote nothing
	if n := scalar(t, s, `SELECT COUNT(*) FROM wallet_entries WHERE client_id = ?`, id); n != 2 {
		t.Fatalf("ledger lines: %d, want 2", n)
	}
}

func TestEndedMonthTurnsScreensOffUntilTheWalletRenewsThem(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 0) // every screen is billable here
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 2)
	if err := s.AddCredit(ctx, id, 100000, "test", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	// the paid month runs out
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = NOW(3) - INTERVAL 1 MINUTE WHERE client_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListScreens(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	for _, sc := range list {
		if sc.Paid {
			t.Fatalf("screen %s still paid after its month ended", sc.Name)
		}
	}

	// half the money for both screens: nothing renews, both stay off
	if err := s.AddCredit(ctx, id, 50000, "test", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	if b, _ := s.BillingFor(ctx, id); b.Off != 2 || b.Balance != 50000 {
		t.Fatalf("after failed renew: off %d, balance %d; want 2 off, balance 50000", b.Off, b.Balance)
	}

	// enough money: both screens renew for one month
	if err := s.AddCredit(ctx, id, 50000, "test", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if b.Off != 0 || b.Balance != 0 {
		t.Fatalf("after renew: off %d, balance %d; want 0 off, balance 0", b.Off, b.Balance)
	}
	list, _ = s.ListScreens(ctx, id)
	for _, sc := range list {
		if !sc.Paid {
			t.Fatalf("screen %s still off after renew", sc.Name)
		}
	}
}

func TestUnbilledClientIsNeverTurnedOff(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 1)
	if err := s.SetBilled(ctx, id, false); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListScreens(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || !list[0].Paid {
		t.Fatalf("unbilled screen: %+v, want paid", list)
	}
	if _, err := s.Buy(ctx, id, 1); !errors.Is(err, ErrBillingOff) {
		t.Fatalf("buy on an unbilled client: %v, want ErrBillingOff", err)
	}
	if _, err := s.RenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	if n := scalar(t, s, `SELECT COUNT(*) FROM wallet_entries WHERE client_id = ? AND kind = 'renewal'`, id); n != 0 {
		t.Fatalf("unbilled client was charged %d times", n)
	}
}

// A client who adds a screen pays for that screen only. When every screen is on, a purchase adds time to all of them.
func TestBuyPaysForTheScreensThatAreOffFirst(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 1)
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 3) // one free, two paid
	if err := s.AddCredit(ctx, id, 1000000, "test", false); err != nil {
		t.Fatal(err)
	}
	buy := func(name string, months int, want int64) {
		t.Helper()
		q, err := s.QuotePurchase(ctx, id, 0, 0, months)
		if err != nil || q.ScreensCost != want {
			t.Fatalf("%s: quote %+v, %v; want %d", name, q, err, want)
		}
		if cost, err := s.Buy(ctx, id, months); err != nil || cost != want {
			t.Fatalf("%s: cost %d, %v; want %d", name, cost, err, want)
		}
	}
	buy("both off", 1, 100000)
	until := func(name string) time.Time {
		t.Helper()
		var at time.Time
		if err := s.db.QueryRowContext(ctx, `SELECT paid_until FROM screens WHERE client_id = ? AND name = ?`, id, name).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	paid := until("screen 1")

	// one of them runs out: only that one is paid for, and the other keeps its date
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = NULL WHERE client_id = ? AND name = 'screen 2'`, id); err != nil {
		t.Fatal(err)
	}
	buy("one off", 2, 100000)
	if !until("screen 1").Equal(paid) {
		t.Error("a screen that was on got more months")
	}
	if b, _ := s.BillingFor(ctx, id); b.Off != 0 {
		t.Errorf("%d screens off after buying; want 0", b.Off)
	}
	buy("all on", 1, 100000)
	if !until("screen 1").After(paid) {
		t.Error("with every screen on, a purchase must add time to all of them")
	}
}

// A paid order never takes more from the wallet than was paid for it, even when the screens changed in between.
func TestAPaidOrderNeverSpendsMoreThanItsAmount(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 0)
	ctx := context.Background()
	// two price steps: with 3 screens each one costs 50000, not the 80000 of a single screen
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 80000}, {FromScreens: 3, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 3)
	off := func(names ...string) {
		t.Helper()
		for _, n := range names {
			if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = NULL WHERE client_id = ? AND name = ?`, id, n); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := s.AddCredit(ctx, id, 150000, "test", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	off("screen 0")
	q, err := s.QuotePurchase(ctx, id, 0, 0, 1)
	if err != nil || q.Total != 50000 {
		t.Fatalf("quote for the one screen that is off: %+v, %v; want 50000", q, err)
	}
	p := Payment{ClientID: id, OrderID: uniq("order"), Amount: q.Total, Months: 1}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	// before the money lands a second screen goes off, and the wallet has plenty
	off("screen 1")
	if err := s.AddCredit(ctx, id, 300000, "test", false); err != nil {
		t.Fatal(err)
	}
	got, err := s.SettleOrder(ctx, p.OrderID, "settlement", "tx")
	if err != nil || got.Status != PaymentPaid || got.Note == "" {
		t.Fatalf("settle: %+v, %v; want paid with a note", got, err)
	}
	if b, _ := s.BillingFor(ctx, id); b.Balance != 350000 || b.Off != 2 {
		t.Fatalf("balance %d, off %d; want all 350000 kept and nothing bought", b.Balance, b.Off)
	}
	// every screen on again: the retry must not buy for all three
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 1 MONTH) WHERE client_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.RetryPaidOrders(ctx); err != nil {
		t.Fatal(err)
	}
	if b, _ := s.BillingFor(ctx, id); b.Balance != 350000 {
		t.Fatalf("balance %d after the retry; want 350000", b.Balance)
	}
	// back to the state that was ordered: now it goes through, for the approved amount
	off("screen 0")
	if err := s.RetryPaidOrders(ctx); err != nil {
		t.Fatal(err)
	}
	if b, _ := s.BillingFor(ctx, id); b.Balance != 300000 || b.Off != 0 {
		t.Fatalf("balance %d, off %d; want 300000 and none off", b.Balance, b.Off)
	}
}
