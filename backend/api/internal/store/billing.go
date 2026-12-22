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
	Billed        bool       `json:"billed"`
	Balance       int64      `json:"balance"` // rupiah
	Screens       int        `json:"screens"`
	Off           int        `json:"off"`             // screens with no paid month left (only counts when billed)
	PricePerMonth int64      `json:"price_per_month"` // per screen, for the client's screen count; 0 when no price applies
	NextEnd       *time.Time `json:"next_end"`        // earliest paid-until date among paid screens; nil when none
	ScreenCap     int        `json:"screen_cap"`      // most screens the client may have now: free screens plus extra
	ExtraScreens  int        `json:"extra_screens"`   // bought extra screens while their month lasts; 0 when none
	ExtraUntil    *time.Time `json:"extra_until"`     // when the extra screens run out; nil when none
	// free numbers: what this client gets for free now. Own is what the developer set for this client (nil when the global
	// number applies); Default is the global number.
	FreeScreens          int  `json:"free_screens"`
	FreeScreensOwn       *int `json:"free_screens_own"`
	DefaultFreeScreens   int  `json:"default_free_screens"`
	FreeStorageMB        int  `json:"free_storage_mb"`
	FreeStorageMBOwn     *int `json:"free_storage_mb_own"`
	DefaultFreeStorageMB int  `json:"default_free_storage_mb"`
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

// Charge is one renewal due within 30 days. The wallet pays it when it comes due, with the same price as the renewal.
type Charge struct {
	Kind   string    `json:"kind"`   // "screens", "extra_screens" or "storage"
	Amount int64     `json:"amount"` // rupiah
	Date   time.Time `json:"date"`   // when it comes due
}

// rowQuerier is a database or a transaction.
type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// tierFor returns the price per screen per month for a client with n screens.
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

// AddCredit puts rupiah in a client's wallet. The developer does this for now.
func (s *Store) AddCredit(ctx context.Context, clientID, amount int64, note string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		return move(ctx, tx, clientID, amount, "credit", note)
	})
}

