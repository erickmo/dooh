package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Billing errors. The server turns each one into a message for the person who asked.
var (
	ErrBillingOff      = errors.New("billing is off for this client")
	ErrNoScreens       = errors.New("the client has no screens")
	ErrNoPaidScreens   = errors.New("every screen is free, so there is nothing to buy")
	ErrNoPricing       = errors.New("no price covers this many screens")
	ErrNotEnoughCredit = errors.New("not enough credit in the wallet")
)

// PriceTier: from this many screens up, each screen costs PricePerMonth rupiah a month.
type PriceTier struct {
	FromScreens   int   `json:"from_screens"`
	PricePerMonth int64 `json:"price_per_month"`
}

// Billing is a client's wallet and paid months, as the client sees them.
type Billing struct {
	Billed          bool       `json:"billed"`
	Balance         int64      `json:"balance"`          // rupiah
	Screens         int        `json:"screens"`          // with the unused places of the quota
	Unused          int        `json:"unused"`           // places of the quota that no screen uses yet (see screen_quota.go)
	FreeScreens     int        `json:"free_screens"`     // the oldest screens, up to the free number: on, never charged
	BillableScreens int        `json:"billable_screens"` // screens above the free ones: each one is paid by the month
	Off             int        `json:"off"`              // billable screens with no paid month left (only counts when billed)
	PricePerMonth   int64      `json:"price_per_month"`  // per billable screen, for the billable count; 0 when no price applies
	NextEnd         *time.Time `json:"next_end"`         // earliest paid-until date among billable screens; nil when none
	// free numbers: the default every client gets (from the Quotas and Storage settings), and the bonus the developer
	// added for this client on top of it (0 when none). The free screens are the default plus the bonus.
	DefaultFreeScreens   int `json:"default_free_screens"`
	ClientFreeScreens    int `json:"client_free_screens"`
	DefaultFreeStorageMB int `json:"default_free_storage_mb"`
	ClientFreeStorageMB  int `json:"client_free_storage_mb"`
	// storage: what the client keeps now, and the most it may keep (free storage plus packs for this month), in bytes
	StorageUsedBytes  int64         `json:"storage_used_bytes"`
	StorageLimitBytes int64         `json:"storage_limit_bytes"`
	StorageExtraMB    int           `json:"storage_extra_mb"` // packs bought for this month, in MB
	StorageUntil      *time.Time    `json:"storage_until"`    // when the packs run out; nil when none
	StoragePacks      []StoragePack `json:"storage_packs"`    // packs the client may buy, set by the developer
	// renewals due in the next 30 days, taken from the wallet when they come due; UpcomingTotal is their sum (rupiah)
	Upcoming      []Charge `json:"upcoming"`
	UpcomingTotal int64    `json:"upcoming_total"`
}

// Charge is one renewal that comes due soon. The wallet pays it when it comes due, with the same price as the renewal.
type Charge struct {
	Kind   string    `json:"kind"`   // "screens" or "storage"
	Amount int64     `json:"amount"` // rupiah
	Date   time.Time `json:"date"`   // when it comes due
}

// rowQuerier is a database or a transaction.
type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// tierFor returns the price per screen per month for a client with n billable screens.
func tierFor(ctx context.Context, q rowQuerier, n int) (int64, error) {
	var price int64
	err := q.QueryRowContext(ctx, `SELECT price_per_month FROM price_tiers WHERE from_screens <= ? ORDER BY from_screens DESC LIMIT 1`, n).Scan(&price)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNoPricing
	}
	return price, err
}

