package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// TV codes. A screen's link holds a 32 character key, which is hard to type with a TV remote. A TV code is six
// digits that stand in for the link while a person sets up a TV: the dashboard makes one for a screen, the TV's
// browser opens /tv and sends it, and the answer is the screen's key.
// A code lasts tvCodeMinutes and works once. A screen has at most one live code.

// TVCodeMinutes is how long a TV code can be used.
const TVCodeMinutes = 15

// tvCodeTries is how many candidates NewTVCode tries before it gives up. With a million codes and a handful live
// at a time, one try is nearly always enough.
const tvCodeTries = 8

// ErrTVCodeBusy means every candidate code was already in use by another screen.
var ErrTVCodeBusy = errors.New("no free tv code")

// NewTVCode makes the one live code of a client's screen, and returns it with the time it runs out. An older code
// of the screen stops working. next gives a candidate code; a candidate another screen is using is skipped.
// ErrNotFound when the client has no such screen.
func (s *Store) NewTVCode(ctx context.Context, clientID, screenID int64, next func() (string, error)) (string, time.Time, error) {
	var code string
	var until time.Time
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var id int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM screens WHERE id = ? AND client_id = ?`, screenID, clientID).Scan(&id); err != nil {
			return notFound(err)
		}
		// the screen's old code goes, and so does every code that has run out
		if _, err := tx.ExecContext(ctx, `DELETE FROM tv_codes WHERE screen_id = ? OR expires_at <= NOW(3)`, screenID); err != nil {
			return err
		}
		for try := 0; try < tvCodeTries; try++ {
			candidate, err := next()
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx,
				`INSERT INTO tv_codes (code, screen_id, expires_at) VALUES (?, ?, DATE_ADD(NOW(3), INTERVAL ? MINUTE))`,
				candidate, screenID, TVCodeMinutes)
			if hasMySQLError(err, 1062) {
				continue // another screen has this code now
			}
			if err != nil {
				return err
			}
			code = candidate
			return tx.QueryRowContext(ctx, `SELECT expires_at FROM tv_codes WHERE code = ?`, code).Scan(&until)
		}
		return ErrTVCodeBusy
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return code, until, nil
}

// UseTVCode takes a live code and returns the key of its screen. The code is used up by this call.
// ErrNotFound when no live code matches.
func (s *Store) UseTVCode(ctx context.Context, code string) (string, error) {
	var key string
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		// the row lock makes two uses of one code take turns: the second finds it gone
		err := tx.QueryRowContext(ctx,
			`SELECT s.screen_key FROM tv_codes c JOIN screens s ON s.id = c.screen_id
			WHERE c.code = ? AND c.expires_at > NOW(3) FOR UPDATE`, code).Scan(&key)
		if err != nil {
			return notFound(err)
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM tv_codes WHERE code = ?`, code)
		if err != nil {
			return err
		}
		if err := oneRow(res); err != nil {
			return ErrNotFound
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return key, nil
}
