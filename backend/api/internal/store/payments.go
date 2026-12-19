package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Online payment by QR code. One order is storage packs and/or extra screens. Its price is worked out here, from the
// current prices; the browser sends only what it wants. When the payment comes through, the amount goes into the wallet
// once, and the purchase is then made from the wallet, so the wallet ledger shows both steps.

// Payment status. pending: waiting for the QR payment. paid: the money is in the wallet and the purchase may not be made
// yet. done: paid and bought. failed: expired, cancelled, denied, or it could not start.
const (
	PaymentPending = "pending"
	PaymentPaid    = "paid"
	PaymentDone    = "done"
	PaymentFailed  = "failed"
)

// Payment is one order.
type Payment struct {
	ID          int64
	ClientID    int64
	OrderID     string // our id for the order; the payment company knows it too
	Amount      int64  // rupiah
	PackID      int64  // storage pack, 0 when none
	PackQty     int    // how many packs of it
	Slots       int    // extra screens for one month, 0 when none
	Status      string
	QRString    string // the QRIS text the client turns into a QR code
	ProviderRef string // the payment company's transaction id
	Note        string // why the purchase did not go through after payment; "" when it did
	CreatedAt   time.Time
}

// Quote is the price of a purchase at today's prices, in rupiah.
type Quote struct {
	StorageCost int64 `json:"storage_cost"`
	ScreenCost  int64 `json:"screen_cost"`
	Total       int64 `json:"total"`
}

// QuotePurchase prices packQty packs of storage pack packID and slots extra screens for one month. The screen price is
// the one BuyScreenQuota charges, so the quote and the purchase always agree.
func (s *Store) QuotePurchase(ctx context.Context, clientID, packID int64, packQty, slots int) (Quote, error) {
	var q Quote
	if packQty > 0 {
		var price int64
		err := s.db.QueryRowContext(ctx, `SELECT price_per_month FROM storage_packs WHERE id = ?`, packID).Scan(&price)
		if errors.Is(err, sql.ErrNoRows) {
			return q, ErrNotFound
		}
		if err != nil {
			return q, err
		}
		q.StorageCost = price * int64(packQty)
	}
	if slots > 0 {
		free, err := s.GetFreeScreens(ctx)
		if err != nil {
			return q, err
		}
		var extra int
		err = s.db.QueryRowContext(ctx, `SELECT CASE WHEN screen_quota_until > NOW(3) THEN screen_quota ELSE 0 END FROM clients WHERE id = ?`, clientID).Scan(&extra)
		if err != nil {
			return q, err
		}
		price, err := tierFor(ctx, s.db, free+extra+slots)
		if err != nil {
			return q, err
		}
		q.ScreenCost = price * int64(slots)
	}
	q.Total = q.StorageCost + q.ScreenCost
	return q, nil
}

// CreatePayment records a new order. It starts pending.
func (s *Store) CreatePayment(ctx context.Context, p *Payment) error {
	var pack sql.NullInt64
	if p.PackQty > 0 {
		pack = sql.NullInt64{Int64: p.PackID, Valid: true}
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO payments (client_id, order_id, amount, pack_id, pack_qty, slots) VALUES (?, ?, ?, ?, ?, ?)`,
		p.ClientID, p.OrderID, p.Amount, pack, p.PackQty, p.Slots)
	if err != nil {
		return err
	}
	p.ID, err = res.LastInsertId()
	p.Status = PaymentPending
	return err
}

// SetPaymentQR saves the QR text and the payment company's transaction id of a pending order.
func (s *Store) SetPaymentQR(ctx context.Context, orderID, qr, providerRef string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE payments SET qr_string = ?, provider_ref = ? WHERE order_id = ? AND status = 'pending'`, qr, providerRef, orderID)
	return err
}

// PaymentFor reads one order of a client. ErrNotFound when it is not theirs or does not exist.
func (s *Store) PaymentFor(ctx context.Context, clientID, id int64) (Payment, error) {
	return scanPayment(s.db.QueryRowContext(ctx, paymentSelect+` WHERE id = ? AND client_id = ?`, id, clientID))
}

// PaymentByOrder reads an order by our order id.
func (s *Store) PaymentByOrder(ctx context.Context, orderID string) (Payment, error) {
	return scanPayment(s.db.QueryRowContext(ctx, paymentSelect+` WHERE order_id = ?`, orderID))
}