// PriceTiers lists the price tiers, lowest first.
func (s *Store) PriceTiers(ctx context.Context) ([]PriceTier, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT from_screens, price_per_month FROM price_tiers ORDER BY from_screens`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PriceTier{}
	for rows.Next() {
		var t PriceTier
		if err := rows.Scan(&t.FromScreens, &t.PricePerMonth); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// SetPriceTiers replaces every price tier at once.
func (s *Store) SetPriceTiers(ctx context.Context, tiers []PriceTier) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM price_tiers`); err != nil {
			return err
		}
		for _, t := range tiers {
			if _, err := tx.ExecContext(ctx, `INSERT INTO price_tiers (from_screens, price_per_month) VALUES (?, ?)`, t.FromScreens, t.PricePerMonth); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetNewClientsBilled sets whether a new client starts billed. The app keeps it on; the tests turn it off so older tests keep free screens.
func (s *Store) SetNewClientsBilled(ctx context.Context, billed bool) error {
	v := 0
	if billed {
		v = 1
	}
	_, err := s.db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE clients ALTER COLUMN billed SET DEFAULT %d", v))
	return err
}

// SetBilled turns billing on or off for a client. Off means its screens never turn off for lack of payment.
func (s *Store) SetBilled(ctx context.Context, clientID int64, billed bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE clients SET billed = ? WHERE id = ?`, billed, clientID)
	return err
}

// lockClient locks the client's row until the transaction ends, so two wallet changes cannot overlap.
func lockClient(ctx context.Context, tx *sql.Tx, clientID int64) (billed bool, balance int64, err error) {
	err = tx.QueryRowContext(ctx, `SELECT billed, balance FROM clients WHERE id = ? FOR UPDATE`, clientID).Scan(&billed, &balance)
	return billed, balance, err
}

// move adds amount to the wallet (negative takes it out) and writes the ledger line. The caller holds the client lock.
func move(ctx context.Context, tx *sql.Tx, clientID, amount int64, kind, note string) error {
	if _, err := tx.ExecContext(ctx, `UPDATE clients SET balance = balance + ? WHERE id = ?`, amount, clientID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO wallet_entries (client_id, amount, balance_after, kind, note) VALUES (?, ?, (SELECT balance FROM clients WHERE id = ?), ?, ?)`, clientID, amount, clientID, kind, note)
	return err
}

// AddCredit puts rupiah in a client's wallet by hand. gift is credit the client did not pay for: it is kept apart, so the
// reports never count it as cash.
func (s *Store) AddCredit(ctx context.Context, clientID, amount int64, note string, gift bool) error {
	kind := "credit"
	if gift {
		kind = "gift"
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		return move(ctx, tx, clientID, amount, kind, note)
	})
}

// BillingFor reads a client's wallet and paid months.
func (s *Store) BillingFor(ctx context.Context, clientID int64) (Billing, error) {
	var b Billing
	var next sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT c.billed, c.balance,
		(SELECT COUNT(*) FROM screens s WHERE s.client_id = c.id), (SELECT COUNT(*) FROM screens s WHERE s.client_id = c.id AND s.group_id IS NULL)
		FROM clients c WHERE c.id = ?`, clientID).Scan(&b.Billed, &b.Balance, &b.Screens, &b.Unused)
	if err != nil {
		return b, err
	}
	parts, err := screenPartsIn(ctx, s.db, clientID)
	if err != nil {
		return b, err
	}
	b.DefaultFreeScreens, b.ClientFreeScreens = parts.Default, parts.Bonus
	billable, err := billableIDs(ctx, s.db, clientID, parts.free())
	if err != nil {
		return b, err
	}
	b.BillableScreens = len(billable)
	b.FreeScreens = b.Screens - b.BillableScreens
	if len(billable) > 0 {
		marks, args := idList(billable)
		price, err := tierFor(ctx, s.db, len(billable))
		if err != nil && !errors.Is(err, ErrNoPricing) {
			return b, err
		}
		b.PricePerMonth = price
		if b.Billed {
			err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE id IN (`+marks+`) AND `+screenOffSQL, args...).Scan(&b.Off)
			if err != nil {
				return b, err
			}
		}
		err = s.db.QueryRowContext(ctx, `SELECT MIN(paid_until) FROM screens WHERE id IN (`+marks+`) AND paid_until > NOW(3)`, args...).Scan(&next)
		if err != nil {
			return b, err
		}
		if next.Valid {
			b.NextEnd = &next.Time
		}
	}
	storage, err := s.StorageQuotaOf(ctx, clientID)
	if err != nil {
		return b, err
	}
	b.StorageUsedBytes, b.StorageLimitBytes, b.StorageExtraMB, b.StorageUntil = storage.UsedBytes, storage.LimitBytes, storage.ExtraMB, storage.Until
	b.DefaultFreeStorageMB, b.ClientFreeStorageMB = storage.DefaultMB, storage.BonusMB
	b.StoragePacks, err = s.ListStoragePacks(ctx)
	if err != nil {
		return b, err
	}
	b.Upcoming, err = s.upcomingCharges(ctx, clientID, b.Billed, parts.free(), 30)
	if err != nil {
		return b, err
	}
	for _, c := range b.Upcoming {
		b.UpcomingTotal += c.Amount
	}
	return b, nil
}

