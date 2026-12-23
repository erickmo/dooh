package store

import (
	"context"
	"database/sql"
)

// Password reset by email. A client who forgot the password asks for a link; the link sets a new password.
// A link lasts passwordResetMinutes and works once. A new request does not cancel the links sent before it:
// anyone can ask for a link for any email, and that must not shut the link the owner is about to open.
// Every way a password is set (a reset, the person's own change, the team owner, the developer) closes the
// sign-in's open links. Only the SHA-256 of a link's token is stored (see LinkHash), like the confirm links.

const passwordResetMinutes = 60

// AddPasswordReset stores a new reset link for one sign-in. Links sent before it stay open until they run out.
func (s *Store) AddPasswordReset(ctx context.Context, userID int64, linkHash string) error {
	// links that ran out more than a week ago are of no use to anyone
	if _, err := s.db.ExecContext(ctx, `DELETE FROM password_resets WHERE expires_at < NOW(3) - INTERVAL 7 DAY`); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO password_resets (user_id, token_hash, expires_at) VALUES (?, ?, DATE_ADD(NOW(3), INTERVAL ? MINUTE))`,
		userID, linkHash, passwordResetMinutes)
	return err
}

// closePasswordResets ends the other ways into one sign-in: every open reset link is used up, and every fingerprint
// device is removed. It runs whenever the sign-in's password or email is set. So a new password locks out everyone who
// got in before, also someone who added their own device.
func closePasswordResets(ctx context.Context, ex execer, userID int64) error {
	if _, err := ex.ExecContext(ctx, `DELETE FROM passkeys WHERE user_id = ?`, userID); err != nil {
		return err
	}
	_, err := ex.ExecContext(ctx, `UPDATE password_resets SET used_at = NOW(3) WHERE user_id = ? AND used_at IS NULL`, userID)
	return err
}

// PasswordResetLive says whether a reset link can still be used: nil when it can, ErrLinkUsed when it was used or
// replaced, ErrNotFound when it is unknown or has run out. It changes nothing; ResetPassword checks again.
func (s *Store) PasswordResetLive(ctx context.Context, linkHash string) error {
	var used, live int64
	err := s.db.QueryRowContext(ctx, `SELECT used_at IS NOT NULL, expires_at > NOW(3) FROM password_resets WHERE token_hash = ?`, linkHash).Scan(&used, &live)
	return resetLinkState(err, used, live)
}

// ResetPassword opens a reset link and sets the new password. It returns the id of the sign-in.
// The link, and every other open link of the sign-in, is used up. The password change time moves, so sessions
// made before the reset stop working. Only a client's password can be reset this way.
func (s *Store) ResetPassword(ctx context.Context, linkHash, passwordHash string) (int64, error) {
	var userID int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `SELECT user_id FROM password_resets WHERE token_hash = ?`, linkHash).Scan(&userID); err != nil {
			return notFound(err)
		}
		// The sign-in's row is locked first, so two resets of one sign-in (with the same link or with two links)
		// take turns in the same order and cannot block each other. The second then finds its link used.
		var id int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ? FOR UPDATE`, userID).Scan(&id); err != nil {
			return notFound(err)
		}
		var used, live int64
		err := tx.QueryRowContext(ctx,
			`SELECT used_at IS NOT NULL, expires_at > NOW(3) FROM password_resets WHERE token_hash = ? FOR UPDATE`, linkHash).
			Scan(&used, &live)
		if err := resetLinkState(err, used, live); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, password_changed_at = ? WHERE id = ? AND role = 'client'`,
			passwordHash, passwordChangeTime(), userID)
		if err != nil {
			return err
		}
		if err := oneRow(res); err != nil {
			return ErrNotFound // not a client's sign-in: the link is left as it is and nothing changes
		}
		return closePasswordResets(ctx, tx, userID)
	})
	if err != nil {
		return 0, err
	}
	return userID, nil
}

// resetLinkState turns what was read about a link into nil, ErrLinkUsed or ErrNotFound.
func resetLinkState(err error, used, live int64) error {
	switch {
	case err != nil:
		return notFound(err)
	case used == 1:
		return ErrLinkUsed
	case live == 0:
		return ErrNotFound
	}
	return nil
}
