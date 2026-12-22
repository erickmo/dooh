package store

import (
	"context"
	"database/sql"
	"fmt"
)

// Free numbers per client. The default free screens and free storage come from the Quotas and Storage settings and apply
// to every client. The developer can add a bonus for one client on top of the default (clients.free_screens and
// clients.free_storage_mb; NULL or 0 means no bonus). Screens and storage bought for the month add on top of both.
//
//	screen cap        = default free screens + bonus screens + extra screens bought
//	storage limit, MB = default free storage + bonus storage + storage packs bought
//
// A save may not make the screen cap smaller than the screens that have a paid month now. The bonus is never negative,
// so the storage total can never go below the packs bought.

// FreeBelowPaidError means the screen cap would fall below the screens this client has paid for. Paid is that count.
type FreeBelowPaidError struct{ Paid int }

func (e FreeBelowPaidError) Error() string {
	return fmt.Sprintf("screen cap below the %d paid screens", e.Paid)
}

// screenParts are the three parts of a client's screen cap.
type screenParts struct {
	Default int // default free screens, from the Quotas setting
	Bonus   int // free screens the developer added for this client; 0 when none
	Extra   int // extra screens bought, while their month lasts; 0 when none
}

func (p screenParts) cap() int { return p.Default + p.Bonus + p.Extra }

// screenPartsIn reads the parts of one client's screen cap. q is the database or a transaction.
func screenPartsIn(ctx context.Context, q rowQuerier, clientID int64) (screenParts, error) {
	var p screenParts
	err := q.QueryRowContext(ctx, `SELECT
		COALESCE((SELECT free_screens FROM signup_settings WHERE id = 1), ?),
		COALESCE(c.free_screens, 0),
		CASE WHEN c.screen_quota_until > NOW(3) THEN c.screen_quota ELSE 0 END
		FROM clients c WHERE c.id = ?`, defaultFreeScreens, clientID).Scan(&p.Default, &p.Bonus, &p.Extra)
	return p, err
}

// paidScreensIn counts the screens of one client that have a paid month now.
func paidScreensIn(ctx context.Context, q rowQuerier, clientID int64) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE client_id = ? AND paid_until > NOW(3)`, clientID).Scan(&n)
	return n, err
}

// checkFreeFloor refuses with FreeBelowPaidError when the screen cap made of p would fall below the paid screens.
// The caller holds the client lock, so nothing can change between this check and its write.
func checkFreeFloor(ctx context.Context, q rowQuerier, clientID int64, p screenParts) error {
	paid, err := paidScreensIn(ctx, q, clientID)
	if err != nil {
		return err
	}
	if p.cap() < paid {
		return FreeBelowPaidError{Paid: paid}
	}
	return nil
}

// SetClientFree sets the developer's bonus for one client: free screens and free storage in MB, both added on top of the
// defaults. Zero means no bonus. The client row is locked first, so a purchase or a renewal cannot run in between.
// It returns FreeBelowPaidError, and changes nothing, when the new screen cap would fall below the paid screens.
func (s *Store) SetClientFree(ctx context.Context, clientID int64, screens, storageMB int) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		p, err := screenPartsIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		p.Bonus = screens
		if err := checkFreeFloor(ctx, tx, clientID, p); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE clients SET free_screens = ?, free_storage_mb = ? WHERE id = ?`, screens, storageMB, clientID)
		return err
	})
}
