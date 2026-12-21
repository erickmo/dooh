package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"promodisplay/internal/auth"
)

var resetToken = regexp.MustCompile(`reset\?token=([0-9a-f]{64})`)

// lastReset returns the token from the newest email, which must be a reset email.
func (f *fakeMail) lastReset(t *testing.T) string {
	t.Helper()
	m := resetToken.FindStringSubmatch(f.last(t).body)
	if m == nil {
		t.Fatalf("no reset link in the newest email: %q", f.last(t).body)
	}
	return m[1]
}

// confirmedClient signs a client up and confirms its email. It returns the email and the session from the confirm.
func confirmedClient(t *testing.T, ts *httptest.Server, mailer *fakeMail, name string) (string, string) {
	t.Helper()
	email := uniqEmail("forgot")
	if code, body := postAt(t, ts, "/api/register", "", signUp(name, email)); code != http.StatusAccepted {
		t.Fatalf("register: status %d, body %v", code, body)
	}
	code, out := postAt(t, ts, "/api/register/verify", "", map[string]string{"token": mailer.lastToken(t), "password": "long-enough-1"})
	session, _ := out["token"].(string)
	if code != http.StatusOK || session == "" {
		t.Fatalf("confirm: status %d, body %v", code, out)
	}
	return email, session
}

func forgot(t *testing.T, ts *httptest.Server, email string) (int, map[string]any) {
	t.Helper()
	return postAt(t, ts, "/api/password/forgot", "", map[string]string{"email": email})
}

// The whole way: ask for a link, open it, set a new password. The new password signs in, the old one and the old
// session do not, the reply signs the person in, and the link works once.
func TestForgotPasswordSetsANewPassword(t *testing.T) {
	env, mailer := signUpEnv(t)
	email, oldSession := confirmedClient(t, env.ts, mailer, "Forgot Store")

	if code, out := forgot(t, env.ts, "  "+strings.ToUpper(email)+" "); code != http.StatusAccepted {
		t.Fatalf("forgot: status %d, body %v; want 202", code, out)
	}
	if m := mailer.last(t); m.to != email || !strings.Contains(m.subject, "password") {
		t.Fatalf("reset email went to %q with subject %q; want %q and a password subject", m.to, m.subject, email)
	}
	link := mailer.lastReset(t)

	code, out := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": link, "password": "brand-new-pass-1"})
	session, _ := out["token"].(string)
	if code != http.StatusOK || out["status"] != "reset" || session == "" || out["role"] != "client" {
		t.Fatalf("reset: status %d, body %v; want 200, status reset and a session", code, out)
	}
	if code, body := call(t, env.ts, "GET", "/api/admin/time-zone", session, nil); code != http.StatusOK {
		t.Fatalf("client page with the session from the reset: status %d, body %v", code, body)
	}
	if code, _ := call(t, env.ts, "GET", "/api/admin/time-zone", oldSession, nil); code != http.StatusUnauthorized {
		t.Fatalf("session from before the reset: status %d, want 401", code)
	}
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "long-enough-1"}); code != http.StatusUnauthorized {
		t.Fatalf("sign-in with the old password: status %d, want 401", code)
	}
	if code, body := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "brand-new-pass-1"}); code != http.StatusOK {
		t.Fatalf("sign-in with the new password: status %d, body %v", code, body)
	}
	if code, _ := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": link, "password": "another-pass-22"}); code != http.StatusUnprocessableEntity {
		t.Fatalf("second use of the link: status %d, want 422", code)
	}
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "another-pass-22"}); code != http.StatusUnauthorized {
		t.Fatalf("a used link changed the password: sign-in status %d, want 401", code)
	}
}

