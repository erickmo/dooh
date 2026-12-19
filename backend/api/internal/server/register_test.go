package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"promodisplay/internal/auth"
	"promodisplay/internal/store"
)

// fakeMail records every email instead of sending it. fail makes the next sends error.
type fakeMail struct {
	mu   sync.Mutex
	sent []fakeSent
	fail bool
}

type fakeSent struct{ to, body string }

func (f *fakeMail) Send(_ context.Context, to, subject, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return errors.New("smtp down")
	}
	f.sent = append(f.sent, fakeSent{to: to, body: body})
	return nil
}

func (f *fakeMail) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

var linkToken = regexp.MustCompile(`verify\?token=([0-9a-f]{64})`)

// lastToken returns the token from the newest confirm email.
func (f *fakeMail) lastToken(t *testing.T) string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sent) == 0 {
		t.Fatal("no email was sent")
	}
	m := linkToken.FindStringSubmatch(f.sent[len(f.sent)-1].body)
	if m == nil {
		t.Fatalf("no link in email: %q", f.sent[len(f.sent)-1].body)
	}
	return m[1]
}

// signUpEnv is a test server with a fake mail sender and the dashboard address set.
func signUpEnv(t *testing.T) (*testServer, *fakeMail) {
	t.Helper()
	env := newTestServer(t, true)
	mailer := &fakeMail{}
	env.srv.mailer = mailer
	env.srv.dashboardURL = "https://dashboard.test"
	return env, mailer
}

// postAt sends a JSON POST with a chosen Host header, so the console check can be tested.
func postAt(t *testing.T, ts *httptest.Server, path, host string, body any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("POST", ts.URL+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if host != "" {
		req.Host = host
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	var out map[string]any
	_ = json.Unmarshal(data, &out)
	return res.StatusCode, out
}

func signUp(name, email string) map[string]any {
	return map[string]any{"name": name, "email": email, "password": "long-enough-1", "time_zone": "Asia/Makassar"}
}

func TestSignUpConfirmThenSignIn(t *testing.T) {
	env, mailer := signUpEnv(t)
	code, body := postAt(t, env.ts, "/api/register", "", signUp("Bali Store", "owner@bali.test"))
	if code != http.StatusAccepted {
		t.Fatalf("register: status %d, body %v", code, body)
	}
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "owner@bali.test", "password": "long-enough-1"}); code != http.StatusForbidden {
		t.Fatalf("sign-in before confirm: status %d, want 403", code)
	}
	code, body = postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": mailer.lastToken(t)})
	if code != http.StatusOK {
		t.Fatalf("verify: status %d, body %v", code, body)
	}
	code, body = call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "owner@bali.test", "password": "long-enough-1"})
	if code != http.StatusOK || body["role"] != "client" {
		t.Fatalf("sign-in after confirm: status %d, body %v", code, body)
	}
	u, err := env.st.UserByEmail(context.Background(), "owner@bali.test")
	if err != nil {
		t.Fatal(err)
	}
	c, err := env.st.GetClient(context.Background(), u.ClientID)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Bali Store" || c.TimeZone != "Asia/Makassar" || !c.Active {
		t.Fatalf("client = %+v, want name, zone and active set from the form", c)
	}
}

func TestSignUpClosedWithoutMail(t *testing.T) {
	env := newTestServer(t, true)
	code, _ := postAt(t, env.ts, "/api/register", "", signUp("Closed Store", "closed@test.test"))
	if code != http.StatusServiceUnavailable {
		t.Fatalf("register without mail: status %d, want 503", code)
	}
	if _, err := env.st.UserByEmail(context.Background(), "closed@test.test"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("account made without mail: %v", err)
	}
}

func TestSignUpSameReplyForTakenEmail(t *testing.T) {
	env, mailer := signUpEnv(t)
	first, _ := postAt(t, env.ts, "/api/register", "", signUp("First", "same@test.test"))
	second, _ := postAt(t, env.ts, "/api/register", "", signUp("Second", "same@test.test"))
	if first != http.StatusAccepted || second != http.StatusAccepted {
		t.Fatalf("statuses %d and %d, want both 202", first, second)
	}
	if mailer.count() != 1 {
		t.Fatalf("%d emails sent, want 1: a taken email must not get mail", mailer.count())
	}
}

