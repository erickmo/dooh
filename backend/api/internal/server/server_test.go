package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"promodisplay/internal/auth"
	"promodisplay/internal/secret"
	"promodisplay/internal/store"
)

const testSecret = "a-test-secret-of-at-least-thirty-two-chars"

// Runs only when TEST_DATABASE_DSN is set (a MariaDB test database).
func setup(t *testing.T) (*httptest.Server, *store.Store, *auth.Tokens) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_DSN to run server tests")
	}
	st, err := store.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	box, err := secret.NewBox(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	tk := auth.NewTokens(testSecret, time.Hour)
	srv, err := New(Options{Store: st, Box: box, Tokens: tk, CacheTTL: time.Minute, ConsoleHost: "console.test", Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(ts.Close)
	return ts, st, tk
}

func uniqEmail(prefix string) string {
	return fmt.Sprintf("%s-%d@example.com", prefix, time.Now().UnixNano())
}

// call sends a JSON request and returns the status and the decoded body.
func call(t *testing.T, ts *httptest.Server, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, ts.URL+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out := map[string]any{}
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func tokenFor(t *testing.T, st *store.Store, tk *auth.Tokens, email string) string {
	t.Helper()
	u, err := st.UserByEmail(context.Background(), email)
	if err != nil {
		t.Fatal(err)
	}
	token, _ := tk.Issue(u.ID)
	return token
}

func TestClientsAreSeparatedAndRolesAreEnforced(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}

	devEmail, emailA, emailB := uniqEmail("dev"), uniqEmail("a"), uniqEmail("b")
	if err := st.CreateDeveloper(ctx, devEmail, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateClient(ctx, "Client A", emailA, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateClient(ctx, "Client B", emailB, hash); err != nil {
		t.Fatal(err)
	}
	dev := tokenFor(t, st, tk, devEmail)
	tokA := tokenFor(t, st, tk, emailA)
	tokB := tokenFor(t, st, tk, emailB)

	// sign-in: wrong password refused, right password gives the role
	if code, _ := call(t, ts, "POST", "/api/login", "", map[string]string{"email": emailA, "password": "wrong"}); code != 401 {
		t.Fatalf("wrong password: status %d, want 401", code)
	}
	if code, out := call(t, ts, "POST", "/api/login", "", map[string]string{"email": strings.ToUpper(emailA), "password": "correct-horse"}); code != 200 || out["role"] != "client" {
		t.Fatalf("client sign-in: status %d, body %v", code, out)
	}

	// client A makes a connection and a screen
	conn := map[string]any{"name": "A erp", "type": "erpnext", "base_url": "https://erp.example.com", "api_key": "k", "api_secret": "s"}
	code, out := call(t, ts, "POST", "/api/admin/connections", tokA, conn)
	if code != 201 {
		t.Fatalf("create connection: status %d, body %v", code, out)
	}
	connID := int64(out["id"].(float64))
	screen := map[string]any{"name": "A screen", "design": "classic", "width": 1920, "height": 1080, "connection_id": connID, "slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6}
	code, out = call(t, ts, "POST", "/api/admin/stations", tokA, screen)
	if code != 201 {
		t.Fatalf("create screen: status %d, body %v", code, out)
	}
	key := out["station_key"].(string)

	// client B cannot see, change or use client A's items
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/admin/connections/%d", connID), tokB, nil); code != 404 {
		t.Fatalf("B reads A's connection: status %d, want 404", code)
	}
	if code, _ := call(t, ts, "PUT", fmt.Sprintf("/api/admin/connections/%d", connID), tokB, conn); code != 404 {
		t.Fatalf("B changes A's connection: status %d, want 404", code)
	}
	if code, list := rawList(t, ts, "/api/admin/connections", tokB); code != 200 || len(list) != 0 {
		t.Fatalf("B sees %d connections (status %d), want 0", len(list), code)
	}
	bScreen := map[string]any{"name": "B screen", "design": "classic", "width": 1920, "height": 1080, "connection_id": connID, "slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6}
	if code, out := call(t, ts, "POST", "/api/admin/stations", tokB, bScreen); code != 422 {
		t.Fatalf("B uses A's connection: status %d (%v), want 422", code, out)
	}

	// roles: a developer cannot use the client API, a client cannot use the console API
	if code, _ := call(t, ts, "GET", "/api/admin/connections", dev, nil); code != 403 {
		t.Fatalf("developer on client API: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "GET", "/api/console/clients", tokA, nil); code != 403 {
		t.Fatalf("client on console API: status %d, want 403", code)
	}

	// developer creates and lists clients
	if code, out := call(t, ts, "POST", "/api/console/clients", dev, map[string]string{"name": "Client C", "email": uniqEmail("c"), "password": "another-pass"}); code != 201 {
		t.Fatalf("create client: status %d, body %v", code, out)
	}

	// the screen works while the client is on
	if code, _ := call(t, ts, "GET", "/station/"+key+"/config", "", nil); code != 200 {
		t.Fatalf("screen config while on: status %d, want 200", code)
	}

	// turn client A off: its sign-in, its dashboard and its screen all stop
	clientAID := int64(0)
	code, list := rawList(t, ts, "/api/console/clients", dev)
	if code != 200 {
		t.Fatalf("list clients: status %d", code)
	}
	for _, c := range list {
		if c["name"] == "Client A" {
			clientAID = int64(c["id"].(float64))
		}
	}
	if clientAID == 0 {
		t.Fatal("Client A not in the list")
	}
	if code, out := call(t, ts, "PUT", fmt.Sprintf("/api/console/clients/%d", clientAID), dev, map[string]any{"name": "Client A", "active": false}); code != 200 {
		t.Fatalf("turn off: status %d, body %v", code, out)
	}
	if code, _ := call(t, ts, "GET", "/api/admin/connections", tokA, nil); code != 403 {
		t.Fatalf("turned-off client on dashboard: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "POST", "/api/login", "", map[string]string{"email": emailA, "password": "correct-horse"}); code != 403 {
		t.Fatalf("turned-off client sign-in: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "GET", "/station/"+key+"/promos", "", nil); code != 403 {
		t.Fatalf("turned-off client screen promos: status %d, want 403", code)
	}

	// a bad or missing token is refused
	if code, _ := call(t, ts, "GET", "/api/admin/connections", "", nil); code != 401 {
		t.Fatalf("no token: status %d, want 401", code)
	}
	if code, _ := call(t, ts, "GET", "/api/admin/connections", tokB+"x", nil); code != 401 {
		t.Fatalf("bad token: status %d, want 401", code)
	}

	// client B still works
	if code, _ := call(t, ts, "GET", "/api/admin/connections", tokB, nil); code != 200 {
		t.Fatalf("client B still on: status %d, want 200", code)
	}
}

// rawList calls a list endpoint and decodes the array body.
func rawList(t *testing.T, ts *httptest.Server, path, token string) (int, []map[string]any) {
	t.Helper()
	req, _ := http.NewRequest("GET", ts.URL+path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out []map[string]any
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func TestClientChangesOwnPassword(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("old-password-1")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("pw")
	if _, err := st.CreateClient(ctx, "Password client", email, hash); err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)

	if code, _ := call(t, ts, "POST", "/api/account/password", tok, map[string]string{"current": "wrong-one", "password": "new-password-1"}); code != 422 {
		t.Fatalf("wrong current password: status %d, want 422", code)
	}
	if code, _ := call(t, ts, "POST", "/api/account/password", tok, map[string]string{"current": "old-password-1", "password": "short"}); code != 422 {
		t.Fatalf("short new password: status %d, want 422", code)
	}
	if code, _ := call(t, ts, "POST", "/api/account/password", tok, map[string]string{"current": "old-password-1", "password": "new-password-1"}); code != 204 {
		t.Fatalf("change password: status %d, want 204", code)
	}
	if code, _ := call(t, ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "old-password-1"}); code != 401 {
		t.Fatalf("old password after change: status %d, want 401", code)
	}
	if code, _ := call(t, ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "new-password-1"}); code != 200 {
		t.Fatalf("new password after change: status %d, want 200", code)
	}
}

// The console address lets in only developers; every other address lets in only clients.
func TestEachAddressLetsInOnlyItsOwnUsers(t *testing.T) {
	ts, st, _ := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	devEmail, clientEmail := uniqEmail("dev"), uniqEmail("cl")
	if err := st.CreateDeveloper(ctx, devEmail, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateClient(ctx, "Address client", clientEmail, hash); err != nil {
		t.Fatal(err)
	}
	login := func(host, email string) int {
		t.Helper()
		b, _ := json.Marshal(map[string]string{"email": email, "password": "correct-horse"})
		req, _ := http.NewRequest("POST", ts.URL+"/api/login", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Host = host
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if code := login("console.test", devEmail); code != 200 {
		t.Fatalf("developer on console address: status %d, want 200", code)
	}
	if code := login("dashboard.test", devEmail); code != 403 {
		t.Fatalf("developer on dashboard address: status %d, want 403", code)
	}
	if code := login("console.test", clientEmail); code != 403 {
		t.Fatalf("client on console address: status %d, want 403", code)
	}
	if code := login("dashboard.test", clientEmail); code != 200 {
		t.Fatalf("client on dashboard address: status %d, want 200", code)
	}
}

func TestUnknownEmailAnswersLikeWrongPassword(t *testing.T) {
	ts, _, _ := setup(t)
	code, out := call(t, ts, "POST", "/api/login", "", map[string]string{"email": uniqEmail("nobody"), "password": "whatever-1"})
	if code != 401 || out["error"] != "Wrong email or password." {
		t.Fatalf("unknown email: status %d, body %v; want 401 with the same message as a wrong password", code, out)
	}
}

func TestClientAddressBehindProxy(t *testing.T) {
	direct := &Server{}
	proxied := &Server{trustProxy: true}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.5:4444"
	r.Header.Set("X-Forwarded-For", "9.9.9.9, 203.0.113.7")

	if got := direct.clientIP(r); got != "10.0.0.5" {
		t.Fatalf("without a proxy: %q, want the connection address 10.0.0.5", got)
	}
	if got := proxied.clientIP(r); got != "203.0.113.7" {
		t.Fatalf("behind a proxy: %q, want the last forwarded address 203.0.113.7", got)
	}
}
