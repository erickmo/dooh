package store

import (
	"context"
	"database/sql"
)

// RegisterClient makes a new client and its sign-in. The sign-in cannot be used until the
// confirm link is opened. Only the link's hash is kept, and the link lasts 24 hours.
func (s *Store) RegisterClient(ctx context.Context, name, email, passwordHash, zone, linkHash string) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO clients (name, active, time_zone) VALUES (?, 1, ?)`, name, zone)
		if err != nil {
			return err
		}
		clientID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		res, err = tx.ExecContext(ctx, `INSERT INTO users (email, password_hash, role, client_id, email_verified) VALUES (?, ?, 'client', ?, 0)`, email, passwordHash, clientID)
		if err != nil {
			return err
		}
		userID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		return addEmailCheck(ctx, tx, userID, linkHash)
	})
	if hasMySQLError(err, 1062) {
		return ErrEmailTaken
	}
	return err
}

// UnverifiedClientByEmail returns the sign-in of a sign-up that has not confirmed its email yet.
// It returns ErrNotFound for any other account, so a resend cannot touch a live account.
func (s *Store) UnverifiedClientByEmail(ctx context.Context, email string) (User, error) {
	u, err := s.UserByEmail(ctx, email)
	if err != nil {
		return User{}, err
	}
	if u.Verified || u.Role != "client" {
		return User{}, ErrNotFound
	}
	return u, nil
}

// ResendEmailCheck replaces the open confirm links of one unverified sign-up with a new one.
func (s *Store) ResendEmailCheck(ctx context.Context, userID int64, linkHash string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var verified bool
		err := tx.QueryRowContext(ctx, `SELECT email_verified = 1 FROM users WHERE id = ? FOR UPDATE`, userID).Scan(&verified)
		if err != nil {
			return notFound(err)
		}
		if verified {
			return ErrNotFound
		}
		if _, err := tx.ExecContext(ctx, `UPDATE email_checks SET used_at = NOW(3) WHERE user_id = ? AND used_at IS NULL`, userID); err != nil {
			return err
		}
		return addEmailCheck(ctx, tx, userID, linkHash)
	})
}

// VerifyEmail opens a confirm link. It works once, inside its 24 hours, and then the sign-in can be used.
func (s *Store) VerifyEmail(ctx context.Context, linkHash string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var checkID, userID int64
		err := tx.QueryRowContext(ctx,
			`SELECT id, user_id FROM email_checks WHERE token_hash = ? AND used_at IS NULL AND expires_at > NOW(3) FOR UPDATE`,
			linkHash).Scan(&checkID, &userID)
		if err != nil {
			return notFound(err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE email_checks SET used_at = NOW(3) WHERE id = ?`, checkID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE users SET email_verified = 1 WHERE id = ?`, userID)
		return err
	})
}

// addEmailCheck stores one confirm link that lasts 24 hours. The database clock sets the expiry,
// so the app clock does not matter.
func addEmailCheck(ctx context.Context, tx *sql.Tx, userID int64, linkHash string) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO email_checks (user_id, token_hash, expires_at) VALUES (?, ?, DATE_ADD(NOW(3), INTERVAL 24 HOUR))`,
		userID, linkHash)
	return err
}

// LinkHash is what the database keeps of a confirm link token. The token itself is never stored.
func LinkHash(token string) string { return tokenHash(token) }
