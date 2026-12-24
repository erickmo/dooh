package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Online payment by QR code. One order is storage packs and/or months for the client's paid screens. Its price is worked out here, from the
// current prices; the browser sends only what it wants. When the payment comes through, the amount goes into the wallet
// once. The purchase is then made from the wallet in one transaction with the order row locked: either all of it goes
// through, or none of it does. A refused purchase (a pack was removed, it now costs more than was paid, the wallet is
// short) leaves the order paid with a note, and the sweep tries again for a week. The money is in the wallet meanwhile.

// Payment status. pending: waiting for the QR payment. paid: the money is in the wallet and the purchase is not all made
// yet. done: paid and bought. failed: expired, cancelled, denied, or it could not start. review: the paid amount did not
// match the order, so nothing was credited and a person must look.
const (
	PaymentPending = "pending"
	PaymentPaid    = "paid"
	PaymentDone    = "done"
	PaymentFailed  = "failed"
	PaymentReview  = "review"
)

// ErrTooManyOpen means the client already has as many orders waiting for payment as it may have.
var ErrTooManyOpen = errors.New("too many orders waiting for payment")

// ErrPriceChanged means a paid order would now cost more than was paid for it.
var ErrPriceChanged = errors.New("the order now costs more than was paid")

// Payment is one order.
type Payment struct {
	ID          int64
	ClientID    int64
	OrderID     string // our id for the order; the payment company knows it too
	Amount      int64  // rupiah
	PackID      int64  // storage pack, 0 when none
	PackQty     int    // how many packs of it
	Months      int    // months for the client's paid screens, 0 when none
	Screens     int    // places of screen quota to add, for one month; 0 when none
	Sandbox     bool   // opened on Midtrans' test site: no real money
	Status      string
	QRString    string // the QRIS text the client turns into a QR code
	ProviderRef string // the payment company's transaction id
	Note        string // why the purchase is not all made; "" when it is
	CreatedAt   time.Time
	CheckedAt   time.Time // when the payment company was last asked about it; zero when never
}

// Quote is the price of a purchase at today's prices, in rupiah.
type Quote struct {
	StorageCost int64 `json:"storage_cost"`
	Screens     int   `json:"screens"` // screens the months are for (see buyTargets)
	ScreensCost int64 `json:"screens_cost"`
	Total       int64 `json:"total"`
}

// The smallest and largest wallet top-up, in rupiah. A QRIS code cannot take more than 10 million.
const (
	MinTopUp = 10_000
	MaxTopUp = 10_000_000
)

// QuotePurchase prices packQty packs of storage pack packID, and months more months for the client's paid screens, at
// today's prices. Months are refused the way Buy refuses them: billing off, no screens, only free screens, no price.
func (s *Store) QuotePurchase(ctx context.Context, clientID, packID int64, packQty, months int) (Quote, error) {
	var q Quote
	if months > 0 {
		b, err := s.BillingFor(ctx, clientID)
		switch {
		case err != nil:
			return q, err
		case !b.Billed:
			return q, ErrBillingOff
		case b.Screens == 0:
			return q, ErrNoScreens
		case b.BillableScreens == 0:
			return q, ErrNoPaidScreens
		case b.PricePerMonth == 0:
			return q, ErrNoPricing
		}
		q.Screens = b.BillableScreens
		if b.Off > 0 {
			q.Screens = b.Off // as buyTargets: the screens that are off come first
		}
		q.ScreensCost = b.PricePerMonth * int64(q.Screens) * int64(months)
	}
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
	q.Total = q.StorageCost + q.ScreensCost
	return q, nil
}

