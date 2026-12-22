package store

import (
	"context"
	"errors"
	"testing"
)

// acceptAll stands in for the password check when a test is not about passwords.
func acceptAll(string) bool { return true }

// A confirm link stops working after 24 hours, and a sign-up stays unconfirmed.
func TestConfirmLinkExpires(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	email := uniq("exp") + "@example.com"
	tok := uniq("expiring-token")
	if _, err := s.SignUp(ctx, SignUpInput{Name: "Expiring", Email: email, PasswordHash: "hash", TimeZone: "Asia/Jakarta", LinkHash: LinkHash(tok)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE email_checks SET expires_at = NOW(3) - INTERVAL 1 MINUTE WHERE token_hash = ?`, LinkHash(tok)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.VerifyEmail(ctx, LinkHash(tok), acceptAll); !errors.Is(err, ErrNotFound) {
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

// A second sign-up on an unconfirmed email replaces the details and cancels the first link.
func TestSignUpAgainReplacesUnconfirmed(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	email := uniq("again") + "@example.com"
	tokOne, tokTwo := uniq("again-one"), uniq("again-two")
	if _, err := s.SignUp(ctx, SignUpInput{Name: "First", Email: email, PasswordHash: "hash-one", TimeZone: "Asia/Jakarta", LinkHash: LinkHash(tokOne)}); err != nil {
		t.Fatal(err)
	}
	outcome, err := s.SignUp(ctx, SignUpInput{Name: "Second", Email: email, PasswordHash: "hash-two", TimeZone: "Asia/Makassar", LinkHash: LinkHash(tokTwo)})
	if err != nil || outcome != SignUpReplaced {
		t.Fatalf("second sign-up: outcome %v, err %v; want SignUpReplaced", outcome, err)
	}
	if _, err := s.VerifyEmail(ctx, LinkHash(tokOne), acceptAll); !errors.Is(err, ErrLinkUsed) {
		t.Fatalf("first link after replace: err = %v, want ErrLinkUsed", err)
	}
	if _, err := s.VerifyEmail(ctx, LinkHash(tokTwo), func(h string) bool { return h == "hash-two" }); err != nil {
		t.Fatalf("second link with its own password: %v", err)
	}
	u, err := s.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.GetClient(ctx, u.ClientID)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Second" || c.TimeZone != "Asia/Makassar" {
		t.Fatalf("client = %q in %q, want the second sign-up's details", c.Name, c.TimeZone)
	}
}

// A confirmed account is never changed by a sign-up on its email.
func TestSignUpTakenKeepsConfirmedAccount(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	email := uniq("taken") + "@example.com"
	tokOne, tokTwo := uniq("taken-one"), uniq("taken-two")
	if _, err := s.SignUp(ctx, SignUpInput{Name: "Original", Email: email, PasswordHash: "hash", TimeZone: "Asia/Jakarta", LinkHash: LinkHash(tokOne)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.VerifyEmail(ctx, LinkHash(tokOne), acceptAll); err != nil {
		t.Fatal(err)
	}
	outcome, err := s.SignUp(ctx, SignUpInput{Name: "Intruder", Email: email, PasswordHash: "other", TimeZone: "Asia/Makassar", LinkHash: LinkHash(tokTwo)})
	if err != nil || outcome != SignUpTaken {
		t.Fatalf("sign-up on confirmed email: outcome %v, err %v; want SignUpTaken", outcome, err)
	}
	u, err := s.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	if u.PasswordHash != "hash" {
		t.Fatal("confirmed account's password was replaced")
	}
	c, err := s.GetClient(ctx, u.ClientID)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Original" {
		t.Fatalf("confirmed client renamed to %q", c.Name)
	}
}

// A wrong password does not use up the link, and the right one still works.
func TestWrongPasswordKeepsLinkUsable(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	email := uniq("pw") + "@example.com"
	tok := uniq("pw-token")
	if _, err := s.SignUp(ctx, SignUpInput{Name: "Password", Email: email, PasswordHash: "right", TimeZone: "Asia/Jakarta", LinkHash: LinkHash(tok)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.VerifyEmail(ctx, LinkHash(tok), func(h string) bool { return h == "wrong" }); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong password: err = %v, want ErrWrongPassword", err)
	}
	if _, err := s.VerifyEmail(ctx, LinkHash(tok), func(h string) bool { return h == "right" }); err != nil {
		t.Fatalf("right password after a wrong one: %v", err)
	}
}
