package store

import (
	"context"
	"database/sql"
	"testing"
)

// pinDefaultFree sets the default free screens for one test and puts the old value back afterwards.
func pinDefaultFree(t *testing.T, s *Store, n int) {
	t.Helper()
	ctx := context.Background()
	old, err := s.GetFreeScreens(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.SaveFreeScreens(context.Background(), old); err != nil {
			t.Errorf("restore default free screens: %v", err)
		}
	})
	if err := s.SaveFreeScreens(ctx, n); err != nil {
		t.Fatal(err)
	}
}

// freeByName returns, by screen name, whether each screen is on (Paid is true for a free screen too).
func freeByName(t *testing.T, s *Store, clientID int64) map[string]bool {
	t.Helper()
	list, err := s.ListScreens(context.Background(), clientID)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, sc := range list {
		out[sc.Name] = sc.Paid
	}
	return out
}

// The oldest screens up to the free number are free: on, never charged. The rest are billed by the month, so they are
// off until bought. Buying pays only for the billable screens.
func TestFreeScreensAreTheOldestAndOnlyTheRestArePaid(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 2)
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 4)
	b, err := s.BillingFor(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if b.Screens != 4 || b.FreeScreens != 2 || b.BillableScreens != 2 || b.Off != 2 || b.PricePerMonth != 50000 {
		t.Fatalf("4 screens, 2 free: screens %d, free %d, billable %d, off %d, price %d; want 4, 2, 2, 2, 50000",
			b.Screens, b.FreeScreens, b.BillableScreens, b.Off, b.PricePerMonth)
	}
	on := freeByName(t, s, id)
	if !on["screen 0"] || !on["screen 1"] || on["screen 2"] || on["screen 3"] {
		t.Fatalf("on before buying: %v; want the two oldest on and the two newer off", on)
	}
	if err := s.AddCredit(ctx, id, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	cost, err := s.Buy(ctx, id, 1)
	if err != nil || cost != 2*50000 {
		t.Fatalf("buy 1 month: cost %d, err %v; want 100000 for the two billable screens", cost, err)
	}
	on = freeByName(t, s, id)
	if !on["screen 0"] || !on["screen 1"] || !on["screen 2"] || !on["screen 3"] {
		t.Fatalf("after buying: %v; want all four on", on)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.Off != 0 || b.NextEnd == nil {
		t.Fatalf("after buying: off %d, next end %v, err %v; want off 0 and a next end date", b.Off, b.NextEnd, err)
	}
}

// Renewal charges only the billable screens. Free screens with an old paid-until date are not charged.
func TestRenewalSkipsFreeScreens(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 2)
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 4)
	if err := s.AddCredit(ctx, id, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	// every screen's month has run out, the free ones included
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_SUB(NOW(3), INTERVAL 1 DAY) WHERE client_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	before, err := s.BillingFor(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.RenewDue(ctx); err != nil || n < 1 {
		t.Fatalf("renew due: renewed %d, err %v", n, err)
	}
	after, err := s.BillingFor(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if before.Balance-after.Balance != 2*50000 {
		t.Fatalf("renewal took %d; want 100000 for the two billable screens only", before.Balance-after.Balance)
	}
}

// Deleting the oldest screen moves the free status to the next one.
func TestDeletingTheOldestMovesFreeStatus(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 1)
	ctx := context.Background()
	id := billedClient(t, s, 2)
	list, err := s.ListScreens(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	var oldest Screen
	for _, sc := range list {
		if oldest.ID == 0 || sc.ID < oldest.ID {
			oldest = sc
		}
	}
	if oldest.ID == 0 {
		t.Fatal("no screens listed")
	}
	if err := s.DeleteScreen(ctx, id, oldest.ID); err != nil {
		t.Fatal(err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.Screens != 1 || b.FreeScreens != 1 || b.BillableScreens != 0 {
		t.Fatalf("after delete: screens %d, free %d, billable %d, err %v; want 1, 1, 0", b.Screens, b.FreeScreens, b.BillableScreens, err)
	}
}

// Adding screens has no limit. The screen above the free ones is listed and is off until it is paid for.
func TestAddingScreensHasNoLimit(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 1)
	ctx := context.Background()
	id := billedClient(t, s, 5)
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.Screens != 5 || b.BillableScreens != 4 {
		t.Fatalf("5 screens: screens %d, billable %d, err %v; want 5 and 4", b.Screens, b.BillableScreens, err)
	}
}

// screenIDNamed returns the id of the client's screen with this name.
func screenIDNamed(t *testing.T, s *Store, clientID int64, name string) int64 {
	t.Helper()
	var id int64
	if err := s.db.QueryRowContext(context.Background(), `SELECT id FROM screens WHERE client_id = ? AND name = ?`, clientID, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// walletOf returns a client's balance in rupiah.
func walletOf(t *testing.T, s *Store, clientID int64) int64 {
	t.Helper()
	b, err := s.BillingFor(context.Background(), clientID)
	if err != nil {
		t.Fatal(err)
	}
	return b.Balance
}

// refundsOf sums the refund rows in a client's wallet.
func refundsOf(t *testing.T, s *Store, clientID int64) int64 {
	t.Helper()
	var sum int64
	if err := s.db.QueryRowContext(context.Background(), `SELECT COALESCE(SUM(amount), 0) FROM wallet_entries WHERE client_id = ? AND kind = 'refund'`, clientID).Scan(&sum); err != nil {
		t.Fatal(err)
	}
	return sum
}

// savedTiers reads the price tiers so a test can put them back.
func savedTiers(t *testing.T, s *Store) []PriceTier {
	t.Helper()
	rows, err := s.db.QueryContext(context.Background(), `SELECT from_screens, price_per_month FROM price_tiers`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []PriceTier
	for rows.Next() {
		var p PriceTier
		if err := rows.Scan(&p.FromScreens, &p.PricePerMonth); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Cutting the bonus turns a screen that stops being free into a grace screen: on for one month at no charge, then off
// until bought. Renewal never charges a grace screen.
func TestBonusCutKeepsAScreenOnForOneGraceMonth(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 0)
	ctx := context.Background()
	id := billedClient(t, s, 3)
	if err := s.SetClientFree(ctx, id, 3, 0); err != nil { // bonus 3: all three free
		t.Fatal(err)
	}
	if err := s.SetClientFree(ctx, id, 1, 0); err != nil { // bonus 1: only the oldest stays free
		t.Fatal(err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.FreeScreens != 1 || b.BillableScreens != 2 || b.Off != 0 {
		t.Fatalf("after the cut: free %d, billable %d, off %d, err %v; want 1, 2, 0 (grace keeps them on)", b.FreeScreens, b.BillableScreens, b.Off, err)
	}
	var graceOn, paidNow int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(paid_until IS NOT NULL), 0) FROM screens WHERE id = ? AND grace_until > NOW(3)`, screenIDNamed(t, s, id, "screen 1")).Scan(&graceOn, &paidNow); err != nil {
		t.Fatal(err)
	}
	if graceOn != 1 || paidNow != 0 {
		t.Fatalf("screen 1: grace rows %d, paid rows %d; want 1 and 0", graceOn, paidNow)
	}
	if on := freeByName(t, s, id); !on["screen 1"] || !on["screen 2"] {
		t.Fatalf("on during grace: %v; want screen 1 and 2 on", on)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET grace_until = DATE_SUB(NOW(3), INTERVAL 1 DAY) WHERE client_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCredit(ctx, id, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	before := walletOf(t, s, id)
	if _, err := s.RenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	if walletOf(t, s, id) != before {
		t.Fatal("renewal charged a screen after its grace month; want no charge")
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.Off != 2 {
		t.Fatalf("after grace: off %d, err %v; want 2", b.Off, err)
	}
	if on := freeByName(t, s, id); on["screen 1"] || on["screen 2"] {
		t.Fatalf("after grace: %v; want screen 1 and 2 off", on)
	}
}

// A screen that becomes free gives back the unused part of its paid month: 15 of 31 days of a 50000 month is about
// 24193 rupiah. The refund is within one rupiah of 24192, because the time moves every second.
func TestRefundWhenAScreenBecomesFree(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 0)
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 2)
	if err := s.AddCredit(ctx, id, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 1); err != nil { // 2 billable screens: 100000
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 15 DAY) WHERE client_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	before := walletOf(t, s, id)
	if err := s.SetClientFree(ctx, id, 1, 0); err != nil { // screen 0 becomes free
		t.Fatal(err)
	}
	refund := refundsOf(t, s, id)
	if d := refund - 24192; d < -1 || d > 1 {
		t.Fatalf("refund %d; want about 24192 (15 of 30 days of 50000)", refund)
	}
	if got := walletOf(t, s, id); got != before+refund {
		t.Fatalf("balance %d; want %d (before plus the refund only)", got, before+refund)
	}
	var paid sql.NullTime
	if err := s.db.QueryRowContext(ctx, `SELECT paid_until FROM screens WHERE id = ?`, screenIDNamed(t, s, id, "screen 0")).Scan(&paid); err != nil {
		t.Fatal(err)
	}
	if paid.Valid {
		t.Fatalf("screen 0 paid_until %v after it became free; want NULL", paid.Time)
	}
}

// Deleting the oldest screen moves free status to the next screen, and that screen gives back its unused paid time.
func TestDeletingTheOldestRefundsTheNextScreen(t *testing.T) {
	s := openTest(t)
	pinDefaultFree(t, s, 1)
	ctx := context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 2) // screen 0 free, screen 1 billable
	if err := s.AddCredit(ctx, id, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 1); err != nil { // 1 billable screen: 50000
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 15 DAY) WHERE client_id = ? AND name = 'screen 1'`, id); err != nil {
		t.Fatal(err)
	}
	before := walletOf(t, s, id)
	if err := s.DeleteScreen(ctx, id, screenIDNamed(t, s, id, "screen 0")); err != nil {
		t.Fatal(err)
	}
	refund := refundsOf(t, s, id)
	if d := refund - 24192; d < -1 || d > 1 {
		t.Fatalf("refund %d after the oldest was deleted; want about 24192", refund)
	}
	if got := walletOf(t, s, id); got != before+refund {
		t.Fatalf("balance %d; want %d", got, before+refund)
	}
	if on := freeByName(t, s, id); !on["screen 1"] {
		t.Fatalf("screen 1 after it became free: %v; want on", on)
	}
}

// With no price tier there is nothing to give back: the screen becomes free, its paid time ends, and no money moves.
func TestNoRefundWithoutAPrice(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	saved := savedTiers(t, s)
	t.Cleanup(func() {
		if err := s.SetPriceTiers(context.Background(), saved); err != nil {
			t.Errorf("restore price tiers: %v", err)
		}
	})
	pinDefaultFree(t, s, 0)
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	id := billedClient(t, s, 2)
	if err := s.AddCredit(ctx, id, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 15 DAY) WHERE client_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM price_tiers`); err != nil {
		t.Fatal(err)
	}
	before := walletOf(t, s, id)
	if err := s.SetClientFree(ctx, id, 1, 0); err != nil {
		t.Fatal(err)
	}
	if refundsOf(t, s, id) != 0 || walletOf(t, s, id) != before {
		t.Fatalf("no price: refund %d, balance %d (was %d); want no refund and no change", refundsOf(t, s, id), walletOf(t, s, id), before)
	}
	var paid sql.NullTime
	if err := s.db.QueryRowContext(ctx, `SELECT paid_until FROM screens WHERE id = ?`, screenIDNamed(t, s, id, "screen 0")).Scan(&paid); err != nil {
		t.Fatal(err)
	}
	if paid.Valid {
		t.Fatalf("screen 0 paid_until %v; want NULL", paid.Time)
	}
}

// A client that is not billed is not charged, so a change to the free screens settles nothing for it.
func TestUnbilledClientSettlesNothing(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	pinDefaultFree(t, s, 1)
	id := billedClient(t, s, 2)
	if err := s.SetBilled(ctx, id, false); err != nil {
		t.Fatal(err)
	}
	pinDefaultFree(t, s, 0) // screen 0 would lose its free status if the client were billed
	var marked int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE client_id = ? AND (grace_until IS NOT NULL OR paid_until IS NOT NULL)`, id).Scan(&marked); err != nil {
		t.Fatal(err)
	}
	if marked != 0 {
		t.Fatalf("unbilled client: %d screens got grace or paid time; want 0", marked)
	}
	if on := freeByName(t, s, id); !on["screen 0"] || !on["screen 1"] {
		t.Fatalf("unbilled client: %v; want every screen on", on)
	}
}
