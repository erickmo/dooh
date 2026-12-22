package server

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"promodisplay/internal/auth"
)

// The developer edits a client's name, sign-in email and time zone. The password does not change.
func TestConsoleEditClientSavesDetails(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	dev := consoleDeveloper(t, env)
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	oldEmail, newEmail := uniqEmail("edit-old"), uniqEmail("edit-new")
	id, err := env.st.CreateClient(ctx, "Edit client", oldEmail, hash)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/console/clients/%d", id)

	code, out := call(t, env.ts, "PUT", path, dev, map[string]any{"name": "Edited client", "active": true, "email": newEmail, "time_zone": "Asia/Makassar"})
	if code != http.StatusOK || out["name"] != "Edited client" || out["email"] != newEmail || out["time_zone"] != "Asia/Makassar" {
		t.Fatalf("save: status %d, body %v; want 200 with the new name, email and zone", code, out)
	}
	// the password is kept: the new email signs in with the old password, and the old email does not
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": newEmail, "password": "correct-horse"}); code != http.StatusOK {
		t.Fatalf("sign-in with the new email: status %d, want 200", code)
	}
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": oldEmail, "password": "correct-horse"}); code == http.StatusOK {
		t.Fatal("sign-in with the old email still works")
	}

	// a switch-only request (Turn off) keeps the email and the zone
	code, out = call(t, env.ts, "PUT", path, dev, map[string]any{"active": false})
	if code != http.StatusOK || out["active"] != false || out["name"] != "Edited client" || out["email"] != newEmail || out["time_zone"] != "Asia/Makassar" {
		t.Fatalf("switch off: status %d, body %v; want only active changed", code, out)
	}
}

// A refused save changes nothing: not the name, the zone or the email, even when the name was valid.
func TestConsoleEditClientRefusesBadValues(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	dev := consoleDeveloper(t, env)
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email, other := uniqEmail("bad-edit"), uniqEmail("bad-other")
	id, err := env.st.CreateClient(ctx, "Bad edit client", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.st.CreateClient(ctx, "Other client", other, hash); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/console/clients/%d", id)

	cases := []struct {
		name string
		body map[string]any
		want int
	}{
		{"empty name", map[string]any{"name": " "}, http.StatusUnprocessableEntity},
		{"zone Local", map[string]any{"name": "Changed", "time_zone": "Local"}, http.StatusUnprocessableEntity},
		{"zone not a real zone", map[string]any{"name": "Changed", "time_zone": "Mars/Base"}, http.StatusUnprocessableEntity},
		{"email without @", map[string]any{"name": "Changed", "email": "no-at-sign"}, http.StatusUnprocessableEntity},
		{"email used by another client", map[string]any{"name": "Changed", "email": other}, http.StatusConflict},
	}
	for _, c := range cases {
		if code, out := call(t, env.ts, "PUT", path, dev, c.body); code != c.want {
			t.Fatalf("%s: status %d, body %v; want %d", c.name, code, out, c.want)
		}
		code, out := call(t, env.ts, "GET", path, dev, nil)
		if code != http.StatusOK || out["name"] != "Bad edit client" || out["email"] != email || out["time_zone"] != "Asia/Jakarta" {
			t.Fatalf("%s: client changed after a refused save: status %d, body %v", c.name, code, out)
		}
	}
}

// Changing the email stops the open confirm link of a client that has not confirmed yet.
func TestConsoleEmailChangeStopsPendingConfirmLink(t *testing.T) {
	env, mailer := signUpEnv(t)
	ctx := context.Background()
	email := uniqEmail("pending-edit")
	if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Pending edit", email)); code != http.StatusAccepted {
		t.Fatalf("sign-up: status %d, want 202", code)
	}
	old := mailer.lastToken(t)
	u, err := env.st.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	dev := consoleDeveloper(t, env)
	if code, out := call(t, env.ts, "PUT", fmt.Sprintf("/api/console/clients/%d", u.ClientID), dev, map[string]any{"email": uniqEmail("pending-new")}); code != http.StatusOK {
		t.Fatalf("email change: status %d, body %v", code, out)
	}
	// the right password would confirm the link if the change had not stopped it
	if code := confirm(t, env.ts, old, "long-enough-1"); code != http.StatusUnprocessableEntity {
		t.Fatalf("old confirm link after email change: status %d, want 422", code)
	}
}

// Changing the email stops a reset link that was mailed to the old address.
func TestConsoleEmailChangeStopsResetLink(t *testing.T) {
	env, mailer := signUpEnv(t)
	ctx := context.Background()
	email, _ := confirmedClient(t, env.ts, mailer, "Reset edit")
	if code, out := forgot(t, env.ts, email); code != http.StatusAccepted {
		t.Fatalf("forgot: status %d, body %v; want 202", code, out)
	}
	link := mailer.lastReset(t)
	u, err := env.st.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	dev := consoleDeveloper(t, env)
	if code, out := call(t, env.ts, "PUT", fmt.Sprintf("/api/console/clients/%d", u.ClientID), dev, map[string]any{"email": uniqEmail("reset-new")}); code != http.StatusOK {
		t.Fatalf("email change: status %d, body %v", code, out)
	}
	if code, out := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": link, "password": "brand-new-pass-1"}); code != http.StatusUnprocessableEntity {
		t.Fatalf("reset link after email change: status %d, body %v; want 422", code, out)
	}
}