// statementRunner is a *sql.DB or a *sql.Tx.
type statementRunner interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func insertPayment(ctx context.Context, ex statementRunner, p *Payment) error {
	var pack sql.NullInt64
	if p.PackQty > 0 {
		pack = sql.NullInt64{Int64: p.PackID, Valid: true}
	}
	res, err := ex.ExecContext(ctx, `INSERT INTO payments (client_id, order_id, amount, pack_id, pack_qty, months, screens, sandbox) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ClientID, p.OrderID, p.Amount, pack, p.PackQty, p.Months, p.Screens, p.Sandbox)
	if err != nil {
		return err
	}
	p.ID, err = res.LastInsertId()
	p.Status = PaymentPending
	return err
}

// CreatePayment records a new order. It starts pending.
func (s *Store) CreatePayment(ctx context.Context, p *Payment) error {
	return insertPayment(ctx, s.db, p)
}

// OpenPayment records a new order for the client. If the client already has a pending order for the same choice and
// amount, that order is returned instead (reused is true), so a double click shows the same QR code. It refuses with
// ErrTooManyOpen when the client already has maxOpen orders waiting. The client row is locked for the check and the
// insert, so two requests at once cannot both get through.
func (s *Store) OpenPayment(ctx context.Context, p *Payment, maxOpen int) (reused bool, err error) {
	if p.PackQty == 0 {
		p.PackID = 0
	}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, p.ClientID); err != nil {
			return err
		}
		got, err := scanPaymentRow(tx.QueryRowContext(ctx, paymentSelect+` WHERE client_id = ? AND status = 'pending' AND amount = ? AND COALESCE(pack_id, 0) = ? AND pack_qty = ? AND months = ? AND screens = ? AND sandbox = ? ORDER BY id DESC LIMIT 1`,
			p.ClientID, p.Amount, p.PackID, p.PackQty, p.Months, p.Screens, p.Sandbox))
		if err == nil {
			*p = got
			reused = true
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var open int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM payments WHERE client_id = ? AND status = 'pending'`, p.ClientID).Scan(&open); err != nil {
			return err
		}
		if open >= maxOpen {
			return ErrTooManyOpen
		}
		return insertPayment(ctx, tx, p)
	})
	return reused, err
}

// SetPaymentQR saves the QR text and the payment company's transaction id of a pending order.
func (s *Store) SetPaymentQR(ctx context.Context, orderID, qr, providerRef string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE payments SET qr_string = ?, provider_ref = ? WHERE order_id = ? AND status = 'pending'`, qr, providerRef, orderID)
	return err
}

// TouchChecked records when the payment company was last asked about the order. The time comes from Go, in UTC, so it
// compares right with the time the server reads back.
func (s *Store) TouchChecked(ctx context.Context, orderID string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE payments SET checked_at = ? WHERE order_id = ?`, at.UTC(), orderID)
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