// upcomingCharges lists the renewals that fall due in the next `days` days, priced the way the renewal prices them.
// Screens are charged only for a billed client and only for billable screens, as renewClient does. Storage packs are
// charged as their renewals do.
func (s *Store) upcomingCharges(ctx context.Context, clientID int64, billed bool, free, days int) ([]Charge, error) {
	out := []Charge{}
	if billed {
		billable, err := billableIDs(ctx, s.db, clientID, free)
		if err != nil {
			return nil, err
		}
		if len(billable) > 0 {
			marks, args := idList(billable)
			var due int
			var first sql.NullTime
			err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), MIN(paid_until) FROM screens WHERE id IN (`+marks+`) AND paid_until > NOW(3) AND paid_until <= DATE_ADD(NOW(3), INTERVAL ? DAY)`, append(args, days)...).Scan(&due, &first)
			if err != nil {
				return nil, err
			}
			if due > 0 {
				price, err := tierFor(ctx, s.db, len(billable))
				switch {
				case errors.Is(err, ErrNoPricing): // no price set: the renewal charges nothing
				case err != nil:
					return nil, err
				default:
					out = append(out, Charge{Kind: "screens", Amount: price * int64(due), Date: first.Time})
				}
			}
		}
	}

	var cost int64
	var storageUntil sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT storage_quota_cost, storage_quota_until FROM clients WHERE id = ? AND storage_quota_mb > 0 AND storage_quota_until > NOW(3) AND storage_quota_until <= DATE_ADD(NOW(3), INTERVAL ? DAY)`, clientID, days).Scan(&cost, &storageUntil)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return nil, err
	default:
		out = append(out, Charge{Kind: "storage", Amount: cost, Date: storageUntil.Time})
	}
	return out, nil
}

// screenOffSQL is true for a billable screen that has no paid month and no grace left.
const screenOffSQL = `(paid_until IS NULL OR paid_until <= NOW(3)) AND (grace_until IS NULL OR grace_until <= NOW(3))`

// buyTargets picks the screens a purchase of months is for: the ones that are off, when there are any, so a client who
// adds one screen pays for that one only. When every screen is on, the months are added to all of them.
func buyTargets(ctx context.Context, tx *sql.Tx, billable []int64) ([]int64, error) {
	off, err := offScreens(ctx, tx, billable)
	if err != nil || len(off) == 0 {
		return billable, err
	}
	return off, nil
}

// offScreens picks the billable screens that are off, the ones in use before the unused places of the quota.
func offScreens(ctx context.Context, q queryer, billable []int64) ([]int64, error) {
	if len(billable) == 0 {
		return nil, nil
	}
	marks, args := idList(billable)
	rows, err := q.QueryContext(ctx, `SELECT id FROM screens WHERE id IN (`+marks+`) AND `+screenOffSQL+` ORDER BY group_id IS NULL, id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var off []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		off = append(off, id)
	}
	return off, rows.Err()
}

// Buy gives `months` more months, paid from the wallet, to the billable screens (the ones above the free ones) that
// buyTargets picks. Free screens are never charged. It returns the cost in rupiah.
func (s *Store) Buy(ctx context.Context, clientID int64, months int) (int64, error) {
	var cost int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var err error
		cost, err = buyMonthsTx(ctx, tx, clientID, months)
		return err
	})
	return cost, err
}

// buyMonthsTx is Buy inside a transaction that the caller runs.
func buyMonthsTx(ctx context.Context, tx *sql.Tx, clientID int64, months int) (int64, error) {
	billed, balance, err := lockClient(ctx, tx, clientID)
	if err != nil {
		return 0, err
	}
	if !billed {
		return 0, ErrBillingOff
	}
	var total int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE client_id = ?`, clientID).Scan(&total); err != nil {
		return 0, err
	}
	if total == 0 {
		return 0, ErrNoScreens
	}
	parts, err := screenPartsIn(ctx, tx, clientID)
	if err != nil {
		return 0, err
	}
	billable, err := billableIDs(ctx, tx, clientID, parts.free())
	if err != nil {
		return 0, err
	}
	n := len(billable)
	if n == 0 {
		return 0, ErrNoPaidScreens
	}
	price, err := tierFor(ctx, tx, n)
	if err != nil {
		return 0, err
	}
	targets, err := buyTargets(ctx, tx, billable)
	if err != nil {
		return 0, err
	}
	cost := price * int64(len(targets)) * int64(months)
	if balance < cost {
		return 0, ErrNotEnoughCredit
	}
	if err := move(ctx, tx, clientID, -cost, "purchase", fmt.Sprintf("%d screens for %d months", len(targets), months)); err != nil {
		return 0, err
	}
	return cost, payScreens(ctx, tx, clientID, targets, price, months)
}

