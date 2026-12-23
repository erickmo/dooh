package store

import (
	"context"
	"database/sql"
	"errors"
)

// SignUpOutcome says what a sign-up request did to the database.
type SignUpOutcome int

const (
	SignUpNew      SignUpOutcome = iota + 1 // a new client was made; its confirm link must be mailed
	SignUpReplaced                          // an unconfirmed sign-up took the newest details; its confirm link must be mailed
	SignUpTaken                             // a confirmed account already has this email; nothing changed
)

// SignUpInput is one sign-up request. The password is already hashed. Only the hash of the link is kept.
type SignUpInput struct {
	Name         string
	Email        string
	PasswordHash string
	TimeZone     string
	LinkHash     string
	Source       string // the ref in the sign-up link, "" when not known
}

// ErrWrongPassword means the password given at confirm time is not the account's password.
var ErrWrongPassword = errors.New("wrong password")

// ErrLinkUsed means the confirm link was already opened, or was replaced by a newer one.
var ErrLinkUsed = errors.New("link already used")

// SignUp makes a new client that cannot sign in until its confirm link is opened with the
// password the account has. When the email already has an unconfirmed sign-up, the newest request
// replaces its name, time zone and password, and cancels its older links. A confirmed account is
// never changed.
func (s *Store) SignUp(ctx context.Context, in SignUpInput) (SignUpOutcome, error) {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		return insertSignUp(ctx, tx, in)
	})
	if err == nil {
		return SignUpNew, nil
	}
	if !hasMySQLError(err, 1062) {
		return 0, err
	}
	// The email already has an account. Two first sign-ups for one email can land here together;
	// the row lock below makes the second one wait for the first.
	outcome := SignUpTaken
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		var userID, clientID, verified int64
		err := tx.QueryRowContext(ctx, `SELECT id, COALESCE(client_id, 0), email_verified FROM users WHERE email = ? FOR UPDATE`, in.Email).
			Scan(&userID, &clientID, &verified)
		if err != nil {
			return notFound(err)
		}
		if verified == 1 {
			return nil
		}
		outcome = SignUpReplaced
		if _, err := tx.ExecContext(ctx, `UPDATE clients SET name = ?, time_zone = ? WHERE id = ?`, in.Name, in.TimeZone, clientID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, in.PasswordHash, userID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE email_checks SET used_at = NOW(3) WHERE user_id = ? AND used_at IS NULL`, userID); err != nil {
			return err
		}
		return addEmailCheck(ctx, tx, userID, in.LinkHash)
	})
	if err != nil {
		return 0, err
	}
	return outcome, nil
}

func insertSignUp(ctx context.Context, tx *sql.Tx, in SignUpInput) error {
	// billed 1: the free screens stay on without a paid month, and every other screen needs one. With 0, all screens would
	// stay on for nothing and there would be nothing to buy.
	res, err := tx.ExecContext(ctx, `INSERT INTO clients (name, active, time_zone, self_signed, billed, source) VALUES (?, 1, ?, 1, 1, ?)`, in.Name, in.TimeZone, in.Source)
	if err != nil {
		return err
	}
	clientID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	res, err = tx.ExecContext(ctx, `INSERT INTO users (email, password_hash, role, client_id, email_verified) VALUES (?, ?, 'client', ?, 0)`, in.Email, in.PasswordHash, clientID)
	if err != nil {
		return err
	}
	userID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	return addEmailCheck(ctx, tx, userID, in.LinkHash)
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

// VerifyEmail opens a confirm link. The link must be live, and passwordOK must accept the account's
// password. The password check runs outside the database lock, because it is slow. The link is then
// used only if it is still live, so a newer sign-up that replaced it in between makes this fail.
// It returns the id of the sign-in whose email is now confirmed.
func (s *Store) VerifyEmail(ctx context.Context, linkHash string, passwordOK func(passwordHash string) bool) (int64, error) {
	var checkID, userID, used, live int64
	var passwordHash string
	err := s.db.QueryRowContext(ctx,
		`SELECT c.id, c.user_id, c.used_at IS NOT NULL, c.expires_at > NOW(3), u.password_hash
		FROM email_checks c JOIN users u ON u.id = c.user_id WHERE c.token_hash = ?`, linkHash).
		Scan(&checkID, &userID, &used, &live, &passwordHash)
	if err != nil {
		return 0, notFound(err)
	}
	if used == 1 {
		return 0, ErrLinkUsed
	}
	if live == 0 {
		return 0, ErrNotFound
	}
	if !passwordOK(passwordHash) {
		return 0, ErrWrongPassword
	}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE email_checks SET used_at = NOW(3) WHERE id = ? AND used_at IS NULL AND expires_at > NOW(3)`, checkID)
		if err != nil {
			return err
		}
		if err := oneRow(res); err != nil {
			return ErrNotFound
		}
		_, err = tx.ExecContext(ctx, `UPDATE users SET email_verified = 1 WHERE id = ?`, userID)
		return err
	})
	if err != nil {
		return 0, err
	}
	return userID, nil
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
