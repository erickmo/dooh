package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Screen quota: a client may have the default free screens, plus its bonus, plus extra screens bought from its wallet.
// The extra screens last one month at a time (screen_quota_until). The month is charged at the price tier for the
// bought screens only, not the free ones. When the wallet cannot pay, the extra screens go away; screens already made stay.

// BuyScreenQuota adds slots more screens for one month, paid from the wallet. It returns the cost in rupiah.
// Each slot is priced at the tier for the bought screens the client will have after the purchase. The extra screens share one
// end date (screen_quota_until): while it runs, the new screens get the rest of it and the full month price is charged,
// the same rule as storage packs. When it has run out, the new month starts now.
func (s *Store) BuyScreenQuota(ctx context.Context, clientID int64, slots int) (int64, error) {
	var cost int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var err error
		cost, err = s.buyScreenQuotaTx(ctx, tx, clientID, slots)
		return err
	})
	return cost, err
}

// buyScreenQuotaTx is BuyScreenQuota inside a transaction that the caller runs.
func (s *Store) buyScreenQuotaTx(ctx context.Context, tx *sql.Tx, clientID int64, slots int) (int64, error) {
	var cost int64
	err := func() error {
		_, balance, err := lockClient(ctx, tx, clientID)
		if err != nil {
			return err
		}
		// read inside the transaction, after the lock, so it sees the current count
		var extra int
		if err := tx.QueryRowContext(ctx, `SELECT CASE WHEN screen_quota_until > NOW(3) THEN screen_quota ELSE 0 END FROM clients WHERE id = ?`, clientID).Scan(&extra); err != nil {
			return err
		}
		newExtra := extra + slots
		// the price tier follows the purchased screens only, not the free screens
		price, err := tierFor(ctx, tx, newExtra)
		if err != nil {
			return err
		}
		cost = price * int64(slots)
		if balance < cost {
			return ErrNotEnoughCredit
		}
		if err := move(ctx, tx, clientID, -cost, "screen quota", fmt.Sprintf("%d more screens for one month", slots)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE clients SET screen_quota = ?, screen_quota_until = CASE WHEN screen_quota_until > NOW(3) THEN screen_quota_until ELSE DATE_ADD(NOW(3), INTERVAL 1 MONTH) END WHERE id = ?`, newExtra, clientID)
		return err
	}()
	return cost, err
}

// SetScreenQuota sets the extra screens by hand for months months, with no charge. Zero extra clears them.
// It returns FreeBelowPaidError, and changes nothing, when the new screen cap would fall below the paid screens.
func (s *Store) SetScreenQuota(ctx context.Context, clientID int64, extra, months int) error {
	// with no month, the grant would end at once and the cap would drop without the floor check seeing it
	if extra > 0 && months < 1 {
		return fmt.Errorf("extra screens need at least one month")
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		p, err := screenPartsIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		p.Extra = extra
		if err := checkFreeFloor(ctx, tx, clientID, p); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE clients SET screen_quota = ?, screen_quota_until = IF(? = 0, NULL, DATE_ADD(NOW(3), INTERVAL ? MONTH)) WHERE id = ?`, extra, extra, months, clientID)
		return err
	})
}

// renewScreenQuotas renews the extra screens of every client whose month has run out. It returns how many renewed.
func (s *Store) renewScreenQuotas(ctx context.Context) (int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM clients WHERE screen_quota > 0 AND screen_quota_until IS NOT NULL AND screen_quota_until <= NOW(3)`)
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
		done, err := s.renewScreenQuota(ctx, id)
		if err != nil {
			return renewed, err
		}
		if done {
			renewed++
		}
	}
	return renewed, nil
}

func (s *Store) renewScreenQuota(ctx context.Context, clientID int64) (bool, error) {
	done := false
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		_, balance, err := lockClient(ctx, tx, clientID)
		if err != nil {
			return err
		}
		var extra int
		err = tx.QueryRowContext(ctx, `SELECT screen_quota FROM clients WHERE id = ? AND screen_quota > 0 AND screen_quota_until IS NOT NULL AND screen_quota_until <= NOW(3)`, clientID).Scan(&extra)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// the same tier the purchase used: the purchased screens only
		price, err := tierFor(ctx, tx, extra)
		if err != nil && !errors.Is(err, ErrNoPricing) {
			return err
		}
		cost := price * int64(extra)
		if errors.Is(err, ErrNoPricing) || balance < cost {
			// the wallet cannot pay (or no price is set): the extra screens go away
			_, err := tx.ExecContext(ctx, `UPDATE clients SET screen_quota = 0, screen_quota_until = NULL WHERE id = ?`, clientID)
			return err
		}
		if err := move(ctx, tx, clientID, -cost, "screen quota", fmt.Sprintf("%d more screens for one month", extra)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE clients SET screen_quota_until = DATE_ADD(NOW(3), INTERVAL 1 MONTH) WHERE id = ?`, clientID)
		done = err == nil
		return err
	})
	return done, err
}
