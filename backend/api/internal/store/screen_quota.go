package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
)

// Screen quota: a client can pay for screens before it makes them. A paid place that no screen uses yet is a row in
// screens with no group (group_id NULL). It is billed, renewed and counted like any screen, so the money rules exist once.
// Without a group the row never shows as a screen: every list and the TV link join screen_groups. A new screen takes over
// such a row (AddScreen).

// quotaPlan is what buying n places does: first it pays for screens that are off, then it adds new places.
type quotaPlan struct {
	price int64   // per screen a month, at the tier for all paid screens after the purchase
	off   []int64 // screens that are off now and get paid
	add   int     // new paid places
	fill  int     // free places not in use yet: they get a row too, because the oldest rows are the free ones
}

func planQuota(ctx context.Context, q dbQuerier, clientID int64, n int) (quotaPlan, error) {
	var p quotaPlan
	parts, err := screenPartsIn(ctx, q, clientID)
	if err != nil {
		return p, err
	}
	ids, err := screenIDs(ctx, q, clientID)
	if err != nil {
		return p, err
	}
	p.fill = max(0, parts.free()-len(ids))
	_, billable := splitFree(ids, parts.free())
	if p.off, err = offScreens(ctx, q, billable); err != nil {
		return p, err
	}
	p.off = p.off[:min(n, len(p.off))]
	p.add = n - len(p.off)
	p.price, err = tierFor(ctx, q, len(billable)+p.add)
	return p, err
}

// QuoteQuota prices n places for one month at today's prices.
func (s *Store) QuoteQuota(ctx context.Context, clientID int64, n int) (Quote, error) {
	var billed bool
	if err := s.db.QueryRowContext(ctx, `SELECT billed FROM clients WHERE id = ?`, clientID).Scan(&billed); err != nil {
		return Quote{}, err
	}
	if !billed {
		return Quote{}, ErrBillingOff
	}
	p, err := planQuota(ctx, s.db, clientID, n)
	cost := p.price * int64(n)
	return Quote{Screens: n, ScreensCost: cost, Total: cost}, err
}

// BuyQuota pays for n places and packQty storage packs for one month from the wallet: all of it, or none of it. Either
// number may be 0. The renewal pays every month after it. It returns the cost in rupiah.
func (s *Store) BuyQuota(ctx context.Context, clientID int64, n int, packID int64, packQty int) (int64, error) {
	var total int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if n > 0 {
			cost, err := buyQuotaTx(ctx, tx, clientID, n)
			if err != nil {
				return err
			}
			total += cost
		}
		if packQty > 0 {
			cost, err := s.buyStoragePackTx(ctx, tx, clientID, packID, packQty)
			if err != nil {
				return err
			}
			total += cost
		}
		return nil
	})
	return total, err
}

// buyQuotaTx is BuyQuota inside a transaction that the caller runs.
func buyQuotaTx(ctx context.Context, tx *sql.Tx, clientID int64, n int) (int64, error) {
	billed, balance, err := lockClient(ctx, tx, clientID)
	if err != nil {
		return 0, err
	}
	if !billed {
		return 0, ErrBillingOff
	}
	p, err := planQuota(ctx, tx, clientID, n)
	if err != nil {
		return 0, err
	}
	cost := p.price * int64(n)
	if balance < cost {
		return 0, ErrNotEnoughCredit
	}
	targets := p.off
	for i := range p.fill + p.add {
		key := make([]byte, 16)
		rand.Read(key) // never fails: the program stops when the system has no random numbers
		st := Screen{ClientID: clientID, Template: "classic", Width: 1920, Height: 1080, SlideSeconds: 5, RefreshSeconds: 300,
			ItemsPerPage: 6, Key: hex.EncodeToString(key)}
		if err := insertScreen(ctx, tx, &st); err != nil {
			return 0, err
		}
		if i >= p.fill {
			targets = append(targets, st.ID)
		}
	}
	if err := move(ctx, tx, clientID, -cost, "purchase", fmt.Sprintf("%d screens for one month", n)); err != nil {
		return 0, err
	}
	return cost, payScreens(ctx, tx, clientID, targets, p.price, 1)
}

// AddScreen adds a screen. It takes a place of the quota that is not in use, when there is one: a free place first, then
// the one that is paid for the longest. Without one the screen is added all the same; above the free ones it stays off
// until its monthly price is paid.
func (s *Store) AddScreen(ctx context.Context, st *Screen) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, st.ClientID); err != nil {
			return err
		}
		state, err := freeStateIn(ctx, tx, st.ClientID)
		if err != nil {
			return err
		}
		unused, err := unusedPlaces(ctx, tx, st.ClientID)
		if err != nil {
			return err
		}
		if len(unused) == 0 {
			return insertScreen(ctx, tx, st)
		}
		st.ID = unused[0]
		if paid := idsNotIn(unused, state.Free); len(paid) < len(unused) {
			st.ID = idsNotIn(unused, paid)[0]
		}
		_, err = tx.ExecContext(ctx, `UPDATE screens SET name = ?, template = ?, width = ?, height = ?, group_id = ?, slide_seconds = ?, refresh_seconds = ?, items_per_page = ?, use_group_settings = ?, screen_key = ?, created_at = NOW(3) WHERE id = ?`,
			st.Name, st.Template, st.Width, st.Height, st.GroupID, st.SlideSeconds, st.RefreshSeconds, st.ItemsPerPage, st.UseGroupSettings, st.Key, st.ID)
		return err
	})
}

// unusedPlaces lists the places no screen uses yet, the ones paid for the longest first.
func unusedPlaces(ctx context.Context, tx *sql.Tx, clientID int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM screens WHERE client_id = ? AND group_id IS NULL ORDER BY paid_until DESC, id`, clientID)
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

// DropUnusedQuota removes the places no screen uses, so the wallet does not pay for them again. Like deleting a screen, it
// gives no money back for the rest of a paid month.
func (s *Store) DropUnusedQuota(ctx context.Context, clientID int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		billed, _, err := lockClient(ctx, tx, clientID)
		if err != nil {
			return err
		}
		before, err := freeStateIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM screens WHERE client_id = ? AND group_id IS NULL`, clientID); err != nil {
			return err
		}
		after, err := freeStateIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		return settleFreeChange(ctx, tx, clientID, billed, before, after)
	})
}
