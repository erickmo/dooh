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
	"time"

	"promodisplay/internal/auth"
	"promodisplay/internal/store"
)

// fakeMail records every email instead of sending it. Sends run in the background, so count and
// lastToken wait for them to finish first.
type fakeMail struct {
	mu   sync.Mutex
	wg   *sync.WaitGroup
	sent []fakeSent
	fail bool
}

type fakeSent struct{ to, subject, body string }

func (f *fakeMail) Send(_ context.Context, to, subject, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return errors.New("smtp down")
	}
	f.sent = append(f.sent, fakeSent{to: to, subject: subject, body: body})
	return nil
}

func (f *fakeMail) setFail(v bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail = v
}

func (f *fakeMail) settle() {
	if f.wg != nil {
		f.wg.Wait()
	}
}

func (f *fakeMail) count() int {
	f.settle()
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

// last returns the newest email.
func (f *fakeMail) last(t *testing.T) fakeSent {
	t.Helper()
	f.settle()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sent) == 0 {
		t.Fatal("no email was sent")
	}
	return f.sent[len(f.sent)-1]
}

var linkToken = regexp.MustCompile(`verify\?token=([0-9a-f]{64})`)

// lastToken returns the token from the newest confirm email.
func (f *fakeMail) lastToken(t *testing.T) string {
	t.Helper()
	f.settle()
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

// signUpEnv is a test server with a fake mail sender and the dashboard address saved, as the console does.
func signUpEnv(t *testing.T) (*testServer, *fakeMail) {
	t.Helper()
	env := newTestServer(t, true)
	mailer := &fakeMail{wg: &env.srv.mailWG}
	env.srv.mailOverride = mailer
	if err := env.st.SaveDashboardAddress(context.Background(), "https://dashboard.test"); err != nil {
		t.Fatal(err)
	}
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

func signUpWith(name, email, password string) map[string]any {
	return map[string]any{"name": name, "email": email, "password": password, "time_zone": "Asia/Makassar"}
}

func signUp(name, email string) map[string]any { return signUpWith(name, email, "long-enough-1") }

func confirm(t *testing.T, ts *httptest.Server, token, password string) int {
	t.Helper()
	code, _ := postAt(t, ts, "/api/register/verify", "", map[string]string{"token": token, "password": password})
	return code
}

func TestSignUpConfirmThenSignIn(t *testing.T) {
	env, mailer := signUpEnv(t)
	code, body := postAt(t, env.ts, "/api/register", "", signUp("Bali Store", "owner@bali.test"))
	if code != http.StatusAccepted {
		t.Fatalf("register: status %d, body %v", code, body)
	}
	// Before confirming, the right password gets the same reply as a wrong one.
	codeRight, bodyRight := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "owner@bali.test", "password": "long-enough-1"})
	codeWrong, bodyWrong := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "owner@bali.test", "password": "wrong-pass-99"})
	if codeRight != http.StatusUnauthorized || codeWrong != http.StatusUnauthorized || bodyRight["error"] != bodyWrong["error"] {
		t.Fatalf("sign-in before confirm: right password %d %v, wrong password %d %v; want the same 401", codeRight, bodyRight, codeWrong, bodyWrong)
	}
	if code := confirm(t, env.ts, mailer.lastToken(t), "long-enough-1"); code != http.StatusOK {
		t.Fatalf("verify: status %d", code)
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

// Claimed first: an attacker signs up the owner's email with its own password. The owner then signs
// up with their own password. Only the owner's password may confirm the account.
func TestClaimedFirstCannotBeConfirmedWithAttackerPassword(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUpWith("Attacker", "victim@test.test", "attacker-pass-1"))
	attackerLink := mailer.lastToken(t)
	postAt(t, env.ts, "/api/register", "", signUpWith("Owner", "victim@test.test", "owner-pass-22"))
	ownerLink := mailer.lastToken(t)

	if code := confirm(t, env.ts, attackerLink, "attacker-pass-1"); code != http.StatusUnprocessableEntity {
		t.Fatalf("attacker's old link with attacker password: status %d, want 422", code)
	}
	if code := confirm(t, env.ts, attackerLink, "owner-pass-22"); code != http.StatusUnprocessableEntity {
		t.Fatalf("attacker's old link with owner password: status %d, want 422", code)
	}
	if code := confirm(t, env.ts, ownerLink, "attacker-pass-1"); code != http.StatusUnprocessableEntity {
		t.Fatalf("newest link with attacker password: status %d, want 422", code)
	}
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "victim@test.test", "password": "attacker-pass-1"}); code != http.StatusUnauthorized {
		t.Fatalf("attacker sign-in after owner re-sign-up: status %d, want 401", code)
	}
	if code := confirm(t, env.ts, ownerLink, "owner-pass-22"); code != http.StatusOK {
		t.Fatalf("owner confirm: status %d, want 200", code)
	}
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "victim@test.test", "password": "attacker-pass-1"}); code != http.StatusUnauthorized {
		t.Fatalf("attacker sign-in after owner confirm: status %d, want 401", code)
	}
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "victim@test.test", "password": "owner-pass-22"}); code != http.StatusOK {
		t.Fatalf("owner sign-in: status %d, want 200", code)
	}
}