// The reply is the same for every email, and only a confirmed client gets a link: not an unknown email, not a
// sign-up that has not confirmed yet, not a developer.
func TestForgotPasswordSaysNothingAboutAccounts(t *testing.T) {
	env, mailer := signUpEnv(t)
	ctx := context.Background()
	known, _ := confirmedClient(t, env.ts, mailer, "Known Store")

	pending := uniqEmail("pending")
	if code, body := postAt(t, env.ts, "/api/register", "", signUp("Pending Store", pending)); code != http.StatusAccepted {
		t.Fatalf("register: status %d, body %v", code, body)
	}
	devEmail := uniqEmail("dev")
	hash, err := auth.HashPassword("developer-pass-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := env.st.CreateDeveloper(ctx, devEmail, hash); err != nil {
		t.Fatal(err)
	}
	before := mailer.count()

	_, want := forgot(t, env.ts, known)
	if mailer.count() != before+1 {
		t.Fatalf("a confirmed client got %d reset emails, want 1", mailer.count()-before)
	}
	for name, email := range map[string]string{"unknown": uniqEmail("nobody"), "not confirmed": pending, "developer": devEmail} {
		code, out := forgot(t, env.ts, email)
		if code != http.StatusAccepted || out["message"] != want["message"] {
			t.Fatalf("%s email: status %d, body %v; want 202 and the same message as for a known email", name, code, out)
		}
	}
	if mailer.count() != before+1 {
		t.Fatalf("emails after an unknown, an unconfirmed and a developer address: %d more, want none", mailer.count()-before-1)
	}
}

// A newer request leaves the older link open, and a reset closes both. A link that is not 64 hex characters and a
// password that is too short are refused. The link in the email uses the saved dashboard address, whatever
// address the request came in on.
func TestForgotPasswordLinksAndBadInput(t *testing.T) {
	env, mailer := signUpEnv(t)
	email, _ := confirmedClient(t, env.ts, mailer, "Twice Store")

	forgot(t, env.ts, email)
	first := mailer.lastReset(t)
	// a request that names another web address still mails a link to the saved dashboard address
	if code, _ := postAt(t, env.ts, "/api/password/forgot", "evil.test", map[string]string{"email": email}); code != http.StatusAccepted {
		t.Fatalf("forgot with another Host: status %d, want 202", code)
	}
	second := mailer.lastReset(t)
	if first == second {
		t.Fatal("two requests gave the same link")
	}
	if body := mailer.last(t).body; !strings.Contains(body, "https://dashboard.test/reset?token="+second) || strings.Contains(body, "evil.test") {
		t.Fatalf("reset email body %q; want the link on https://dashboard.test and no other address", body)
	}
	if code, _ := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": second, "password": "short"}); code != http.StatusUnprocessableEntity {
		t.Fatalf("a short password: status %d, want 422", code)
	}
	if code, _ := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": "abc", "password": "brand-new-pass-1"}); code != http.StatusUnprocessableEntity {
		t.Fatalf("a malformed link: status %d, want 422", code)
	}
	if code, _ := postAt(t, env.ts, "/api/password/reset", "console.test", map[string]string{"token": second, "password": "brand-new-pass-1"}); code != http.StatusForbidden {
		t.Fatalf("reset on the console address: status %d, want 403", code)
	}
	// The older link still works after the newer request (anyone can ask for a link for any email, and that
	// must not shut the link the owner is about to open). Typed in capitals it is the same link.
	if code, out := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": strings.ToUpper(first), "password": "brand-new-pass-1"}); code != http.StatusOK {
		t.Fatalf("the older link: status %d, body %v; want 200", code, out)
	}
	// the reset closed the other link too
	if code, _ := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": second, "password": "another-pass-22"}); code != http.StatusUnprocessableEntity {
		t.Fatalf("the other link after a reset: status %d, want 422", code)
	}
	if code, _ := forgot(t, env.ts, "not-an-email"); code != http.StatusUnprocessableEntity {
		t.Fatalf("forgot with a bad email: status %d, want 422", code)
	}
}