// payScreens gives screens `months` more months at price each. The caller has taken the money and holds the client lock.
func payScreens(ctx context.Context, tx *sql.Tx, clientID int64, targets []int64, price int64, months int) error {
	// a month is added to the later of now and the screen's current paid-until date. paid_amount is the new money plus the
	// unused part of the old, counted from now, so a refund gives back what was really paid. It is set first, because
	// MariaDB sets columns left to right and the unused part needs the old dates.
	marks, ids := idList(targets)
	args := append([]any{price * int64(months), price, months}, ids...)
	args = append(args, clientID)
	_, err := tx.ExecContext(ctx, `UPDATE screens SET paid_amount = ? + `+unusedPaidSQL+`, paid_from = NOW(3), paid_until = DATE_ADD(IF(paid_until IS NULL OR paid_until <= NOW(3), NOW(3), paid_until), INTERVAL ? MONTH) WHERE id IN (`+marks+`) AND client_id = ?`, args...)
	return err
}

// RenewDue charges one month to the billable screens of each billed client whose paid month has run out, when the
// wallet covers all of them. Screens that cannot be paid for stay off, because their paid-until date has passed.
// It returns how many clients were renewed.
func (s *Store) RenewDue(ctx context.Context) (int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT s.client_id FROM screens s JOIN clients c ON c.id = s.client_id WHERE c.billed = 1 AND s.paid_until IS NOT NULL AND s.paid_until <= NOW(3)`)
	if err != nil {
		return 0, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	renewed := 0
	for _, id := range ids {
		done, err := s.renewClient(ctx, id)
		if err != nil {
			return renewed, err
		}
		if done {
			renewed++
		}
	}
	packs, err := s.renewStorageQuotas(ctx)
	if err != nil {
		return renewed, err
	}
	return renewed + packs, nil
}

func (s *Store) renewClient(ctx context.Context, clientID int64) (bool, error) {
	done := false
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		billed, balance, err := lockClient(ctx, tx, clientID)
		if err != nil || !billed {
			return err
		}
		parts, err := screenPartsIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		billable, err := billableIDs(ctx, tx, clientID, parts.free())
		if err != nil || len(billable) == 0 {
			return err
		}
		marks, ids := idList(billable)
		var ended int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE client_id = ? AND id IN (`+marks+`) AND paid_until IS NOT NULL AND paid_until <= NOW(3)`, append([]any{clientID}, ids...)...).Scan(&ended); err != nil {
			return err
		}
		if ended == 0 {
			return nil
		}
		price, err := tierFor(ctx, tx, len(billable))
		if errors.Is(err, ErrNoPricing) {
			return nil
		}
		if err != nil {
			return err
		}
		cost := price * int64(ended)
		if balance < cost {
			return nil
		}
		if err := move(ctx, tx, clientID, -cost, "renewal", fmt.Sprintf("%d screens for one month", ended)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE screens SET paid_amount = ?, paid_from = NOW(3), paid_until = DATE_ADD(NOW(3), INTERVAL 1 MONTH) WHERE client_id = ? AND id IN (`+marks+`) AND paid_until IS NOT NULL AND paid_until <= NOW(3)`, append([]any{price, clientID}, ids...)...)
		done = err == nil
		return err
	})
	return done, err
}
