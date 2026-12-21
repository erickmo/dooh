package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Roles of a client sign-in. An owner does everything, the team and billing included. An editor changes groups,
// screens and promos. A viewer only reads.
const (
	RoleOwner  = "owner"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

// maxTeam is the most sign-ins one client may have.
const maxTeam = 50

var (
	// ErrOwnSignIn means someone tried to change, remove or reset their own sign-in here.
	ErrOwnSignIn = errors.New("own sign-in")
	// ErrLastOwner means the change would leave the client with no owner.
	ErrLastOwner = errors.New("last owner")
	// ErrTeamFull means the client already has maxTeam sign-ins.
	ErrTeamFull = errors.New("team full")
)

// Member is one client sign-in, as the team list shows it.
type Member struct {
	ID        int64
	Email     string
	Role      string
	CreatedAt time.Time
}

// ClientMembers lists the sign-ins of a client, owners first.
func (s *Store) ClientMembers(ctx context.Context, clientID int64) ([]Member, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, email, client_role, created_at FROM users
		WHERE client_id = ? AND role = 'client' ORDER BY FIELD(client_role, 'owner', 'editor', 'viewer'), id LIMIT ?`, clientID, maxTeam)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.Email, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// AddMember adds a sign-in to the team with a first password. The email is confirmed from the start. It returns
// ErrEmailTaken when the email has a sign-in already, and ErrTeamFull when the team is full.
func (s *Store) AddMember(ctx context.Context, clientID int64, email, passwordHash, role string) (int64, error) {
	var id int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE client_id = ? AND role = 'client'`, clientID).Scan(&n); err != nil {
			return err
		}
		if n >= maxTeam {
			return ErrTeamFull
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO users (email, password_hash, role, client_id, client_role, email_verified) VALUES (?, ?, 'client', ?, ?, 1)`,
			email, passwordHash, clientID, role)
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		return err
	})
	if hasMySQLError(err, 1062) {
		return 0, ErrEmailTaken
	}
	return id, err
}

// SetMemberRole changes the role of a sign-in in the client's team. It returns ErrNotFound when the sign-in is not
// in that team, ErrOwnSignIn for the owner's own sign-in, and ErrLastOwner when it would remove the last owner.
func (s *Store) SetMemberRole(ctx context.Context, clientID, actorID, userID int64, role string) error {
	if userID == actorID {
		return ErrOwnSignIn
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		current, err := memberRole(ctx, tx, clientID, userID)
		if err != nil {
			return err
		}
		if current == RoleOwner && role != RoleOwner {
			if err := keepAnotherOwner(ctx, tx, clientID, userID); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `UPDATE users SET client_role = ? WHERE id = ? AND client_id = ?`, role, userID, clientID)
		return err
	})
}

// RemoveMember deletes a sign-in from the client's team. The same rules as SetMemberRole apply. The sign-in's
// email checks go with it.
func (s *Store) RemoveMember(ctx context.Context, clientID, actorID, userID int64) error {
	if userID == actorID {
		return ErrOwnSignIn
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		current, err := memberRole(ctx, tx, clientID, userID)
		if err != nil {
			return err
		}
		if current == RoleOwner {
			if err := keepAnotherOwner(ctx, tx, clientID, userID); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM users WHERE id = ? AND client_id = ? AND role = 'client'`, userID, clientID)
		return err
	})
}

// ResetMemberPassword sets a new password for a sign-in in the client's team. Older sign-in tokens of that sign-in stop
// working at once. It returns ErrOwnSignIn for the owner's own sign-in, and ErrNotFound when it is not in the team.
func (s *Store) ResetMemberPassword(ctx context.Context, clientID, actorID, userID int64, passwordHash string) error {
	if userID == actorID {
		return ErrOwnSignIn
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		if _, err := memberRole(ctx, tx, clientID, userID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, password_changed_at = ? WHERE id = ? AND client_id = ?`,
			passwordHash, passwordChangeTime(), userID, clientID); err != nil {
			return err
		}
		// a reset link the member asked for before this must not be able to undo the owner's change
		return closePasswordResets(ctx, tx, userID)
	})
}

// memberRole returns the role of a sign-in in the client's team, and locks that row for the change.
func memberRole(ctx context.Context, tx *sql.Tx, clientID, userID int64) (string, error) {
	var role string
	err := tx.QueryRowContext(ctx, `SELECT client_role FROM users WHERE id = ? AND client_id = ? AND role = 'client' FOR UPDATE`,
		userID, clientID).Scan(&role)
	return role, notFound(err)
}

// keepAnotherOwner returns ErrLastOwner when no owner other than userID is left in the client's team.
func keepAnotherOwner(ctx context.Context, tx *sql.Tx, clientID, userID int64) error {
	var n int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE client_id = ? AND role = 'client' AND client_role = 'owner' AND id <> ?`,
		clientID, userID).Scan(&n)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrLastOwner
	}
	return nil
}