func TestConfirmLinkWorksOnce(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUp("Once", "once@test.test"))
	token := mailer.lastToken(t)
	if code, _ := postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": token}); code != http.StatusOK {
		t.Fatalf("first verify: status %d", code)
	}
	if code, _ := postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": token}); code != http.StatusUnprocessableEntity {
		t.Fatalf("second verify: status %d, want 422", code)
	}
	if code, _ := postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": strings.Repeat("0", 64)}); code != http.StatusUnprocessableEntity {
		t.Fatalf("made-up token: status %d, want 422", code)
	}
}

func TestResendReplacesOldLink(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUp("Resend", "resend@test.test"))
	old := mailer.lastToken(t)
	if code, _ := postAt(t, env.ts, "/api/register/resend", "", map[string]string{"email": "resend@test.test"}); code != http.StatusAccepted {
		t.Fatalf("resend: status %d", code)
	}
	fresh := mailer.lastToken(t)
	if fresh == old {
		t.Fatal("resend sent the same link")
	}
	if code, _ := postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": old}); code != http.StatusUnprocessableEntity {
		t.Fatalf("old link after resend: status %d, want 422", code)
	}
	if code, _ := postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": fresh}); code != http.StatusOK {
		t.Fatalf("new link: status %d, want 200", code)
	}
}

func TestResendNeverTouchesVerifiedAccount(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUp("Live", "live@test.test"))
	postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": mailer.lastToken(t)})
	before := mailer.count()
	if code, _ := postAt(t, env.ts, "/api/register/resend", "", map[string]string{"email": "live@test.test"}); code != http.StatusAccepted {
		t.Fatalf("resend for verified account: status %d, want the same 202", code)
	}
	if mailer.count() != before {
		t.Fatal("resend sent mail to an account that is already confirmed")
	}
}

func TestSignUpRejectsBadInput(t *testing.T) {
	env, _ := signUpEnv(t)
	cases := map[string]map[string]any{
		"empty name":    {"name": " ", "email": "a@test.test", "password": "long-enough-1", "time_zone": "Asia/Jakarta"},
		"bad email":     {"name": "A", "email": "not an address", "password": "long-enough-1", "time_zone": "Asia/Jakarta"},
		"name in email": {"name": "A", "email": "A <a@test.test>", "password": "long-enough-1", "time_zone": "Asia/Jakarta"},
		"short pass":    {"name": "A", "email": "b@test.test", "password": "short", "time_zone": "Asia/Jakarta"},
		"bad zone":      {"name": "A", "email": "c@test.test", "password": "long-enough-1", "time_zone": "Local"},
	}
	for name, body := range cases {
		if code, _ := postAt(t, env.ts, "/api/register", "", body); code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422", name, code)
		}
	}
}

func TestSignUpRefusedOnConsoleAddress(t *testing.T) {
	env, _ := signUpEnv(t)
	if code, _ := postAt(t, env.ts, "/api/register", "console.test", signUp("Console", "console@test.test")); code != http.StatusForbidden {
		t.Fatalf("sign-up on console address: status %d, want 403", code)
	}
}

func TestSignUpHourlyLimit(t *testing.T) {
	env, _ := signUpEnv(t)
	for i := 0; i < signUpAttemptsPerHour; i++ {
		email := strings.Repeat("x", i+1) + "@limit.test"
		if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Limit", email)); code != http.StatusAccepted {
			t.Fatalf("attempt %d: status %d, want 202", i+1, code)
		}
	}
	if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Limit", "over@limit.test")); code != http.StatusTooManyRequests {
		t.Fatalf("attempt over the cap: status %d, want 429", code)
	}
}

func TestSignUpMailFailureLeavesNoAccount(t *testing.T) {
	env, mailer := signUpEnv(t)
	mailer.fail = true
	if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Broken", "broken@test.test")); code != http.StatusServiceUnavailable {
		t.Fatalf("status %d, want 503", code)
	}
	if _, err := env.st.UserByEmail(context.Background(), "broken@test.test"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("account left behind after mail failed: %v", err)
	}
}

func TestOldClientStillSignsIn(t *testing.T) {
	// A client made by a developer, before sign-up existed, counts as confirmed.
	env := newTestServer(t, true)
	hash, err := auth.HashPassword("old-password-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.st.CreateClient(context.Background(), "Old client", "old@test.test", hash); err != nil {
		t.Fatal(err)
	}
	code, body := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "old@test.test", "password": "old-password-1"})
	if code != http.StatusOK || body["role"] != "client" {
		t.Fatalf("developer-made client sign-in: status %d, body %v", code, body)
	}
}