// PendingPayments lists orders still waiting for payment that are older than age, the ones checked longest ago first
// (at most 50). A never-checked order comes first.
func (s *Store) PendingPayments(ctx context.Context, age time.Duration) ([]Payment, error) {
	rows, err := s.db.QueryContext(ctx, paymentSelect+` WHERE status = 'pending' AND created_at < DATE_SUB(NOW(3), INTERVAL ? SECOND) ORDER BY checked_at, id LIMIT 50`, int(age.Seconds()))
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

// CloseStaleOrder closes a pending order that is older than age. The age is judged by the database clock, the same
// clock that set created_at.
func (s *Store) CloseStaleOrder(ctx context.Context, orderID string, age time.Duration) error {
	_, err := s.db.ExecContext(ctx, `UPDATE payments SET status = 'failed' WHERE order_id = ? AND status = 'pending' AND created_at < DATE_SUB(NOW(3), INTERVAL ? SECOND)`, orderID, int(age.Seconds()))
	return err
}

// FlagReview sets aside a pending order whose paid amount does not match it. Nothing is credited.
func (s *Store) FlagReview(ctx context.Context, orderID, note string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE payments SET status = 'review', note = ? WHERE order_id = ? AND status = 'pending'`, note, orderID)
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
// and the client row. Then it buys what the order asked for. A second call finds the order already paid and does nothing.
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
		// a payment on the test site is no real money, so it has its own kind and never counts as cash in the reports
		kind, note := "payment", "QR payment "+p.OrderID
		if p.Sandbox {
			kind, note = "test payment", "Test QR payment "+p.OrderID
		}
		if err := move(ctx, tx, p.ClientID, p.Amount, kind, note); err != nil {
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
	return s.fulfil(ctx, orderID)
}

// refusal is a purchase the wallet could not make: a pack was removed, a price is missing or went up, or the wallet is short.
type refusal struct {
	item string
	err  error
}

func (r refusal) Error() string { return r.item + ": " + r.err.Error() }
func (r refusal) Unwrap() error { return r.err }

// isRefusal reports whether a purchase was turned down, as opposed to a database failure.
func isRefusal(err error) bool {
	return errors.Is(err, ErrNotFound) || errors.Is(err, ErrNotEnoughCredit) || errors.Is(err, ErrNoPricing) ||
		errors.Is(err, ErrBillingOff) || errors.Is(err, ErrNoScreens) || errors.Is(err, ErrNoPaidScreens)
}

// fulfil buys what the paid order asked for, from the wallet, in one transaction with the order row locked. When all of it
// goes through, the order becomes done. When a purchase is refused, the whole transaction rolls back (nothing is half
// bought), and the order stays paid with a note. The money stays in the wallet. A database failure is returned, and the
// sweep tries again.
func (s *Store) fulfil(ctx context.Context, orderID string) (Payment, error) {
	var out Payment
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		p, err := scanPaymentRow(tx.QueryRowContext(ctx, paymentSelect+` WHERE order_id = ? FOR UPDATE`, orderID))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		out = p
		if p.Status != PaymentPaid {
			return nil
		}
		if _, _, err := lockClient(ctx, tx, p.ClientID); err != nil {
			return err
		}
		var spent int64
		if p.PackQty > 0 {
			cost, err := s.buyStoragePackTx(ctx, tx, p.ClientID, p.PackID, p.PackQty)
			if err != nil {
				if isRefusal(err) {
					return refusal{"storage pack", err}
				}
				return err
			}
			spent += cost
		}
		if p.Screens > 0 {
			cost, err := buyQuotaTx(ctx, tx, p.ClientID, p.Screens)
			if err != nil {
				if isRefusal(err) {
					return refusal{"screen quota", err}
				}
				return err
			}
			spent += cost
		}
		if p.Months > 0 {
			cost, err := buyMonthsTx(ctx, tx, p.ClientID, p.Months)
			if err != nil {
				if isRefusal(err) {
					return refusal{"screen months", err}
				}
				return err
			}
			spent += cost
		}
		// Prices, and which screens are off, may have changed since the client saw the price. An order never takes more from
		// the wallet than was paid for it: the money then stays there, for the client to use.
		if (p.PackQty > 0 || p.Months > 0 || p.Screens > 0) && spent > p.Amount {
			return refusal{"the price has changed since you ordered", ErrPriceChanged}
		}
		// A top-up asks for nothing: its money is already in the wallet. (So is that of an old order for screen slots,
		// which are no longer sold.)
		if _, err := tx.ExecContext(ctx, `UPDATE payments SET status = 'done', note = '' WHERE id = ?`, p.ID); err != nil {
			return err
		}
		out.Status = PaymentDone
		out.Note = ""
		return nil
	})
	var r refusal
	if errors.As(err, &r) {
		note := fmt.Sprintf("Paid. Not bought yet: %s. The money is in your wallet; we try again for a week.", r.item)
		if _, err := s.db.ExecContext(ctx, `UPDATE payments SET note = ? WHERE order_id = ? AND status = 'paid'`, note, orderID); err != nil {
			return out, err
		}
		return s.PaymentByOrder(ctx, orderID)
	}
	return out, err
}

// RetryPaidOrders tries again to buy what paid orders still wait for. Orders paid more than a week ago are left with their
// note. It keeps going after a failure, and returns the first one.
func (s *Store) RetryPaidOrders(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT order_id FROM payments WHERE status = 'paid' AND paid_at > DATE_SUB(NOW(3), INTERVAL 7 DAY) ORDER BY paid_at, id LIMIT 50`)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	var first error
	for _, id := range ids {
		if _, err := s.fulfil(ctx, id); err != nil && first == nil {
			first = err
		}
	}
	return first
}

const paymentSelect = `SELECT id, client_id, order_id, amount, COALESCE(pack_id, 0), pack_qty, months, screens, sandbox, status, COALESCE(qr_string, ''), provider_ref, note, created_at, checked_at FROM payments`

// rowScanner is a *sql.Row or a *sql.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanPaymentRow(sc rowScanner) (Payment, error) {
	var p Payment
	var checked sql.NullTime
	err := sc.Scan(&p.ID, &p.ClientID, &p.OrderID, &p.Amount, &p.PackID, &p.PackQty, &p.Months, &p.Screens, &p.Sandbox, &p.Status, &p.QRString, &p.ProviderRef, &p.Note, &p.CreatedAt, &checked)
	if checked.Valid {
		p.CheckedAt = checked.Time
	}
	return p, err
}

func scanPayment(row *sql.Row) (Payment, error) {
	p, err := scanPaymentRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}