// A second sign-up on an unconfirmed email replaces the first one and cancels its link.
func TestSignUpAgainReplacesPendingSignUp(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUpWith("First", "again@test.test", "first-pass-1"))
	first := mailer.lastToken(t)
	if code, _ := postAt(t, env.ts, "/api/register", "", signUpWith("Second", "again@test.test", "second-pass-2")); code != http.StatusAccepted {
		t.Fatalf("second register: status %d", code)
	}
	second := mailer.lastToken(t)
	if mailer.count() != 2 {
		t.Fatalf("%d emails, want 2", mailer.count())
	}
	if code := confirm(t, env.ts, first, "first-pass-1"); code != http.StatusUnprocessableEntity {
		t.Fatalf("first link after replace: status %d, want 422", code)
	}
	if code := confirm(t, env.ts, second, "first-pass-1"); code != http.StatusUnprocessableEntity {
		t.Fatalf("second link with first password: status %d, want 422", code)
	}
	if code := confirm(t, env.ts, second, "second-pass-2"); code != http.StatusOK {
		t.Fatalf("second link with second password: status %d, want 200", code)
	}
}

// A confirmed account gets the same reply and no mail, and nothing about it changes.
func TestConfirmedEmailGetsNoMail(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUp("Original", "kept@test.test"))
	if code := confirm(t, env.ts, mailer.lastToken(t), "long-enough-1"); code != http.StatusOK {
		t.Fatalf("confirm: status %d", code)
	}
	code, _ := postAt(t, env.ts, "/api/register", "", signUpWith("Intruder", "kept@test.test", "other-pass-9"))
	if code != http.StatusAccepted {
		t.Fatalf("register on confirmed email: status %d, want 202", code)
	}
	if mailer.count() != 1 {
		t.Fatalf("%d emails, want 1: a confirmed email must get no mail", mailer.count())
	}
	if code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "kept@test.test", "password": "long-enough-1"}); code != http.StatusOK {
		t.Fatalf("original sign-in after intruder: status %d, want 200", code)
	}
}

// A wrong password does not use up the link.
func TestWrongPasswordKeepsLinkUsable(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUp("Typo", "typo@test.test"))
	token := mailer.lastToken(t)
	if code := confirm(t, env.ts, token, "wrong-password-1"); code != http.StatusUnprocessableEntity {
		t.Fatalf("wrong password: status %d, want 422", code)
	}
	if code := confirm(t, env.ts, token, "long-enough-1"); code != http.StatusOK {
		t.Fatalf("right password after a wrong one: status %d, want 200", code)
	}
}

func TestConfirmLinkWorksOnce(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUp("Once", "once@test.test"))
	token := mailer.lastToken(t)
	if code := confirm(t, env.ts, token, "long-enough-1"); code != http.StatusOK {
		t.Fatalf("first verify: status %d", code)
	}
	if code := confirm(t, env.ts, token, "long-enough-1"); code != http.StatusUnprocessableEntity {
		t.Fatalf("second verify: status %d, want 422", code)
	}
	if code := confirm(t, env.ts, strings.Repeat("0", 64), "long-enough-1"); code != http.StatusUnprocessableEntity {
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
	if code := confirm(t, env.ts, old, "long-enough-1"); code != http.StatusUnprocessableEntity {
		t.Fatalf("old link after resend: status %d, want 422", code)
	}
	if code := confirm(t, env.ts, fresh, "long-enough-1"); code != http.StatusOK {
		t.Fatalf("new link: status %d, want 200", code)
	}
}