// PendingPayments lists orders still waiting for payment that are older than age, oldest first (at most 50).
func (s *Store) PendingPayments(ctx context.Context, age time.Duration) ([]Payment, error) {
	rows, err := s.db.QueryContext(ctx, paymentSelect+` WHERE status = 'pending' AND created_at < DATE_SUB(NOW(3), INTERVAL ? SECOND) ORDER BY id LIMIT 50`, int(age.Seconds()))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Payment
	for rows.Next() {
		p, err := scanPaymentRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CloseOrder marks a pending order failed: it expired, was cancelled or denied, or could not be started.
// A paid order is left alone.
func (s *Store) CloseOrder(ctx context.Context, orderID string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE payments SET status = 'failed' WHERE order_id = ? AND status = 'pending'`, orderID)
	return err
}

// SettleOrder applies the payment company's status for an order. "settlement" means paid: the amount goes into the
// wallet once, and the order's items are bought from the wallet. "expire", "cancel", "deny" and "failure" close a pending
// order. Any other status changes nothing. It is safe to run again and again for the same order: the money goes in once.
func (s *Store) SettleOrder(ctx context.Context, orderID, transactionStatus, providerRef string) (Payment, error) {
	switch transactionStatus {
	case "settlement":
		return s.markPaid(ctx, orderID, providerRef)
	case "expire", "cancel", "deny", "failure":
		if err := s.CloseOrder(ctx, orderID); err != nil {
			return Payment{}, err
		}
	}
	return s.PaymentByOrder(ctx, orderID)
}

// markPaid moves a pending order to paid and puts its amount in the wallet, in one transaction that holds the order row
// and the client row. A second call finds the order already paid and does nothing more.
func (s *Store) markPaid(ctx context.Context, orderID, providerRef string) (Payment, error) {
	var p Payment
	paidNow := false
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		got, err := scanPaymentRow(tx.QueryRowContext(ctx, paymentSelect+` WHERE order_id = ? FOR UPDATE`, orderID))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		p = got
		if p.Status != PaymentPending {
			return nil
		}
		if _, _, err := lockClient(ctx, tx, p.ClientID); err != nil {
			return err
		}
		if err := move(ctx, tx, p.ClientID, p.Amount, "payment", "QR payment "+p.OrderID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE payments SET status = 'paid', provider_ref = ?, paid_at = NOW(3) WHERE id = ?`, providerRef, p.ID); err != nil {
			return err
		}
		p.Status = PaymentPaid
		paidNow = true
		return nil
	})
	if err != nil || !paidNow {
		return p, err
	}
	return s.fulfil(ctx, p)
}

// fulfil buys what a paid order asked for, from the wallet that the payment just filled. If a purchase is refused (a pack
// was removed, a price went up), the money stays in the wallet and the note says so. The order becomes done when all of
// it is bought. The error is only for a failed database write; a refused purchase is recorded in the note.
func (s *Store) fulfil(ctx context.Context, p Payment) (Payment, error) {
	var buyErr error
	if p.PackQty > 0 {
		_, buyErr = s.BuyStoragePack(ctx, p.ClientID, p.PackID, p.PackQty)
	}
	if buyErr == nil && p.Slots > 0 {
		_, buyErr = s.BuyScreenQuota(ctx, p.ClientID, p.Slots)
	}
	if buyErr != nil {
		p.Note = "Paid, but the purchase did not go through. The money is in your wallet."
		_, err := s.db.ExecContext(ctx, `UPDATE payments SET note = ? WHERE id = ?`, p.Note, p.ID)
		return p, err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE payments SET status = 'done' WHERE id = ?`, p.ID); err != nil {
		return p, err
	}
	p.Status = PaymentDone
	return p, nil
}

const paymentSelect = `SELECT id, client_id, order_id, amount, COALESCE(pack_id, 0), pack_qty, slots, status, COALESCE(qr_string, ''), provider_ref, note, created_at FROM payments`

// rowScanner is a *sql.Row or a *sql.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanPaymentRow(sc rowScanner) (Payment, error) {
	var p Payment
	err := sc.Scan(&p.ID, &p.ClientID, &p.OrderID, &p.Amount, &p.PackID, &p.PackQty, &p.Slots, &p.Status, &p.QRString, &p.ProviderRef, &p.Note, &p.CreatedAt)
	return p, err
}

func scanPayment(row *sql.Row) (Payment, error) {
	p, err := scanPaymentRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}