// BillingFor reads a client's wallet and paid months.
func (s *Store) BillingFor(ctx context.Context, clientID int64) (Billing, error) {
	var b Billing
	var next sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT c.billed, c.balance,
		(SELECT COUNT(*) FROM screens s WHERE s.client_id = c.id),
		(SELECT COUNT(*) FROM screens s WHERE s.client_id = c.id AND (s.paid_until IS NULL OR s.paid_until <= NOW(3))),
		(SELECT MIN(s.paid_until) FROM screens s WHERE s.client_id = c.id AND s.paid_until > NOW(3))
		FROM clients c WHERE c.id = ?`, clientID).Scan(&b.Billed, &b.Balance, &b.Screens, &b.Off, &next)
	if err != nil {
		return b, err
	}
	if next.Valid {
		b.NextEnd = &next.Time
	}
	if b.Screens > 0 {
		price, err := tierFor(ctx, s.db, b.Screens)
		if err != nil && !errors.Is(err, ErrNoPricing) {
			return b, err
		}
		b.PricePerMonth = price
	}
	free, err := clientFreeScreens(ctx, s.db, clientID)
	if err != nil {
		return b, err
	}
	b.FreeScreens = free
	if b.FreeScreensOwn, b.FreeStorageMBOwn, err = ownFree(ctx, s.db, clientID); err != nil {
		return b, err
	}
	if b.DefaultFreeScreens, err = freeScreens(ctx, s.db); err != nil {
		return b, err
	}
	if b.DefaultFreeStorageMB, _, err = s.GetStorageAllowance(ctx); err != nil {
		return b, err
	}
	var until sql.NullTime
	if err := s.db.QueryRowContext(ctx, `SELECT CASE WHEN screen_quota_until > NOW(3) THEN screen_quota ELSE 0 END, CASE WHEN screen_quota_until > NOW(3) THEN screen_quota_until END FROM clients WHERE id = ?`, clientID).Scan(&b.ExtraScreens, &until); err != nil {
		return b, err
	}
	b.ScreenCap = free + b.ExtraScreens
	if until.Valid {
		b.ExtraUntil = &until.Time
	}
	storage, err := s.StorageQuotaOf(ctx, clientID)
	if err != nil {
		return b, err
	}
	b.StorageUsedBytes, b.StorageLimitBytes, b.StorageExtraMB, b.StorageUntil = storage.UsedBytes, storage.LimitBytes, storage.ExtraMB, storage.Until
	b.FreeStorageMB = storage.FreeMB
	b.StoragePacks, err = s.ListStoragePacks(ctx)
	if err != nil {
		return b, err
	}
	b.Upcoming, err = s.upcomingCharges(ctx, clientID, b.Billed, free)
	if err != nil {
		return b, err
	}
	for _, c := range b.Upcoming {
		b.UpcomingTotal += c.Amount
	}
	return b, nil
}

// upcomingCharges lists the renewals that fall due in the next 30 days, priced the way the renewal prices them.
// Screens are charged only for a billed client, as renewClient does. Extra screens and storage packs are charged as their renewals do.
func (s *Store) upcomingCharges(ctx context.Context, clientID int64, billed bool, free int) ([]Charge, error) {
	out := []Charge{}
	if billed {
		var total, due int
		var first sql.NullTime
		err := s.db.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM screens WHERE client_id = ?), COUNT(*), MIN(paid_until)
			FROM screens WHERE client_id = ? AND paid_until > NOW(3) AND paid_until <= DATE_ADD(NOW(3), INTERVAL 30 DAY)`, clientID, clientID).Scan(&total, &due, &first)
		if err != nil {
			return nil, err
		}
		if due > 0 {
			price, err := tierFor(ctx, s.db, total)
			switch {
			case errors.Is(err, ErrNoPricing): // no price set: the renewal charges nothing
			case err != nil:
				return nil, err
			default:
				out = append(out, Charge{Kind: "screens", Amount: price * int64(due), Date: first.Time})
			}
		}
	}

	var extra int
	var extraUntil sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT screen_quota, screen_quota_until FROM clients WHERE id = ? AND screen_quota > 0 AND screen_quota_until > NOW(3) AND screen_quota_until <= DATE_ADD(NOW(3), INTERVAL 30 DAY)`, clientID).Scan(&extra, &extraUntil)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return nil, err
	default:
		price, err := tierFor(ctx, s.db, free+extra)
		switch {
		case errors.Is(err, ErrNoPricing): // the renewal lets the extra screens go instead
		case err != nil:
			return nil, err
		default:
			out = append(out, Charge{Kind: "extra_screens", Amount: price * int64(extra), Date: extraUntil.Time})
		}
	}

	var cost int64
	var storageUntil sql.NullTime
	err = s.db.QueryRowContext(ctx, `SELECT storage_quota_cost, storage_quota_until FROM clients WHERE id = ? AND storage_quota_mb > 0 AND storage_quota_until > NOW(3) AND storage_quota_until <= DATE_ADD(NOW(3), INTERVAL 30 DAY)`, clientID).Scan(&cost, &storageUntil)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return nil, err
	default:
		out = append(out, Charge{Kind: "storage", Amount: cost, Date: storageUntil.Time})
	}
	return out, nil
}

// Buy gives every screen of the client `months` more months, paid from the wallet. It returns the cost in rupiah.
func (s *Store) Buy(ctx context.Context, clientID int64, months int) (int64, error) {
	var cost int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		billed, balance, err := lockClient(ctx, tx, clientID)
		if err != nil {
			return err
		}
		if !billed {
			return ErrBillingOff
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE client_id = ?`, clientID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return ErrNoScreens
		}
		price, err := tierFor(ctx, tx, n)
		if err != nil {
			return err
		}
		cost = price * int64(n) * int64(months)
		if balance < cost {
			return ErrNotEnoughCredit
		}
		if err := move(ctx, tx, clientID, -cost, "purchase", fmt.Sprintf("%d screens for %d months", n, months)); err != nil {
			return err
		}
		// a month is added to the later of now and the screen's current paid-until date
		_, err = tx.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_ADD(IF(paid_until IS NULL OR paid_until <= NOW(3), NOW(3), paid_until), INTERVAL ? MONTH) WHERE client_id = ?`, months, clientID)
		return err
	})
	return cost, err
}

// RenewDue charges one month to the screens of each billed client whose paid month has run out, when the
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
	quotas, err := s.renewScreenQuotas(ctx)
	if err != nil {
		return renewed, err
	}
	packs, err := s.renewStorageQuotas(ctx)
	if err != nil {
		return renewed + quotas, err
	}
	return renewed + quotas + packs, nil
}

func (s *Store) renewClient(ctx context.Context, clientID int64) (bool, error) {
	done := false
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		billed, balance, err := lockClient(ctx, tx, clientID)
		if err != nil || !billed {
			return err
		}
		var ended, n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE client_id = ? AND paid_until IS NOT NULL AND paid_until <= NOW(3)`, clientID).Scan(&ended); err != nil {
			return err
		}
		if ended == 0 {
			return nil
		}
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE client_id = ?`, clientID).Scan(&n); err != nil {
			return err
		}
		price, err := tierFor(ctx, tx, n)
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
		_, err = tx.ExecContext(ctx, `UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 1 MONTH) WHERE client_id = ? AND paid_until IS NOT NULL AND paid_until <= NOW(3)`, clientID)
		done = err == nil
		return err
	})
	return done, err
}