func TestResendNeverTouchesVerifiedAccount(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUp("Live", "live@test.test"))
	confirm(t, env.ts, mailer.lastToken(t), "long-enough-1")
	before := mailer.count()
	if code, _ := postAt(t, env.ts, "/api/register/resend", "", map[string]string{"email": "live@test.test"}); code != http.StatusAccepted {
		t.Fatalf("resend for verified account: status %d, want the same 202", code)
	}
	if mailer.count() != before {
		t.Fatal("resend sent mail to an account that is already confirmed")
	}
}

// The recipient cap stops mail to one address, and a capped sign-up does not cancel the link that is pending.
func TestRecipientCapHoldsWithoutCancellingLink(t *testing.T) {
	env, mailer := signUpEnv(t)
	postAt(t, env.ts, "/api/register", "", signUp("Cap", "cap@test.test"))
	postAt(t, env.ts, "/api/register/resend", "", map[string]string{"email": "cap@test.test"})
	postAt(t, env.ts, "/api/register/resend", "", map[string]string{"email": "cap@test.test"})
	mailer.settle() // the account work and mail run after the reply
	if mailer.count() != mailsPerRecipientPerHour {
		t.Fatalf("%d emails, want %d", mailer.count(), mailsPerRecipientPerHour)
	}
	latest := mailer.lastToken(t)
	if code, _ := postAt(t, env.ts, "/api/register", "", signUpWith("Capped", "cap@test.test", "capped-pass-3")); code != http.StatusAccepted {
		t.Fatalf("capped sign-up: status %d, want the same 202", code)
	}
	if code, _ := postAt(t, env.ts, "/api/register/resend", "", map[string]string{"email": "cap@test.test"}); code != http.StatusAccepted {
		t.Fatalf("capped resend: status %d, want the same 202", code)
	}
	mailer.settle()
	if mailer.count() != mailsPerRecipientPerHour {
		t.Fatalf("%d emails after the cap, want %d", mailer.count(), mailsPerRecipientPerHour)
	}
	if code := confirm(t, env.ts, latest, "long-enough-1"); code != http.StatusOK {
		t.Fatalf("pending link after capped sign-up: status %d, want 200", code)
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

// A mail failure does not stop the reply or remove the sign-up. Asking for the link again works.
func TestSignUpMailFailureThenResend(t *testing.T) {
	env, mailer := signUpEnv(t)
	mailer.setFail(true)
	if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Broken", "broken@test.test")); code != http.StatusAccepted {
		t.Fatalf("register with mail down: status %d, want 202", code)
	}
	mailer.settle()
	if u, err := env.st.UserByEmail(context.Background(), "broken@test.test"); err != nil || u.Verified {
		t.Fatalf("sign-up after mail failure: err %v, want an unconfirmed account", err)
	}
	mailer.setFail(false)
	if code, _ := postAt(t, env.ts, "/api/register/resend", "", map[string]string{"email": "broken@test.test"}); code != http.StatusAccepted {
		t.Fatalf("resend: status %d", code)
	}
	if code := confirm(t, env.ts, mailer.lastToken(t), "long-enough-1"); code != http.StatusOK {
		t.Fatalf("link from resend: status %d, want 200", code)
	}
}

// Changing the password signs out sessions that were issued before the change.
func TestPasswordChangeSignsOutOldSession(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	hash, err := auth.HashPassword("old-password-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.st.CreateClient(ctx, "Session client", "session@test.test", hash); err != nil {
		t.Fatal(err)
	}
	oldToken := tokenFor(t, env.st, env.tk, "session@test.test")
	time.Sleep(5 * time.Millisecond)
	if code, _ := call(t, env.ts, "POST", "/api/account/password", oldToken, map[string]string{"current": "old-password-1", "password": "new-password-2"}); code != http.StatusOK {
		t.Fatalf("change password: status %d, want 200", code)
	}
	if code, _ := call(t, env.ts, "GET", "/api/admin/time-zone", oldToken, nil); code != http.StatusUnauthorized {
		t.Fatalf("old session after password change: status %d, want 401", code)
	}
	code, body := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "session@test.test", "password": "new-password-2"})
	if code != http.StatusOK {
		t.Fatalf("sign-in with new password: status %d, body %v", code, body)
	}
	newToken, _ := body["token"].(string)
	if code, _ := call(t, env.ts, "GET", "/api/admin/time-zone", newToken, nil); code != http.StatusOK {
		t.Fatalf("new session: status %d, want 200", code)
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

// getAt sends a GET with a chosen Host header and returns the status and the JSON body.
func getAt(t *testing.T, ts *httptest.Server, path, host string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest("GET", ts.URL+path, nil)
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

// The sign-up page asks this before it shows the form: is sign-up open here, and how many free screens come with a new account.
func TestSignUpStatus(t *testing.T) {
	closed := newTestServer(t, true)
	code, out := getAt(t, closed.ts, "/api/register/status", "")
	if code != http.StatusOK || out["open"] != false {
		t.Fatalf("no mail server and no dashboard address: status %d, body %v; want 200 with open false", code, out)
	}

	// A dashboard address alone is not enough: with no mail server the confirm link cannot be sent.
	if err := closed.st.SaveDashboardAddress(context.Background(), "https://dashboard.test"); err != nil {
		t.Fatal(err)
	}
	if _, out = getAt(t, closed.ts, "/api/register/status", ""); out["open"] != false {
		t.Fatalf("dashboard address saved, no mail server: body %v; want open false", out)
	}

	env, _ := signUpEnv(t)
	code, out = getAt(t, env.ts, "/api/register/status", "")
	if code != http.StatusOK || out["open"] != true || out["free_screens"] != float64(1) {
		t.Fatalf("sign-up set up: status %d, body %v; want 200 with open true and free_screens 1", code, out)
	}
	if err := env.st.SaveFreeScreens(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	if _, out = getAt(t, env.ts, "/api/register/status", ""); out["free_screens"] != float64(3) {
		t.Fatalf("after the developer saved 3 free screens: body %v; want free_screens 3", out)
	}
	// The website shows the lowest saved price and from how many screens it counts; nothing when no price is saved.
	if err := env.st.SetPriceTiers(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if _, out = getAt(t, env.ts, "/api/register/status", ""); out["price_from"] != nil || out["price_first"] != nil {
		t.Fatalf("no prices saved: body %v; want price_from and price_first null", out)
	}
	if err := env.st.SetPriceTiers(context.Background(), []store.PriceTier{{FromScreens: 1, PricePerMonth: 75000}, {FromScreens: 5, PricePerMonth: 50000}, {FromScreens: 10, PricePerMonth: 50000}}); err != nil {
		t.Fatal(err)
	}
	_, out = getAt(t, env.ts, "/api/register/status", "")
	if low, _ := out["price_from"].(map[string]any); low["price_per_month"] != float64(50000) || low["from_screens"] != float64(5) {
		t.Fatalf("lowest price: body %v; want 50000 from 5 screens", out)
	}
	if first, _ := out["price_first"].(map[string]any); first["price_per_month"] != float64(75000) {
		t.Fatalf("price of the first paid screen: body %v; want 75000", out)
	}
	// Clients do not sign up on the developer console address.
	if _, out = getAt(t, env.ts, "/api/register/status", "console.test"); out["open"] != false {
		t.Fatalf("console address: body %v; want open false", out)
	}
}

// Confirming the email signs the person in at once: the reply carries a session that opens the client pages.
func TestConfirmSignsIn(t *testing.T) {
	env, mailer := signUpEnv(t)
	email := uniqEmail("confirm-in")
	if code, body := postAt(t, env.ts, "/api/register", "", signUp("Confirm In Store", email)); code != http.StatusAccepted {
		t.Fatalf("register: status %d, body %v", code, body)
	}
	code, out := postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": mailer.lastToken(t), "password": "long-enough-1"})
	token, _ := out["token"].(string)
	if code != http.StatusOK || out["status"] != "verified" || token == "" || out["role"] != "client" || out["client_role"] != "owner" {
		t.Fatalf("confirm: status %d, body %v; want 200, verified, a token, role client and client_role owner", code, out)
	}
	if code, body := call(t, env.ts, "GET", "/api/admin/time-zone", token, nil); code != http.StatusOK {
		t.Fatalf("client page with the session from confirm: status %d, body %v; want 200", code, body)
	}
}

// A client the developer turned off before the email was confirmed: the email is confirmed, but no session is given.
func TestConfirmGivesNoSessionWhenClientIsOff(t *testing.T) {
	env, mailer := signUpEnv(t)
	ctx := context.Background()
	email := uniqEmail("confirm-off")
	if code, body := postAt(t, env.ts, "/api/register", "", signUp("Off Store", email)); code != http.StatusAccepted {
		t.Fatalf("register: status %d, body %v", code, body)
	}
	link := mailer.lastToken(t)
	u, err := env.st.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	if err := env.st.UpdateClient(ctx, u.ClientID, "Off Store", false); err != nil {
		t.Fatal(err)
	}
	code, out := postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": link, "password": "long-enough-1"})
	if _, has := out["token"]; code != http.StatusOK || out["status"] != "verified" || has {
		t.Fatalf("confirm for a client that is off: status %d, body %v; want 200, verified and no token", code, out)
	}
}

// On the console address a confirm still confirms, but gives no session: clients sign in on the dashboard address.
func TestConfirmOnConsoleAddressGivesNoSession(t *testing.T) {
	env, mailer := signUpEnv(t)
	email := uniqEmail("confirm-console")
	if code, body := postAt(t, env.ts, "/api/register", "", signUp("Console Confirm Store", email)); code != http.StatusAccepted {
		t.Fatalf("register: status %d, body %v", code, body)
	}
	code, out := postAt(t, env.ts, "/api/register/verify", "console.test", map[string]string{"token": mailer.lastToken(t), "password": "long-enough-1"})
	if _, has := out["token"]; code != http.StatusOK || out["status"] != "verified" || has {
		t.Fatalf("confirm on the console address: status %d, body %v; want 200, verified and no token", code, out)
	}
}

// The confirm email is written in the language the person used on the sign-up page: Indonesian for "id", English otherwise.
func TestConfirmEmailLanguage(t *testing.T) {
	env, mailer := signUpEnv(t)
	indonesian := signUp("Toko Bahasa", uniqEmail("bahasa"))
	indonesian["lang"] = "id"
	if code, body := postAt(t, env.ts, "/api/register", "", indonesian); code != http.StatusAccepted {
		t.Fatalf("register in Indonesian: status %d, body %v", code, body)
	}
	if m := mailer.last(t); !strings.Contains(m.subject, "Konfirmasi") || !strings.Contains(m.body, "Buka tautan ini") {
		t.Fatalf("Indonesian sign-up got subject %q and body %q; want Indonesian text", m.subject, m.body)
	}

	english := uniqEmail("english")
	if code, body := postAt(t, env.ts, "/api/register", "", signUp("English Store", english)); code != http.StatusAccepted {
		t.Fatalf("register with no language: status %d, body %v", code, body)
	}
	if m := mailer.last(t); !strings.Contains(m.subject, "Confirm") || !strings.Contains(m.body, "Open this link") {
		t.Fatalf("sign-up with no language got subject %q and body %q; want English text", m.subject, m.body)
	}

	// A resend follows the language of the page it was asked from.
	if code, body := postAt(t, env.ts, "/api/register/resend", "", map[string]string{"email": english, "lang": "id"}); code != http.StatusAccepted {
		t.Fatalf("resend in Indonesian: status %d, body %v", code, body)
	}
	if m := mailer.last(t); m.to != english || !strings.Contains(m.body, "Buka tautan ini") {
		t.Fatalf("resend in Indonesian went to %q with body %q; want Indonesian text to %q", m.to, m.body, english)
	}
}

// An address that sign-in has blocked for wrong passwords gets no session through confirm either.
func TestConfirmRefusedWhileSignInIsBlocked(t *testing.T) {
	env, mailer := signUpEnv(t)
	email := uniqEmail("confirm-blocked")
	if code, body := postAt(t, env.ts, "/api/register", "", signUp("Blocked Store", email)); code != http.StatusAccepted {
		t.Fatalf("register: status %d, body %v", code, body)
	}
	link := mailer.lastToken(t)
	blocked := false
	for i := 0; i < 40 && !blocked; i++ {
		code, _ := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": "nobody@test.test", "password": "wrong-pass-99"})
		blocked = code == http.StatusTooManyRequests
	}
	if !blocked {
		t.Fatal("sign-in never blocked the address after 40 wrong tries")
	}
	code, out := postAt(t, env.ts, "/api/register/verify", "", map[string]string{"token": link, "password": "long-enough-1"})
	if _, has := out["token"]; code != http.StatusTooManyRequests || has {
		t.Fatalf("confirm from a blocked address: status %d, body %v; want 429 and no token", code, out)
	}
}
