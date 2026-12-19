package store

import (
	"context"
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
	p := Payment{ClientID: id, OrderID: "DOOH-test-paid", Amount: q.Total, PackID: pack, PackQty: 1, Slots: 1}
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
	p := Payment{ClientID: id, OrderID: "DOOH-test-refused", Amount: q.Total, PackID: pack, PackQty: 1}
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
}

// An order that expires is closed, and a late report of payment does not reopen it.
func TestExpiredOrderStaysClosed(t *testing.T) {
	s := openTest(t)
	ctx, id, pack := paymentSetup(t, s)
	q, err := s.QuotePurchase(ctx, id, pack, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p := Payment{ClientID: id, OrderID: "DOOH-test-expired", Amount: q.Total, PackID: pack, PackQty: 1}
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
	p := Payment{ClientID: id, OrderID: "DOOH-test-pending", Amount: 20000, PackID: pack, PackQty: 1}
	if err := s.CreatePayment(ctx, &p); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	list, err := s.PendingPayments(ctx, 0)
	if err != nil || len(list) != 1 || list[0].OrderID != p.OrderID {
		t.Fatalf("pending: %+v, %v; want the one order", list, err)
	}
	if list, err := s.PendingPayments(ctx, time.Hour); err != nil || len(list) != 0 {
		t.Fatalf("pending younger than an hour: %+v, %v; want none", list, err)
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