// Limits: one visitor address gets resetRequestsPerHour requests an hour, one email address gets
// resetMailsPerHour reset emails an hour, and one visitor address gets resetTriesPerHour new-password tries.
func TestForgotPasswordLimits(t *testing.T) {
	env, mailer := signUpEnv(t)
	email, _ := confirmedClient(t, env.ts, mailer, "Limit Store")
	before := mailer.count()

	for i := 0; i < resetRequestsPerHour; i++ {
		if code, out := forgot(t, env.ts, email); code != http.StatusAccepted {
			t.Fatalf("request %d: status %d, body %v; want 202", i+1, code, out)
		}
	}
	if got := mailer.count() - before; got != resetMailsPerHour {
		t.Fatalf("reset emails to one address: %d, want %d", got, resetMailsPerHour)
	}
	if code, _ := forgot(t, env.ts, email); code != http.StatusTooManyRequests {
		t.Fatalf("request past the visitor limit: status %d, want 429", code)
	}

	wrong := strings.Repeat("0", 64)
	for i := 0; i < resetTriesPerHour; i++ {
		if code, _ := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": wrong, "password": "brand-new-pass-1"}); code != http.StatusUnprocessableEntity {
			t.Fatalf("wrong link, try %d: status %d, want 422", i+1, code)
		}
	}
	if code, _ := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": mailer.lastReset(t), "password": "brand-new-pass-1"}); code != http.StatusTooManyRequests {
		t.Fatalf("new-password try past the limit: status %d, want 429", code)
	}
}

// With no mail server saved, reset by email is closed. Clients do not reset on the console address.
func TestForgotPasswordClosedAndConsoleAddress(t *testing.T) {
	closed := newTestServer(t, true)
	if code, _ := forgot(t, closed.ts, uniqEmail("closed")); code != http.StatusServiceUnavailable {
		t.Fatalf("forgot with no mail server: status %d, want 503", code)
	}
	env, _ := signUpEnv(t)
	if code, _ := postAt(t, env.ts, "/api/password/forgot", "console.test", map[string]string{"email": uniqEmail("console")}); code != http.StatusForbidden {
		t.Fatalf("forgot on the console address: status %d, want 403", code)
	}
}

// A reset still works for a client that is turned off, but gives no session. An address that sign-in has blocked
// for wrong passwords is refused.
func TestResetPasswordGates(t *testing.T) {
	env, mailer := signUpEnv(t)
	ctx := context.Background()
	email, _ := confirmedClient(t, env.ts, mailer, "Gate Store")
	forgot(t, env.ts, email)
	link := mailer.lastReset(t)

	u, err := env.st.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	if err := env.st.UpdateClient(ctx, u.ClientID, "Gate Store", false); err != nil {
		t.Fatal(err)
	}
	code, out := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": link, "password": "brand-new-pass-1"})
	if _, has := out["token"]; code != http.StatusOK || out["status"] != "reset" || has {
		t.Fatalf("reset for a client that is off: status %d, body %v; want 200, status reset and no session", code, out)
	}

	forgot(t, env.ts, email)
	second := mailer.lastReset(t)
	blocked := false
	for i := 0; i < 40 && !blocked; i++ {
		c, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "nobody@test.test", "password": "wrong-pass-99"})
		blocked = c == http.StatusTooManyRequests
	}
	if !blocked {
		t.Fatal("sign-in never blocked the address after 40 wrong tries")
	}
	if code, _ := postAt(t, env.ts, "/api/password/reset", "", map[string]string{"token": second, "password": "brand-new-pass-2"}); code != http.StatusTooManyRequests {
		t.Fatalf("reset from a blocked address: status %d, want 429", code)
	}
}

// The reset email is written in the language of the page it was asked from.
func TestForgotPasswordEmailLanguage(t *testing.T) {
	env, mailer := signUpEnv(t)
	email, _ := confirmedClient(t, env.ts, mailer, "Bahasa Store")
	if code, _ := postAt(t, env.ts, "/api/password/forgot", "", map[string]string{"email": email, "lang": "id"}); code != http.StatusAccepted {
		t.Fatalf("forgot in Indonesian: status %d", code)
	}
	if m := mailer.last(t); !strings.Contains(m.subject, "kata sandi") || !strings.Contains(m.body, "Buka tautan ini") {
		t.Fatalf("Indonesian reset email: subject %q, body %q; want Indonesian text", m.subject, m.body)
	}
}
