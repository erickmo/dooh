package store

import (
	"context"
	"errors"
	"testing"
)

// resetUser makes a client and returns its sign-in.
func resetUser(t *testing.T, s *Store, name string) User {
	t.Helper()
	ctx := context.Background()
	email := uniq("reset") + "@example.com"
	if _, err := s.CreateClient(ctx, name, email, "old-hash"); err != nil {
		t.Fatal(err)
	}
	u, err := s.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// A reset link sets the new password once, and signs old sessions out by moving the password change time.
func TestPasswordResetWorksOnce(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	u := resetUser(t, s, "Reset once")
	link := LinkHash(uniq("reset-once"))

	if err := s.AddPasswordReset(ctx, u.ID, link); err != nil {
		t.Fatal(err)
	}
	if err := s.PasswordResetLive(ctx, link); err != nil {
		t.Fatalf("a new link: PasswordResetLive = %v, want nil", err)
	}
	id, err := s.ResetPassword(ctx, link, "new-hash")
	if err != nil || id != u.ID {
		t.Fatalf("ResetPassword = %d, %v; want the user id", id, err)
	}
	after, err := s.UserByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.PasswordHash != "new-hash" || after.PasswordChangedAt == nil {
		t.Fatalf("after the reset: hash %q, changed at %v; want the new hash and a change time", after.PasswordHash, after.PasswordChangedAt)
	}
	if _, err := s.ResetPassword(ctx, link, "third-hash"); !errors.Is(err, ErrLinkUsed) {
		t.Fatalf("second use: err = %v, want ErrLinkUsed", err)
	}
	if err := s.PasswordResetLive(ctx, link); !errors.Is(err, ErrLinkUsed) {
		t.Fatalf("a used link: PasswordResetLive = %v, want ErrLinkUsed", err)
	}
	if again, _ := s.UserByID(ctx, u.ID); again.PasswordHash != "new-hash" {
		t.Fatalf("a used link changed the password to %q", again.PasswordHash)
	}
}

// A link stops after an hour, a newer request leaves an older link open, a reset closes every link of the
// sign-in, and an unknown link is not found.
func TestPasswordResetRunsOutAndClosesAll(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	u := resetUser(t, s, "Reset late")

	late := LinkHash(uniq("reset-late"))
	if err := s.AddPasswordReset(ctx, u.ID, late); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE password_resets SET expires_at = NOW(3) - INTERVAL 1 MINUTE WHERE token_hash = ?`, late); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResetPassword(ctx, late, "new-hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a link past its hour: err = %v, want ErrNotFound", err)
	}

	first, second := LinkHash(uniq("reset-first")), LinkHash(uniq("reset-second"))
	if err := s.AddPasswordReset(ctx, u.ID, first); err != nil {
		t.Fatal(err)
	}
	if err := s.AddPasswordReset(ctx, u.ID, second); err != nil {
		t.Fatal(err)
	}
	// anyone can ask for a link for any email, so a newer request must not shut the older link
	if err := s.PasswordResetLive(ctx, first); err != nil {
		t.Fatalf("the older link after a newer request: PasswordResetLive = %v, want nil", err)
	}
	if _, err := s.ResetPassword(ctx, first, "new-hash"); err != nil {
		t.Fatalf("the older link: err = %v, want nil", err)
	}
	if _, err := s.ResetPassword(ctx, second, "other-hash"); !errors.Is(err, ErrLinkUsed) {
		t.Fatalf("the other link after a reset: err = %v, want ErrLinkUsed", err)
	}
	if _, err := s.ResetPassword(ctx, LinkHash("never-made"), "new-hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("an unknown link: err = %v, want ErrNotFound", err)
	}
	if after, _ := s.UserByID(ctx, u.ID); after.PasswordHash != "new-hash" {
		t.Fatalf("password hash = %q, want the one set by the newest link", after.PasswordHash)
	}
}

// A reset link never changes a developer's password: developers do not use the client dashboard.
func TestPasswordResetIsForClientsOnly(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	email := uniq("reset-dev") + "@example.com"
	if err := s.CreateDeveloper(ctx, email, "dev-hash"); err != nil {
		t.Fatal(err)
	}
	dev, err := s.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	link := LinkHash(uniq("reset-dev"))
	if err := s.AddPasswordReset(ctx, dev.ID, link); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResetPassword(ctx, link, "new-hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("reset of a developer: err = %v, want ErrNotFound", err)
	}
	if after, _ := s.UserByID(ctx, dev.ID); after.PasswordHash != "dev-hash" {
		t.Fatalf("developer password hash = %q, want it unchanged", after.PasswordHash)
	}
}

// Every other way a password is set closes the open reset links: the person's own change and the developer's reset.
// A link sent before such a change could otherwise undo it.
func TestOtherPasswordChangesCloseResetLinks(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	u := resetUser(t, s, "Reset closed")

	own := LinkHash(uniq("reset-own"))
	if err := s.AddPasswordReset(ctx, u.ID, own); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPassword(ctx, u.ID, "changed-by-owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResetPassword(ctx, own, "new-hash"); !errors.Is(err, ErrLinkUsed) {
		t.Fatalf("link from before the person's own change: err = %v, want ErrLinkUsed", err)
	}

	dev := LinkHash(uniq("reset-dev-set"))
	if err := s.AddPasswordReset(ctx, u.ID, dev); err != nil {
		t.Fatal(err)
	}
	if err := s.SetClientLogin(ctx, u.ClientID, uniq("moved")+"@example.com", "set-by-developer"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResetPassword(ctx, dev, "new-hash"); !errors.Is(err, ErrLinkUsed) {
		t.Fatalf("link from before the developer's reset: err = %v, want ErrLinkUsed", err)
	}
	if after, _ := s.UserByID(ctx, u.ID); after.PasswordHash != "set-by-developer" {
		t.Fatalf("password hash = %q, want the developer's", after.PasswordHash)
	}
}
