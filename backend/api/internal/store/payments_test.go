package store

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// Prices for these tests: one to three screens cost 50,000 a month each; a 100 MB storage pack costs 20,000 a month.
func paymentSetup(t *testing.T, s *Store) (ctx context.Context, clientID, packID int64) {
	t.Helper()
	ctx = context.Background()
	if err := s.SetPriceTiers(ctx, []PriceTier{{FromScreens: 1, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveStoragePacks(ctx, []StoragePack{{SizeMB: 100, PricePerMonth: 20000}}); err != nil {
		t.Fatal(err)
	}
	packs, err := s.ListStoragePacks(ctx)
	if err != nil || len(packs) == 0 {
		t.Fatalf("storage packs: %v, %v", packs, err)
	}
	return ctx, billedClient(t, s, 1), packs[0].ID
}

// The quote is the price the screen purchase then charges.
func TestQuoteIsWhatTheScreenPurchaseCharges(t *testing.T) {
	s := openTest(t)
	ctx, id, _ := paymentSetup(t, s)
	q, err := s.QuotePurchase(ctx, id, 0, 0, 2)
	if err != nil || q.ScreenCost != 100000 || q.Total != 100000 {
		t.Fatalf("quote: %+v, %v; want screen cost 100000", q, err)
	}
	if err := s.AddCredit(ctx, id, 500000, "test"); err != nil {
		t.Fatal(err)
	}
	cost, err := s.BuyScreenQuota(ctx, id, 2)
	if err != nil || cost != q.ScreenCost {
		t.Fatalf("buy: cost %d, err %v; the quote said %d", cost, err, q.ScreenCost)
	}
}

// A paid order goes into the wallet once and is bought from it. A second report from the payment company changes nothing.
func TestPaidOrderIsCreditedOnceAndBought(t *testing.T) {
	s := openTest(t)
	ctx, id, pack := paymentSetup(t, s)
	q, err := s.QuotePurchase(ctx, id, pack, 1, 1)
	if err != nil || q.Total != 70000 {
		t.Fatalf("quote: %+v, %v; want 70000", q, err)
	}
	p := Payment{ClientID: id, OrderID: uniq("DOOH-test-paid"), Amount: q.Total, PackID: pack, PackQty: 1, Slots: 1}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPaymentQR(ctx, p.OrderID, "000201QRIS", "tx-1"); err != nil {
		t.Fatal(err)
	}
	got, err := s.SettleOrder(ctx, p.OrderID, "settlement", "tx-1")
	if err != nil || got.Status != PaymentDone || got.Note != "" {
		t.Fatalf("settle: %+v, %v; want done with no note", got, err)
	}
	// the money came in and went out again: the wallet is back to zero, with the storage and the screen bought
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.Balance != 0 || b.StorageExtraMB != 100 || b.ExtraScreens != 1 {
		t.Fatalf("after settle: balance %d, storage extra %d MB, extra screens %d, err %v; want 0, 100, 1", b.Balance, b.StorageExtraMB, b.ExtraScreens, err)
	}
	again, err := s.SettleOrder(ctx, p.OrderID, "settlement", "tx-1")
	if err != nil || again.Status != PaymentDone {
		t.Fatalf("second settle: %+v, %v; want done", again, err)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.Balance != 0 || b.StorageExtraMB != 100 || b.ExtraScreens != 1 {
		t.Fatalf("after second settle: balance %d, storage extra %d MB, extra screens %d, err %v; want no change", b.Balance, b.StorageExtraMB, b.ExtraScreens, err)
	}
	var entries int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wallet_entries WHERE client_id = ? AND kind = 'payment'`, id).Scan(&entries); err != nil || entries != 1 {
		t.Fatalf("payment ledger lines: %d, err %v; want 1", entries, err)
	}
}

// A purchase that is refused after payment (here the pack was removed) keeps the money in the wallet and says why.
func TestPaidOrderKeepsMoneyWhenPurchaseIsRefused(t *testing.T) {
	s := openTest(t)
	ctx, id, pack := paymentSetup(t, s)
	q, err := s.QuotePurchase(ctx, id, pack, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p := Payment{ClientID: id, OrderID: uniq("DOOH-test-refused"), Amount: q.Total, PackID: pack, PackQty: 1}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM storage_packs WHERE id = ?`, pack); err != nil {
		t.Fatal(err)
	}
	got, err := s.SettleOrder(ctx, p.OrderID, "settlement", "tx-2")
	if err != nil || got.Status != PaymentPaid || got.Note == "" {
		t.Fatalf("settle: %+v, %v; want paid with a note", got, err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.Balance != q.Total {
		t.Fatalf("balance %d, err %v; want the paid %d to stay in the wallet", b.Balance, err, q.Total)
	}
	// the pack comes back: the retry buys it from the money that stayed in the wallet
	if _, err := s.db.ExecContext(ctx, `INSERT INTO storage_packs (id, size_mb, price_per_month) VALUES (?, 100, 20000)`, pack); err != nil {
		t.Fatal(err)
	}
	if err := s.RetryPaidOrders(ctx); err != nil {
		t.Fatal(err)
	}
	done, err := s.PaymentByOrder(ctx, p.OrderID)
	if err != nil || done.Status != PaymentDone || done.Note != "" {
		t.Fatalf("retry: %+v, %v; want done with no note", done, err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.Balance != 0 || b.StorageExtraMB != 100 {
		t.Fatalf("after retry: balance %d, storage extra %d MB, err %v; want 0, 100", b.Balance, b.StorageExtraMB, err)
	}
}

// An order that expires is closed, and a late report of payment does not reopen it.
func TestExpiredOrderStaysClosed(t *testing.T) {
	s := openTest(t)
	ctx, id, pack := paymentSetup(t, s)
	q, err := s.QuotePurchase(ctx, id, pack, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p := Payment{ClientID: id, OrderID: uniq("DOOH-test-expired"), Amount: q.Total, PackID: pack, PackQty: 1}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	if got, err := s.SettleOrder(ctx, p.OrderID, "expire", ""); err != nil || got.Status != PaymentFailed {
		t.Fatalf("expire: %+v, %v; want failed", got, err)
	}
	if got, err := s.SettleOrder(ctx, p.OrderID, "settlement", "tx-3"); err != nil || got.Status != PaymentFailed {
		t.Fatalf("late settlement: %+v, %v; want still failed", got, err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.Balance != 0 {
		t.Fatalf("balance %d, err %v; want 0", b.Balance, err)
	}
}

// Orders still waiting are listed for the background check once they are older than the age given.
func TestPendingOrdersAreListed(t *testing.T) {
	s := openTest(t)
	ctx, id, pack := paymentSetup(t, s)
	p := Payment{ClientID: id, OrderID: uniq("DOOH-test-pending"), Amount: 20000, PackID: pack, PackQty: 1}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	// the test database keeps orders from earlier runs, so check for this test's order only
	listed := func(list []Payment, orderID string) bool {
		for _, x := range list {
			if x.OrderID == orderID {
				return true
			}
		}
		return false
	}
	list, err := s.PendingPayments(ctx, 0)
	if err != nil || !listed(list, p.OrderID) {
		t.Fatalf("pending: %+v, %v; want this test's order listed", list, err)
	}
	if list, err := s.PendingPayments(ctx, time.Hour); err != nil || listed(list, p.OrderID) {
		t.Fatalf("pending younger than an hour: %+v, %v; want this test's order not listed", list, err)
	}
}

// Renewals due in the next 30 days are listed with their price; later ones are not.
func TestUpcomingChargesCoverTheNext30Days(t *testing.T) {
	s := openTest(t)
	ctx, id, _ := paymentSetup(t, s)
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 10 DAY) WHERE client_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || len(b.Upcoming) != 1 || b.Upcoming[0].Kind != "screens" || b.UpcomingTotal != 50000 {
		t.Fatalf("upcoming: %+v, total %d, err %v; want one screens charge of 50000", b.Upcoming, b.UpcomingTotal, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 40 DAY) WHERE client_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || len(b.Upcoming) != 0 || b.UpcomingTotal != 0 {
		t.Fatalf("upcoming after 40 days: %+v, total %d, err %v; want none", b.Upcoming, b.UpcomingTotal, err)
	}
}

// A purchase refused part way rolls back the part that went through: the order stays paid, the storage is not bought,
// and the retry buys both once the wallet can pay, with one debit each even when several retries run at once.
func TestRefusedPartPurchaseRollsBackAndRetryBuysOnce(t *testing.T) {
	s := openTest(t)
	ctx, id, pack := paymentSetup(t, s)
	// a pack and one screen, but only the pack price is paid in
	p := Payment{ClientID: id, OrderID: uniq("DOOH-partial"), Amount: 20000, PackID: pack, PackQty: 1, Slots: 1}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	got, err := s.SettleOrder(ctx, p.OrderID, "settlement", "tx-3")
	if err != nil || got.Status != PaymentPaid || got.Note == "" {
		t.Fatalf("settle: %+v, %v; want paid with a note", got, err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.Balance != 20000 || b.StorageExtraMB != 0 || b.ExtraScreens != 0 {
		t.Fatalf("after refusal: balance %d, storage extra %d MB, extra screens %d, err %v; want 20000, 0, 0", b.Balance, b.StorageExtraMB, b.ExtraScreens, err)
	}
	if err := s.AddCredit(ctx, id, 50000, "test"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = s.RetryPaidOrders(ctx)
		}()
	}
	wg.Wait()
	done, err := s.PaymentByOrder(ctx, p.OrderID)
	if err != nil || done.Status != PaymentDone {
		t.Fatalf("retry: %+v, %v; want done", done, err)
	}
	if b, err := s.BillingFor(ctx, id); err != nil || b.Balance != 0 || b.StorageExtraMB != 100 || b.ExtraScreens != 1 {
		t.Fatalf("after retry: balance %d, storage extra %d MB, extra screens %d, err %v; want 0, 100, 1", b.Balance, b.StorageExtraMB, b.ExtraScreens, err)
	}
	var debits int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wallet_entries WHERE client_id = ? AND kind IN ('storage quota', 'screen quota')`, id).Scan(&debits); err != nil || debits != 2 {
		t.Fatalf("purchase ledger lines: %d, err %v; want 2, one storage and one screen", debits, err)
	}
}

// The same choice asked twice gives the same waiting order, and a client cannot have more than the cap waiting at once.
func TestOpenPaymentReusesAndCapsWaitingOrders(t *testing.T) {
	s := openTest(t)
	ctx, id, pack := paymentSetup(t, s)
	open := func(slots int) (Payment, bool, error) {
		p := Payment{ClientID: id, OrderID: uniq("DOOH-cap"), Amount: int64(50000 * slots), PackID: pack, Slots: slots}
		reused, err := s.OpenPayment(ctx, &p, 2)
		return p, reused, err
	}
	first, reused, err := open(1)
	if err != nil || reused {
		t.Fatalf("first: reused %v, err %v; want a new order", reused, err)
	}
	again, reused, err := open(1)
	if err != nil || !reused || again.ID != first.ID {
		t.Fatalf("same choice: reused %v, order %d, err %v; want order %d again", reused, again.ID, err, first.ID)
	}
	if _, _, err := open(2); err != nil {
		t.Fatalf("second choice: %v", err)
	}
	if _, _, err := open(3); !errors.Is(err, ErrTooManyOpen) {
		t.Fatalf("third waiting order: err %v; want ErrTooManyOpen", err)
	}
}

// An order Midtrans has never seen is closed only once it is older than the given age, judged by the database clock.
func TestStaleUnpaidOrderIsClosedOnlyWhenOld(t *testing.T) {
	s := openTest(t)
	ctx, id, _ := paymentSetup(t, s)
	p := Payment{ClientID: id, OrderID: uniq("DOOH-stale"), Amount: 50000, Slots: 1}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	if err := s.CloseStaleOrder(ctx, p.OrderID, time.Hour); err != nil {
		t.Fatal(err)
	}
	if got, err := s.PaymentByOrder(ctx, p.OrderID); err != nil || got.Status != PaymentPending {
		t.Fatalf("new order: %+v, %v; want still pending", got, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE payments SET created_at = DATE_SUB(NOW(3), INTERVAL 2 HOUR) WHERE order_id = ?`, p.OrderID); err != nil {
		t.Fatal(err)
	}
	if err := s.CloseStaleOrder(ctx, p.OrderID, time.Hour); err != nil {
		t.Fatal(err)
	}
	if got, err := s.PaymentByOrder(ctx, p.OrderID); err != nil || got.Status != PaymentFailed {
		t.Fatalf("old order: %+v, %v; want failed", got, err)
	}
}

// A flagged order is left out of the sweep, even when it is old. An old order that is not flagged is in it (the control).
func TestFlaggedOrderIsLeftOutOfTheSweep(t *testing.T) {
	s := openTest(t)
	ctx, id, _ := paymentSetup(t, s)
	flagged := Payment{ClientID: id, OrderID: uniq("DOOH-flag"), Amount: 50000, Slots: 1}
	control := Payment{ClientID: id, OrderID: uniq("DOOH-ctl"), Amount: 50000, Slots: 1}
	for _, p := range []*Payment{&flagged, &control} {
		if err := s.CreatePayment(ctx, p); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE payments SET created_at = DATE_SUB(NOW(3), INTERVAL 1 HOUR) WHERE order_id = ?`, p.OrderID); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.FlagReview(ctx, flagged.OrderID, "check the amount"); err != nil {
		t.Fatal(err)
	}
	orders, err := s.PendingPayments(ctx, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, o := range orders {
		seen[o.OrderID] = true
	}
	if !seen[control.OrderID] {
		t.Fatalf("control order is not in the sweep; the check below proves nothing")
	}
	if seen[flagged.OrderID] {
		t.Fatalf("flagged order is in the sweep")
	}
	if got, err := s.PaymentByOrder(ctx, flagged.OrderID); err != nil || got.Status != PaymentReview {
		t.Fatalf("flagged: %+v, %v; want review", got, err)
	}
}
