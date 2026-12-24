package store

import (
	"context"
	"fmt"
)

// The low balance email: sent when the wallet cannot pay what falls due in the next lowBalanceDays days, and at most
// once in lowBalanceEvery days. So each charge is announced 1 to 4 days ahead, and a client who still has not topped up
// gets one more email on the last day.
const (
	lowBalanceDays  = 4
	lowBalanceEvery = 3
)

// LowBalance is a client whose wallet is too small for the charges that come due soon.
type LowBalance struct {
	ClientID int64
	TimeZone string
	Balance  int64
	Total    int64    // rupiah, the sum of Charges
	Charges  []Charge // in the next lowBalanceDays days
	Emails   []string // the owners with a confirmed email
}

// LowBalances lists the active clients to email now.
func (s *Store) LowBalances(ctx context.Context) ([]LowBalance, error) {
	soon := fmt.Sprintf(`> NOW(3) AND %%s <= DATE_ADD(NOW(3), INTERVAL %d DAY)`, lowBalanceDays)
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.time_zone, c.balance, c.billed FROM clients c WHERE c.active = 1
		AND (c.low_balance_mail_at IS NULL OR c.low_balance_mail_at <= DATE_SUB(NOW(3), INTERVAL ? DAY))
		AND ((c.billed = 1 AND EXISTS (SELECT 1 FROM screens s WHERE s.client_id = c.id AND s.paid_until `+fmt.Sprintf(soon, "s.paid_until")+`))
			OR (c.storage_quota_mb > 0 AND c.storage_quota_until `+fmt.Sprintf(soon, "c.storage_quota_until")+`))
		ORDER BY c.id`, lowBalanceEvery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type candidate struct {
		LowBalance
		billed bool
	}
	var found []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.ClientID, &c.TimeZone, &c.Balance, &c.billed); err != nil {
			return nil, err
		}
		found = append(found, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []LowBalance
	for _, c := range found {
		parts, err := screenPartsIn(ctx, s.db, c.ClientID)
		if err != nil {
			return nil, err
		}
		if c.Charges, err = s.upcomingCharges(ctx, c.ClientID, c.billed, parts.free(), lowBalanceDays); err != nil {
			return nil, err
		}
		for _, charge := range c.Charges {
			c.Total += charge.Amount
		}
		if c.Total <= c.Balance {
			continue
		}
		if c.Emails, err = s.ownerEmails(ctx, c.ClientID); err != nil {
			return nil, err
		}
		if len(c.Emails) > 0 {
			out = append(out, c.LowBalance)
		}
	}
	return out, nil
}

func (s *Store) ownerEmails(ctx context.Context, clientID int64) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT email FROM users WHERE client_id = ? AND client_role = 'owner' AND email_verified = 1 ORDER BY id`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, err
		}
		out = append(out, email)
	}
	return out, rows.Err()
}

// LowBalanceMailed records that the client was emailed now.
func (s *Store) LowBalanceMailed(ctx context.Context, clientID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE clients SET low_balance_mail_at = NOW(3) WHERE id = ?`, clientID)
	return err
}
