package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Free screens per client. The default free screens come from the Quotas setting and apply to every client. The
// developer can add a bonus for one client on top of the default (clients.free_screens; NULL or 0 means no bonus).
//
//	free screens = default free screens + bonus
//
// The free screens are the client's oldest screens (lowest ids), up to that number. They stay on and are never charged.
// Every other screen is paid for by the month and is on while its paid month runs. A screen that stops being free gets
// one grace month (grace_until) at no charge, then it is off until the client buys a month. A screen that becomes free
// gives back its unused paid time to the wallet. There is no limit on how many screens a client may have.

// monthSeconds is the length a paid month is priced by when a screen gives back unused paid time. It is the longest
// calendar month (31 days). A screen gives back at most what its paid time was worth, so no refund is larger than the
// price of the time left.
const monthSeconds = 31 * 24 * 60 * 60

// screenParts are the two parts of a client's free number.
type screenParts struct {
	Default int // default free screens, from the Quotas setting
	Bonus   int // free screens the developer added for this client; 0 when none
}

func (p screenParts) free() int { return p.Default + p.Bonus }

// queryer is a database or a transaction that can list rows.
type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// dbQuerier is a database or a transaction: it can read one row and list rows.
type dbQuerier interface {
	rowQuerier
	queryer
}

// screenPartsIn reads the parts of one client's free number. q is the database or a transaction.
func screenPartsIn(ctx context.Context, q rowQuerier, clientID int64) (screenParts, error) {
	var p screenParts
	err := q.QueryRowContext(ctx, `SELECT
		COALESCE((SELECT free_screens FROM signup_settings WHERE id = 1), ?),
		COALESCE(c.free_screens, 0)
		FROM clients c WHERE c.id = ?`, defaultFreeScreens, clientID).Scan(&p.Default, &p.Bonus)
	return p, err
}

// freeCond is the SQL test for a free screen. The screen table is named by alias (or by its own name, screens): the
// screen is free when fewer older screens of the same client exist than the client's free number. Use it in a SELECT
// only. An UPDATE or DELETE on screens cannot read screens in a subquery, so those use the Go helpers instead. Both use
// the same rule: the free screens are the oldest ones.
func freeCond(alias string) string {
	return fmt.Sprintf(`((SELECT COUNT(*) FROM screens o WHERE o.client_id = %[1]s.client_id AND o.id < %[1]s.id) < COALESCE((SELECT free_screens FROM signup_settings WHERE id = 1), %[2]d) + COALESCE((SELECT free_screens FROM clients WHERE id = %[1]s.client_id), 0))`, alias, defaultFreeScreens)
}

