package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// A passkey is what a phone or laptop signs in with after it has checked a fingerprint, a face or its screen lock.
// The fingerprint never leaves the device: the server keeps the public key only.

// MaxPasskeys is how many devices one sign-in may add.
const MaxPasskeys = 10

// ErrTooManyPasskeys says that a sign-in already has MaxPasskeys devices.
var ErrTooManyPasskeys = errors.New("too many passkeys")

// ErrPasskeyTaken says that this key was saved before.
var ErrPasskeyTaken = errors.New("passkey already saved")

type Passkey struct {
	ID         int64
	UserID     int64
	Name       string // the kind of device, for the list
	Data       string // the credential record as JSON (webauthn.Credential)
	CreatedAt  time.Time
	LastUsedAt *time.Time
}

// Passkeys lists the devices of one sign-in for one web address (host), oldest first.
func (s *Store) Passkeys(ctx context.Context, userID int64, host string) ([]Passkey, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, user_id, name, data, created_at, last_used_at FROM passkeys WHERE user_id = ? AND host = ? ORDER BY id`, userID, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Passkey
	for rows.Next() {
		var p Passkey
		var used sql.NullTime
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.Data, &p.CreatedAt, &used); err != nil {
			return nil, err
		}
		if used.Valid {
			p.LastUsedAt = &used.Time
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// AddPasskey saves a new device. credentialID is the device's own id for the key, unique over all sign-ins.
func (s *Store) AddPasskey(ctx context.Context, userID int64, host string, credentialID []byte, name, data string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		// the sign-in's row is locked, so two devices added at once cannot pass the limit together
		var id int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ? FOR UPDATE`, userID).Scan(&id); err != nil {
			return notFound(err)
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM passkeys WHERE user_id = ?`, userID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxPasskeys {
			return ErrTooManyPasskeys
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO passkeys (user_id, host, credential_id, name, data) VALUES (?, ?, ?, ?, ?)`, userID, host, credentialID, name, data)
		if hasMySQLError(err, 1062) {
			return ErrPasskeyTaken
		}
		return err
	})
}

// UsePasskey saves the record after a sign-in with it (the device counts its uses) and the time.
func (s *Store) UsePasskey(ctx context.Context, userID int64, credentialID []byte, data string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE passkeys SET data = ?, last_used_at = NOW(3) WHERE user_id = ? AND credential_id = ?`, data, userID, credentialID)
	if err != nil {
		return err
	}
	return oneRow(res)
}

// DeletePasskey removes one device of the sign-in. ErrNotFound when it is not theirs.
func (s *Store) DeletePasskey(ctx context.Context, userID, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM passkeys WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	return oneRow(res)
}
