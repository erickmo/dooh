package store

import (
	"context"
	"database/sql"
	"fmt"
)

// Free numbers per client. The developer can give one client its own free screens and free storage. NULL means the
// global numbers from the Quotas and Storage settings apply. The paid part (extra screens and storage packs bought for
// a month) always adds on top. A save may not take the screen cap below the screens that have a paid month now.

// FreeBelowPaidError means the free screens would leave the client with fewer screens than it has paid for. Paid is that count.
type FreeBelowPaidError struct{ Paid int }

func (e FreeBelowPaidError) Error() string {
	return fmt.Sprintf("free screens below the %d paid screens", e.Paid)
}

// clientFreeScreens reads how many free screens one client has: its own number when set, else the global one.
func clientFreeScreens(ctx context.Context, q rowQuerier, clientID int64) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COALESCE(c.free_screens, (SELECT free_screens FROM signup_settings WHERE id = 1), ?)
		FROM clients c WHERE c.id = ?`, defaultFreeScreens, clientID).Scan(&n)
	return n, err
}

// clientFreeStorageMB reads how much free storage one client has, in MB: its own number when set, else the global one.
func clientFreeStorageMB(ctx context.Context, q rowQuerier, clientID int64) (int, error) {
	var mb int
	err := q.QueryRowContext(ctx, `SELECT COALESCE(c.free_storage_mb, (SELECT free_storage_mb FROM signup_settings WHERE id = 1), ?)
		FROM clients c WHERE c.id = ?`, defaultFreeStorageMB, clientID).Scan(&mb)
	return mb, err
}

// ownFree reads the numbers the developer set for one client. A nil value means the global number applies.
func ownFree(ctx context.Context, q rowQuerier, clientID int64) (screens, storageMB *int, err error) {
	var s, mb sql.NullInt64
	if err := q.QueryRowContext(ctx, `SELECT free_screens, free_storage_mb FROM clients WHERE id = ?`, clientID).Scan(&s, &mb); err != nil {
		return nil, nil, err
	}
	return intPtr(s), intPtr(mb), nil
}

func intPtr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}

func nullInt(p *int) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*p), Valid: true}
}

// SetClientFree sets one client's own free screens and free storage in MB. A nil value clears that number, so the
// global one applies again. The client row is locked first, so a purchase or a renewal cannot run in between.
// It returns FreeBelowPaidError when the screen cap would fall below the screens that have a paid month now.
func (s *Store) SetClientFree(ctx context.Context, clientID int64, screens, storageMB *int) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		// the free screens the client has after this save: the new number, or the global one when cleared
		eff := 0
		if screens != nil {
			eff = *screens
		} else {
			var err error
			if eff, err = freeScreens(ctx, tx); err != nil {
				return err
			}
		}
		var extra int
		if err := tx.QueryRowContext(ctx, `SELECT CASE WHEN screen_quota_until > NOW(3) THEN screen_quota ELSE 0 END FROM clients WHERE id = ?`, clientID).Scan(&extra); err != nil {
			return err
		}
		var paid int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE client_id = ? AND paid_until > NOW(3)`, clientID).Scan(&paid); err != nil {
			return err
		}
		if eff+extra < paid {
			return FreeBelowPaidError{Paid: paid}
		}
		_, err := tx.ExecContext(ctx, `UPDATE clients SET free_screens = ?, free_storage_mb = ? WHERE id = ?`, nullInt(screens), nullInt(storageMB), clientID)
		return err
	})
}