// screenIDs returns the ids of the client's screens, oldest first.
func screenIDs(ctx context.Context, q queryer, clientID int64) ([]int64, error) {
	rows, err := q.QueryContext(ctx, `SELECT id FROM screens WHERE client_id = ? ORDER BY id`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// splitFree cuts oldest-first screen ids into the free ones (the first free of them) and the billable rest.
func splitFree(ids []int64, free int) (freeIDs, billable []int64) {
	if free < 0 {
		free = 0
	}
	if free >= len(ids) {
		return ids, nil
	}
	return ids[:free], ids[free:]
}

// billableIDs returns the ids of the client's screens that are not free, oldest first. free is the client's free number.
func billableIDs(ctx context.Context, q queryer, clientID int64, free int) ([]int64, error) {
	ids, err := screenIDs(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	_, billable := splitFree(ids, free)
	return billable, nil
}

// freeState is who is free for one client at one moment: the free screen ids, and how many screens are billable.
type freeState struct {
	Free     []int64
	Billable int
}

// freeStateIn reads a client's free state. q is the database or a transaction.
func freeStateIn(ctx context.Context, q dbQuerier, clientID int64) (freeState, error) {
	parts, err := screenPartsIn(ctx, q, clientID)
	if err != nil {
		return freeState{}, err
	}
	ids, err := screenIDs(ctx, q, clientID)
	if err != nil {
		return freeState{}, err
	}
	free, billable := splitFree(ids, parts.free())
	return freeState{Free: free, Billable: len(billable)}, nil
}

// idList returns "?,?,?" and the ids as arguments, for an IN (...) list.
func idList(ids []int64) (string, []any) {
	marks := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		marks[i] = "?"
		args[i] = id
	}
	return strings.Join(marks, ","), args
}

// idsNotIn returns the ids of a that are not in b.
func idsNotIn(a, b []int64) []int64 {
	in := make(map[int64]bool, len(b))
	for _, id := range b {
		in[id] = true
	}
	var out []int64
	for _, id := range a {
		if !in[id] {
			out = append(out, id)
		}
	}
	return out
}

// settleFreeChange applies the rule when screens change between free and billable. A screen that became free gets back
// the unused part of its paid month: the tier price of the billable count before the change, pro rata by the second over
// a month of monthSeconds, paid to the wallet. Its paid month and grace end. A screen that stopped being free and has no
// paid month now (paid_until NULL, or already ended) stays on for one month (grace_until). Its paid_until is set to NULL,
// so the renewal sweep never charges a grace screen. A client that is not billed is left alone, because nothing was charged.
func settleFreeChange(ctx context.Context, tx *sql.Tx, clientID int64, billed bool, before, after freeState) error {
	if !billed {
		return nil
	}
	if gained := idsNotIn(after.Free, before.Free); len(gained) > 0 {
		refund, err := unusedPaidTime(ctx, tx, clientID, gained, before.Billable)
		if err != nil {
			return err
		}
		marks, args := idList(gained)
		if _, err := tx.ExecContext(ctx, `UPDATE screens SET paid_until = NULL, grace_until = NULL WHERE client_id = ? AND id IN (`+marks+`)`, append([]any{clientID}, args...)...); err != nil {
			return err
		}
		if refund > 0 {
			if err := move(ctx, tx, clientID, refund, "refund", fmt.Sprintf("unused paid time on %d screens that are free now", len(gained))); err != nil {
				return err
			}
		}
	}
	if lost := idsNotIn(before.Free, after.Free); len(lost) > 0 {
		marks, args := idList(lost)
		if _, err := tx.ExecContext(ctx, `UPDATE screens SET paid_until = NULL, grace_until = DATE_ADD(NOW(3), INTERVAL 1 MONTH) WHERE client_id = ? AND id IN (`+marks+`) AND (paid_until IS NULL OR paid_until <= NOW(3))`, append([]any{clientID}, args...)...); err != nil {
			return err
		}
	}
	return nil
}

// unusedPaidTime is what the given screens get back for the paid time they no longer need, in rupiah.
// billable is the billable count the screens were priced at. No price set means nothing was charged, so nothing comes back.
func unusedPaidTime(ctx context.Context, tx *sql.Tx, clientID int64, ids []int64, billable int) (int64, error) {
	price, err := tierFor(ctx, tx, billable)
	if errors.Is(err, ErrNoPricing) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	marks, args := idList(ids)
	rows, err := tx.QueryContext(ctx, `SELECT GREATEST(TIMESTAMPDIFF(SECOND, NOW(3), paid_until), 0) FROM screens WHERE client_id = ? AND id IN (`+marks+`) AND paid_until > NOW(3)`, append([]any{clientID}, args...)...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var total int64
	for rows.Next() {
		var secs int64
		if err := rows.Scan(&secs); err != nil {
			return 0, err
		}
		total += price * secs / monthSeconds
	}
	return total, rows.Err()
}

// SetClientFree sets the developer's bonus for one client: free screens and free storage in MB, both added on top of the
// defaults. Zero means no bonus. The client row is locked first, so a purchase or a renewal cannot run in between. Screens
// whose free status changes are settled in the same transaction (see settleFreeChange).
func (s *Store) SetClientFree(ctx context.Context, clientID int64, screens, storageMB int) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		billed, _, err := lockClient(ctx, tx, clientID)
		if err != nil {
			return err
		}
		before, err := freeStateIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE clients SET free_screens = ?, free_storage_mb = ? WHERE id = ?`, screens, storageMB, clientID); err != nil {
			return err
		}
		after, err := freeStateIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		return settleFreeChange(ctx, tx, clientID, billed, before, after)
	})
}

// SaveFreeScreens replaces the default free screens for every client. Each client's free screens change with it, so the
// same settle rule applies to every client. All clients are locked in one transaction, so nothing runs between the two reads.
func (s *Store) SaveFreeScreens(ctx context.Context, n int) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		type client struct {
			id     int64
			billed bool
		}
		rows, err := tx.QueryContext(ctx, `SELECT id, billed FROM clients ORDER BY id FOR UPDATE`)
		if err != nil {
			return err
		}
		var clients []client
		for rows.Next() {
			var c client
			if err := rows.Scan(&c.id, &c.billed); err != nil {
				rows.Close()
				return err
			}
			clients = append(clients, c)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		before := make(map[int64]freeState, len(clients))
		for _, c := range clients {
			st, err := freeStateIn(ctx, tx, c.id)
			if err != nil {
				return err
			}
			before[c.id] = st
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO signup_settings (id, free_screens) VALUES (1, ?) ON DUPLICATE KEY UPDATE free_screens = VALUES(free_screens)`, n); err != nil {
			return err
		}
		for _, c := range clients {
			after, err := freeStateIn(ctx, tx, c.id)
			if err != nil {
				return err
			}
			if err := settleFreeChange(ctx, tx, c.id, c.billed, before[c.id], after); err != nil {
				return err
			}
		}
		return nil
	})
}
