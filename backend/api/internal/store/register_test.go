package store

import (
	"context"
	"errors"
	"testing"
)

// A confirm link stops working after 24 hours, and a sign-up stays unconfirmed.
func TestConfirmLinkExpires(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	email := uniq("exp") + "@example.com"
	if err := s.RegisterClient(ctx, "Expiring", email, "hash", "Asia/Jakarta", LinkHash("expiring-token")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE email_checks SET expires_at = NOW(3) - INTERVAL 1 MINUTE WHERE token_hash = ?`, LinkHash("expiring-token")); err != nil {
		t.Fatal(err)
	}
	if err := s.VerifyEmail(ctx, LinkHash("expiring-token")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired link: err = %v, want ErrNotFound", err)
	}
	u, err := s.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	if u.Verified {
		t.Fatal("expired link still confirmed the sign-up")
	}
}

// A duplicate email in a sign-up returns ErrEmailTaken and makes no second client.
func TestRegisterClientDuplicateEmail(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	email := uniq("dup") + "@example.com"
	if err := s.RegisterClient(ctx, "First", email, "hash", "Asia/Jakarta", LinkHash("dup-one")); err != nil {
		t.Fatal(err)
	}
	if err := s.RegisterClient(ctx, "Second", email, "hash", "Asia/Jakarta", LinkHash("dup-two")); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate sign-up: err = %v, want ErrEmailTaken", err)
	}
	clients, err := s.ListClients(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range clients {
		if c.Name == "Second" {
			t.Fatal("a second client was saved for a duplicate email")
		}
	}
}
