package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"promodisplay/internal/auth"
	"promodisplay/internal/mail"
	"promodisplay/internal/store"
)

// consoleDeveloper makes a developer account and returns its sign-in token.
func consoleDeveloper(t *testing.T, env *testServer) string {
	t.Helper()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("dev")
	if err := env.st.CreateDeveloper(context.Background(), email, hash); err != nil {
		t.Fatal(err)
	}
	return tokenFor(t, env.st, env.tk, email)
}

// Aliases of one address share one cap: three mails use it up, so the fourth alias gets no mail.
func TestPlusAliasesShareOneMailCap(t *testing.T) {
	env, mailer := signUpEnv(t)
	for i := 1; i <= 4; i++ {
		if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Alias Store", fmt.Sprintf("alias+%d@test.test", i))); code != http.StatusAccepted {
			t.Fatalf("sign-up %d: status %d, want 202", i, code)
		}
	}
	env.srv.mailWG.Wait()
	if n := mailer.count(); n != mailsPerRecipientPerHour {
		t.Fatalf("%d emails for four aliases, want %d", n, mailsPerRecipientPerHour)
	}
}

// The developer sets the sign-in of a client that has not confirmed. The email counts as confirmed, and the
// open confirm link stops working.
func TestDeveloperResetConfirmsPendingClient(t *testing.T) {
	env, mailer := signUpEnv(t)
	ctx := context.Background()
	email := uniqEmail("pending")
	if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Pending Store", email)); code != http.StatusAccepted {
		t.Fatalf("sign-up: status %d, want 202", code)
	}
	old := mailer.lastToken(t)
	u, err := env.st.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	dev := consoleDeveloper(t, env)
	if code, out := call(t, env.ts, "POST", fmt.Sprintf("/api/console/clients/%d/reset-password", u.ClientID), dev,
		map[string]string{"email": email, "password": "developer-set-1"}); code != http.StatusOK {
		t.Fatalf("developer reset: status %d, %v", code, out)
	}
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "developer-set-1"}); code != http.StatusOK {
		t.Fatalf("sign-in after developer reset: status %d, want 200", code)
	}
	// The developer's password is the one that would confirm the link. If the cancel were missing, this would be 200.
	if code := confirm(t, env.ts, old, "developer-set-1"); code != http.StatusUnprocessableEntity {
		t.Fatalf("old link after developer reset: status %d, want 422", code)
	}
}

// With no mail server saved, the log stands in for mail only when the development log switch is on.
func TestLogLinksNeedOnlyTheDashboardAddress(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	if err := env.st.SaveDashboardAddress(ctx, "https://dashboard.test"); err != nil {
		t.Fatal(err)
	}
	env.srv.logLinks = true
	email := uniqEmail("logged")
	if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Logged Store", email)); code != http.StatusAccepted {
		t.Fatalf("sign-up with log links: status %d, want 202", code)
	}
	env.srv.mailWG.Wait()
	if _, err := env.st.UserByEmail(ctx, email); err != nil {
		t.Fatalf("no account made with log links on: %v", err)
	}
}

// Dashboard address saved, no mail server, log switch off: sign-up stays closed.
func TestSignUpClosedWithoutMailServer(t *testing.T) {
	env := newTestServer(t, true)
	if err := env.st.SaveDashboardAddress(context.Background(), "https://dashboard.test"); err != nil {
		t.Fatal(err)
	}
	if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Closed Store", uniqEmail("closed"))); code != http.StatusServiceUnavailable {
		t.Fatalf("register with no mail server: status %d, want 503", code)
	}
}

// A saved mail server is used even when the log switch is on.
func TestSavedMailServerWinsOverLogLinks(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	if err := env.st.SaveDashboardAddress(ctx, "https://dashboard.test"); err != nil {
		t.Fatal(err)
	}
	env.srv.logLinks = true
	sealed, err := env.srv.box.Seal("mail-pass-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := env.st.SaveMailSettings(ctx, store.MailSettings{Host: "smtp.test", Port: 587, Username: "mailer", From: "noreply@test.test", PasswordEnc: sealed}); err != nil {
		t.Fatal(err)
	}
	sender, base, err := env.srv.signUpSetup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	smtp, ok := sender.(mail.SMTP)
	if !ok {
		t.Fatalf("sender is %T, want the saved mail server", sender)
	}
	if smtp.Host != "smtp.test" || smtp.Password != "mail-pass-1" {
		t.Fatalf("saved settings not used: %+v", smtp)
	}
	if base != "https://dashboard.test" {
		t.Fatalf("base %q", base)
	}
}

// The mail password is sealed and never sent back. A blank password keeps the saved one.
func TestMailSettingsKeepPasswordSecret(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	dev := consoleDeveloper(t, env)
	if code, out := call(t, env.ts, "GET", "/api/console/mail", dev, nil); code != http.StatusOK || out["configured"] != false {
		t.Fatalf("empty settings: %d %v", code, out)
	}
	body := map[string]any{"host": "smtp.test", "port": 0, "username": "mailer", "from": "noreply@test.test", "password": "mail-secret-1"}
	if code, _ := call(t, env.ts, "PUT", "/api/console/mail", dev, body); code != http.StatusUnprocessableEntity {
		t.Fatalf("port 0: status %d, want 422", code)
	}
	body["port"] = 587
	code, out := call(t, env.ts, "PUT", "/api/console/mail", dev, body)
	if code != http.StatusOK || out["password_saved"] != true {
		t.Fatalf("save: %d %v", code, out)
	}
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), "mail-secret-1") {
		t.Fatal("reply shows the password")
	}
	saved, err := env.st.GetMailSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if saved.PasswordEnc == "" || strings.Contains(saved.PasswordEnc, "mail-secret-1") {
		t.Fatal("password not sealed")
	}
	body["password"] = ""
	body["port"] = 2525
	if code, out := call(t, env.ts, "PUT", "/api/console/mail", dev, body); code != http.StatusOK {
		t.Fatalf("second save: %d %v", code, out)
	}
	kept, err := env.st.GetMailSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if kept.PasswordEnc != saved.PasswordEnc || kept.Port != 2525 {
		t.Fatalf("blank password did not keep the saved one, or port not saved: %+v", kept)
	}
}

// The test send goes to the developer who is signed in, through the mail server in use.
func TestMailTestSendReachesTheDeveloper(t *testing.T) {
	env, mailer := signUpEnv(t)
	dev := consoleDeveloper(t, env)
	code, out := call(t, env.ts, "POST", "/api/console/mail/test", dev, nil)
	if code != http.StatusOK || out["ok"] != true {
		t.Fatalf("test send: %d %v", code, out)
	}
	if mailer.count() != 1 {
		t.Fatalf("%d test emails, want 1", mailer.count())
	}
}
