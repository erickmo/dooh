package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"promodisplay/internal/auth"
	"promodisplay/internal/secret"
	"promodisplay/internal/storage"
	"promodisplay/internal/store"
)

const testSecret = "a-test-secret-of-at-least-thirty-two-chars"

// Real file starts. The server sniffs the type from these bytes, not from the type the client sends.
var (
	testPNG  = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 32)...)
	testJPEG = append([]byte{0xff, 0xd8, 0xff, 0xe0}, bytes.Repeat([]byte{0}, 32)...)
	testWEBP = append([]byte("RIFF\x00\x00\x00\x00WEBPVP8 "), bytes.Repeat([]byte{0}, 32)...)
)

// setup gives the test a server on its own empty database, with a Space setup saved and a fake picture store.
// It runs only when TEST_DATABASE_DSN is set (a MariaDB server).
func setup(t *testing.T) (*httptest.Server, *store.Store, *auth.Tokens) {
	t.Helper()
	env := newTestServer(t, true)
	return env.ts, env.st, env.tk
}

// testServer is one running server on its own database, with a fake picture store.
type testServer struct {
	ts   *httptest.Server
	st   *store.Store
	tk   *auth.Tokens
	srv  *Server
	objs *fakeObjects
	dsn  string // its database, for a test that must set a date by hand
}

// newTestServer starts a server on a new empty database. With configured, a Space setup is saved first.
func newTestServer(t *testing.T, configured bool) *testServer {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_DSN to run server tests")
	}
	ctx := context.Background()
	dsn = freshDatabase(t, dsn)
	st, err := store.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	// clients made by tests start unbilled, so their screens stay on; billing tests turn billing on themselves
	if err := st.SetNewClientsBilled(ctx, false); err != nil {
		t.Fatal(err)
	}
	box, err := secret.NewBox(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	tk := auth.NewTokens(testSecret, time.Hour)
	srv, err := New(Options{Store: st, Tokens: tk, Secrets: box, ConsoleHost: "console.test", SiteHost: "site.test", Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		t.Fatal(err)
	}
	objs := &fakeObjects{objects: map[string]string{}}
	srv.newStorage = func(set storage.Settings) (storage.Objects, error) {
		objs.settings = set
		return objs, nil
	}
	if configured {
		sealed, err := box.Seal("test-secret-key")
		if err != nil {
			t.Fatal(err)
		}
		if err := st.SaveStorageSettings(ctx, store.StorageSettings{Endpoint: "https://sgp1.digitaloceanspaces.com", Region: "sgp1", Bucket: "dooh-test", AccessKey: "test-access", SecretEnc: sealed}); err != nil {
			t.Fatal(err)
		}
	}
	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(ts.Close)
	return &testServer{dsn: dsn, ts: ts, st: st, tk: tk, srv: srv, objs: objs}
}

// freshDatabase makes an empty database for one test and drops it at the end. It returns the DSN for that database.
func freshDatabase(t *testing.T, dsn string) string {
	t.Helper()
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("promo_srv_%d", time.Now().UnixNano())
	admin := cfg.Clone()
	admin.DBName = ""
	adminDB, err := sql.Open("mysql", admin.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adminDB.Exec("CREATE DATABASE `" + name + "`"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		adminDB.Exec("DROP DATABASE IF EXISTS `" + name + "`")
		adminDB.Close()
	})
	cfg.DBName = name
	return cfg.FormatDSN()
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

// upload sends a multipart form. A nil picture sends no file.
func upload(t *testing.T, ts *httptest.Server, method, path, token string, fields map[string]string, picture []byte) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if picture != nil {
		fw, err := mw.CreateFormFile("picture", "promo.bin")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(picture); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(method, ts.URL+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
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

// getRaw sends a plain GET with no sign-in and returns the status, headers and body bytes.
func getRaw(t *testing.T, ts *httptest.Server, path string) (int, http.Header, []byte) {
	t.Helper()
	res, err := http.Get(ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, body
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

// makeScreen makes a group and a screen in it, for the signed-in client. It returns the screen id and key.
func makeScreen(t *testing.T, ts *httptest.Server, tok, name string) (int64, string) {
	t.Helper()
	code, out := call(t, ts, "POST", "/api/admin/groups", tok, map[string]string{"name": name + " group"})
	if code != 201 {
		t.Fatalf("create group: status %d, body %v", code, out)
	}
	gid := int64(out["id"].(float64))
	code, out = call(t, ts, "POST", "/api/admin/screens", tok, map[string]any{
		"name": name, "template": "classic", "width": 1920, "height": 1080, "group_id": gid,
		"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6,
	})
	if code != 201 {
		t.Fatalf("create screen: status %d, body %v", code, out)
	}
	return int64(out["id"].(float64)), out["screen_key"].(string)
}

// groupOfScreen returns the group a screen is in, read with the client's session token.
func groupOfScreen(t *testing.T, ts *httptest.Server, tok string, screenID int64) int64 {
	t.Helper()
	code, out := call(t, ts, "GET", fmt.Sprintf("/api/admin/screens/%d", screenID), tok, nil)
	if code != 200 {
		t.Fatalf("read screen %d: status %d, body %v", screenID, code, out)
	}
	return int64(out["group_id"].(float64))
}

// makeToken makes an API token for the signed-in client and returns its value.
func makeToken(t *testing.T, ts *httptest.Server, tok string) string {
	t.Helper()
	code, out := call(t, ts, "POST", "/api/admin/api-tokens", tok, map[string]string{"name": "shop system"})
	if code != 201 {
		t.Fatalf("create token: status %d, body %v", code, out)
	}
	value, ok := out["token"].(string)
	if !ok || len(value) != 64 {
		t.Fatalf("token value = %v, want 64 hex characters", out["token"])
	}
	return value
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
	clientAID, err := st.CreateClient(ctx, "Client A", emailA, hash)
	if err != nil {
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

	// client A makes a group and a screen in it
	code, out := call(t, ts, "POST", "/api/admin/groups", tokA, map[string]string{"name": "A lobby"})
	if code != 201 {
		t.Fatalf("create group: status %d, body %v", code, out)
	}
	groupID := int64(out["id"].(float64))
	code, out = call(t, ts, "POST", "/api/admin/screens", tokA, map[string]any{
		"name": "A screen", "template": "classic", "width": 1920, "height": 1080, "group_id": groupID,
		"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6,
	})
	if code != 201 {
		t.Fatalf("create screen: status %d, body %v", code, out)
	}
	key := out["screen_key"].(string)
	screenID := int64(out["id"].(float64))
	if out["template"] != "classic" || out["group_name"] != "A lobby" || out["screen_path"] != "/screen/"+key+"/" {
		t.Fatalf("screen object = %v", out)
	}

	// client B cannot see, change or use client A's groups and screens
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/admin/groups/%d", groupID), tokB, nil); code != 404 {
		t.Fatalf("B reads A's group: status %d, want 404", code)
	}
	if code, _ := call(t, ts, "PUT", fmt.Sprintf("/api/admin/groups/%d", groupID), tokB, map[string]string{"name": "x"}); code != 404 {
		t.Fatalf("B renames A's group: status %d, want 404", code)
	}
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/admin/screens/%d", screenID), tokB, nil); code != 404 {
		t.Fatalf("B reads A's screen: status %d, want 404", code)
	}
	if code, list := rawList(t, ts, "/api/admin/groups", tokB); code != 200 || len(list) != 0 {
		t.Fatalf("B sees %d groups (status %d), want 0", len(list), code)
	}
	bScreen := map[string]any{"name": "B screen", "template": "classic", "width": 1920, "height": 1080, "group_id": groupID, "slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6}
	if code, out := call(t, ts, "POST", "/api/admin/screens", tokB, bScreen); code != 422 {
		t.Fatalf("B uses A's group: status %d (%v), want 422", code, out)
	}

	// roles: a developer cannot use the client API, a client cannot use the console API
	if code, _ := call(t, ts, "GET", "/api/admin/groups", dev, nil); code != 403 {
		t.Fatalf("developer on client API: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "GET", "/api/console/clients", tokA, nil); code != 403 {
		t.Fatalf("client on console API: status %d, want 403", code)
	}

	// developer creates a client and lists clients, with the group count
	if code, out := call(t, ts, "POST", "/api/console/clients", dev, map[string]string{"name": "Client C", "email": uniqEmail("c"), "password": "another-pass"}); code != 201 {
		t.Fatalf("create client: status %d, body %v", code, out)
	}
	code, list := rawList(t, ts, "/api/console/clients", dev)
	if code != 200 {
		t.Fatalf("list clients: status %d", code)
	}
	found := false
	for _, c := range list {
		if int64(c["id"].(float64)) != clientAID {
			continue
		}
		found = true
		if c["group_count"] != 1.0 || c["screen_count"] != 1.0 {
			t.Fatalf("Client A counts = %v, want group_count 1 and screen_count 1", c)
		}
		if _, ok := c["connection_count"]; ok {
			t.Fatal("console client still has connection_count")
		}
	}
	if !found {
		t.Fatal("Client A not in the list")
	}

	// the screen works while the client is on, and its config uses template
	code, cfg := getRawJSON(t, ts, "/screen/"+key+"/config")
	if code != 200 || cfg["template"] != "classic" {
		t.Fatalf("screen config while on: status %d, body %v; want template classic", code, cfg)
	}

	// turn client A off: its sign-in, its dashboard and its screen all stop
	if code, out := call(t, ts, "PUT", fmt.Sprintf("/api/console/clients/%d", clientAID), dev, map[string]any{"name": "Client A", "active": false}); code != 200 {
		t.Fatalf("turn off: status %d, body %v", code, out)
	}
	if code, _ := call(t, ts, "GET", "/api/admin/groups", tokA, nil); code != 403 {
		t.Fatalf("turned-off client on dashboard: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "POST", "/api/login", "", map[string]string{"email": emailA, "password": "correct-horse"}); code != 403 {
		t.Fatalf("turned-off client sign-in: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "GET", "/screen/"+key+"/promos", "", nil); code != 403 {
		t.Fatalf("turned-off client screen promos: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "GET", "/screen/"+key+"/config", "", nil); code != 403 {
		t.Fatalf("turned-off client screen config: status %d, want 403", code)
	}

	// a bad or missing token is refused
	if code, _ := call(t, ts, "GET", "/api/admin/groups", "", nil); code != 401 {
		t.Fatalf("no token: status %d, want 401", code)
	}
	if code, _ := call(t, ts, "GET", "/api/admin/groups", tokB+"x", nil); code != 401 {
		t.Fatalf("bad token: status %d, want 401", code)
	}

	// client B still works
	if code, _ := rawList(t, ts, "/api/admin/groups", tokB); code != 200 {
		t.Fatalf("client B still on: status %d, want 200", code)
	}
}

// getRawJSON is a plain GET that decodes a JSON object.
func getRawJSON(t *testing.T, ts *httptest.Server, path string) (int, map[string]any) {
	t.Helper()
	code, _, body := getRaw(t, ts, path)
	out := map[string]any{}
	json.Unmarshal(body, &out)
	return code, out
}

func TestGroupDeleteNeedsAnEmptyGroup(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("g")
	if _, err := st.CreateClient(ctx, "Group client", email, hash); err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)

	code, out := call(t, ts, "POST", "/api/admin/groups", tok, map[string]string{"name": "Hall"})
	if code != 201 {
		t.Fatalf("create group: status %d, body %v", code, out)
	}
	gid := int64(out["id"].(float64))
	code, out = call(t, ts, "POST", "/api/admin/screens", tok, map[string]any{
		"name": "Hall screen", "template": "bold", "width": 1920, "height": 1080, "group_id": gid,
		"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6,
	})
	if code != 201 {
		t.Fatalf("create screen: status %d, body %v", code, out)
	}
	sid := int64(out["id"].(float64))

	if code, out := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/groups/%d", gid), tok, nil); code != 409 || out["error"] == nil {
		t.Fatalf("delete group with a screen: status %d, body %v; want 409 with a message", code, out)
	}
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/screens/%d", sid), tok, nil); code != 204 {
		t.Fatalf("delete screen: status %d, want 204", code)
	}
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/groups/%d", gid), tok, nil); code != 204 {
		t.Fatalf("delete empty group: status %d, want 204", code)
	}
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/admin/groups/%d", gid), tok, nil); code != 404 {
		t.Fatalf("deleted group: status %d, want 404", code)
	}
}

func TestTemplatesReplaceDesignsAndConnectionsAreGone(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("tpl")
	if _, err := st.CreateClient(ctx, "Template client", email, hash); err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)

	code, list := rawList(t, ts, "/api/admin/templates", tok)
	if code != 200 || len(list) != 49 {
		t.Fatalf("templates: status %d, %d items; want 49", code, len(list))
	}
	sections := []float64{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 3, 3, 3, 3, 3, 3}
	for i, id := range []string{"classic", "bold", "grid", "hero", "sale", "banner",
		"spotlight", "ticket", "hang-tag", "pinboard", "ribbon", "neon", "doorway", "caution-tape",
		"travel-poster",
		"glass", "bento", "neo-brutal", "minimal", "gradient-photo", "tilt", "stripe-split",
		"prime-time", "seoul", "tokyo", "shibuya", "mega-sale", "gold-reserve", "fresh-table", "idol-stage", "lookbook", "nusantara", "keynote", "led-corner",
		"split",
		"two-side", "two-side-left", "two-side-right", "two-stack", "two-stack-top", "two-stack-bottom",
		"menu-board", "notebook",
		"three-columns", "three-rows", "three-big-left", "three-big-right", "three-big-top", "three-big-bottom"} {
		if list[i]["id"] != id || list[i]["sections"] != sections[i] {
			t.Fatalf("template %d = %v with %v sections, want %s with %v", i, list[i]["id"], list[i]["sections"], id, sections[i])
		}
	}
	if code, _ := call(t, ts, "GET", "/api/admin/designs", tok, nil); code != 404 {
		t.Fatalf("old designs route: status %d, want 404", code)
	}
	if code, _ := call(t, ts, "GET", "/api/admin/connections", tok, nil); code != 404 {
		t.Fatalf("connections route: status %d, want 404", code)
	}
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
	if code, _ := call(t, ts, "POST", "/api/account/password", tok, map[string]string{"current": "old-password-1", "password": "new-password-1"}); code != 200 {
		t.Fatalf("change password: status %d, want 200", code)
	}
	if code, _ := call(t, ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "old-password-1"}); code != 401 {
		t.Fatalf("old password after change: status %d, want 401", code)
	}
	if code, _ := call(t, ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "new-password-1"}); code != 200 {
		t.Fatalf("new password after change: status %d, want 200", code)
	}
}

// A developer changes the console password. This device stays signed in, an older sign-in stops, and the two routes do not mix.
func TestDeveloperChangesOwnPassword(t *testing.T) {
	env := newTestServer(t, false)
	email := uniqEmail("devpw")
	old := developerToken(t, env, email)
	path := "/api/console/account/password"
	time.Sleep(5 * time.Millisecond)

	for _, c := range []struct {
		name, path, token, current, password string
		want                                 int
	}{
		{"no sign-in", path, "", "correct-horse", "new-password-1", 401},
		{"client route", "/api/account/password", old, "correct-horse", "new-password-1", 403},
		{"wrong current password", path, old, "wrong-one", "new-password-1", 422},
		{"short new password", path, old, "correct-horse", "short", 422},
	} {
		if code, _ := call(t, env.ts, "POST", c.path, c.token, map[string]string{"current": c.current, "password": c.password}); code != c.want {
			t.Errorf("%s: status %d, want %d", c.name, code, c.want)
		}
	}
	client, _ := clientToken(t, env, "Password client", uniqEmail("pwclient"))
	if code, _ := call(t, env.ts, "POST", path, client, map[string]string{"current": "correct-horse", "password": "new-password-1"}); code != 403 {
		t.Errorf("a client on the console route: status %d, want 403", code)
	}

	code, out := call(t, env.ts, "POST", path, old, map[string]string{"current": "correct-horse", "password": "new-password-1"})
	fresh, _ := out["token"].(string)
	if code != 200 || fresh == "" {
		t.Fatalf("change password: status %d, token %q", code, fresh)
	}
	if code, _ := call(t, env.ts, "GET", "/api/console/clients", fresh, nil); code != 200 {
		t.Errorf("this device after the change: status %d, want 200", code)
	}
	if code, _ := call(t, env.ts, "GET", "/api/console/clients", old, nil); code != 401 {
		t.Errorf("an older sign-in after the change: status %d, want 401", code)
	}
	st, err := env.st.UserByEmail(context.Background(), email)
	if err != nil || !auth.CheckPassword("new-password-1", st.PasswordHash) || auth.CheckPassword("correct-horse", st.PasswordHash) {
		t.Errorf("the new password was not saved: %v", err)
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
	if code != 401 || out["error"] != wrongLoginMessage {
		t.Fatalf("unknown email: status %d, body %v; want 401 with the same message as a wrong password", code, out)
	}
}

func TestContentAPIAccess(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	emailA, emailB, emailC := uniqEmail("a"), uniqEmail("b"), uniqEmail("c")
	if _, err := st.CreateClient(ctx, "Client A", emailA, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateClient(ctx, "Client B", emailB, hash); err != nil {
		t.Fatal(err)
	}
	cidC, err := st.CreateClient(ctx, "Client C", emailC, hash)
	if err != nil {
		t.Fatal(err)
	}
	tokA, tokB, tokC := tokenFor(t, st, tk, emailA), tokenFor(t, st, tk, emailB), tokenFor(t, st, tk, emailC)
	sA, _ := makeScreen(t, ts, tokA, "A screen")
	sC, _ := makeScreen(t, ts, tokC, "C screen")
	gA, gC := groupOfScreen(t, ts, tokA, sA), groupOfScreen(t, ts, tokC, sC)
	apiA, apiB, apiC := makeToken(t, ts, tokA), makeToken(t, ts, tokB), makeToken(t, ts, tokC)

	// a content of A, to try from B
	code, out := upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gA), apiA, map[string]string{"name": "Shoes", "price": "1000"}, testPNG)
	if code != 201 {
		t.Fatalf("create content: status %d, body %v", code, out)
	}
	contentA := int64(out["id"].(float64))

	// no token, and a token that is not known, are both 401
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/v1/groups/%d/contents", gA), "", nil); code != 401 {
		t.Fatalf("no token: status %d, want 401", code)
	}
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/v1/groups/%d/contents", gA), "not-a-token", nil); code != 401 {
		t.Fatalf("unknown token: status %d, want 401", code)
	}
	// a session sign-in is not an API token
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/v1/groups/%d/contents", gA), tokA, nil); code != 401 {
		t.Fatalf("session token on the content API: status %d, want 401", code)
	}

	// client B cannot reach A's screen or content: 404 with the same text as a missing one
	code, out = call(t, ts, "GET", fmt.Sprintf("/api/v1/groups/%d/contents", gA), apiB, nil)
	if code != 404 || out["error"] != "Not found" {
		t.Fatalf("B lists A's contents: status %d, body %v; want 404 Not found", code, out)
	}
	code, out = upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gA), apiB, map[string]string{"name": "Hat", "price": "5"}, testPNG)
	if code != 404 || out["error"] != "Not found" {
		t.Fatalf("B adds to A's screen: status %d, body %v; want 404", code, out)
	}
	code, out = upload(t, ts, "PUT", fmt.Sprintf("/api/v1/contents/%d", contentA), apiB, map[string]string{"name": "Hat"}, nil)
	if code != 404 || out["error"] != "Not found" {
		t.Fatalf("B changes A's content: status %d, body %v; want 404", code, out)
	}
	if code, out := call(t, ts, "DELETE", fmt.Sprintf("/api/v1/contents/%d", contentA), apiB, nil); code != 404 || out["error"] != "Not found" {
		t.Fatalf("B deletes A's content: status %d, body %v; want 404", code, out)
	}
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/v1/groups/%d/contents", gA), apiA, nil); code != 200 {
		t.Fatalf("A lists its own contents: status %d, want 200", code)
	}

	// a turned-off client's token is 403
	if err := st.UpdateClient(ctx, cidC, "Client C", false); err != nil {
		t.Fatal(err)
	}
	if code, out := call(t, ts, "GET", fmt.Sprintf("/api/v1/groups/%d/contents", gC), apiC, nil); code != 403 || out["error"] != "This client is turned off." {
		t.Fatalf("turned-off client token: status %d, body %v; want 403", code, out)
	}

	// using a token records when it was last used
	code, list := rawList(t, ts, "/api/admin/api-tokens", tokA)
	if code != 200 || len(list) != 1 || list[0]["last_used_at"] == nil {
		t.Fatalf("A's token list = %v (status %d); want one token with last_used_at set", list, code)
	}
	if _, ok := list[0]["token"]; ok {
		t.Fatal("token list shows the token value")
	}

	// revoking the token stops it at once
	if code, _ := call(t, ts, "DELETE", "/api/admin/api-tokens/0", tokA, nil); code != 404 {
		t.Fatalf("revoke a token that does not exist: status %d, want 404", code)
	}
	code, list = rawList(t, ts, "/api/admin/api-tokens", tokA)
	tokenID := int64(list[0]["id"].(float64))
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/api-tokens/%d", tokenID), tokB, nil); code != 404 {
		t.Fatalf("B revokes A's token: status %d, want 404", code)
	}
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/api-tokens/%d", tokenID), tokA, nil); code != 204 {
		t.Fatalf("A revokes its token: status %d, want 204", code)
	}
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/v1/groups/%d/contents", gA), apiA, nil); code != 401 {
		t.Fatalf("revoked token: status %d, want 401", code)
	}
}

func TestContentLifecycle(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("life")
	_, err = st.CreateClient(ctx, "Life client", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	// every client is capped at its free screens; this one buys room for the screens it makes
	tok := tokenFor(t, st, tk, email)
	api := makeToken(t, ts, tok)
	sid, key := makeScreen(t, ts, tok, "Lobby screen")
	gid := groupOfScreen(t, ts, tok, sid)
	_, key2 := makeScreen(t, ts, tok, "Second screen")

	// create with every field and a PNG
	code, out := upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api, map[string]string{
		"name": "Shoes", "promo_title": "Weekend sale", "price": "150000", "old_price": "200000", "currency": "IDR",
		"promo_start": "2026-12-01T09:30", "promo_end": "2026-12-31T18:00", "discount_percent": "25",
	}, testPNG)
	if code != 201 {
		t.Fatalf("create content: status %d, body %v", code, out)
	}
	cid := int64(out["id"].(float64))
	picPath := fmt.Sprintf("/screen/%s/picture/%d", key, cid)
	if _, has := out["picture"]; has || out["promo_start"] != "2026-12-01T09:30" || out["promo_end"] != "2026-12-31T18:00" || out["old_price"] != 200000.0 || out["group_id"] != float64(gid) {
		t.Fatalf("content object = %v; want no picture path (screens get it in promos), the dates, and group_id", out)
	}

	// the picture is a 302 to a signed link, and the link is never cached
	pcode, hdr := getNoRedirect(t, ts, picPath)
	firstLink := hdr.Get("Location")
	if pcode != 302 || !strings.HasPrefix(firstLink, "https://spaces.example/") || hdr.Get("Cache-Control") != "no-store" {
		t.Fatalf("picture: status %d, location %q, cache %q; want 302 to a signed link, no-store", pcode, firstLink, hdr.Get("Cache-Control"))
	}
	// the same picture id under another screen is not found
	if pcode, _, _ := getRaw(t, ts, fmt.Sprintf("/screen/%s/picture/%d", key2, cid)); pcode != 404 {
		t.Fatalf("picture under another screen: status %d, want 404", pcode)
	}
	// the screen's promo list has it, with the picture path
	pcode, _, body := getRaw(t, ts, "/screen/"+key+"/promos")
	var promos struct {
		Promos []map[string]any `json:"promos"`
	}
	json.Unmarshal(body, &promos)
	if pcode != 200 || len(promos.Promos) != 1 || !strings.HasPrefix(fmt.Sprint(promos.Promos[0]["picture"]), picPath) || promos.Promos[0]["promo_title"] != "Weekend sale" {
		t.Fatalf("promos = status %d, %s", pcode, body)
	}

	// an update that sends only the title keeps the name and the picture
	code, out = upload(t, ts, "PUT", fmt.Sprintf("/api/v1/contents/%d", cid), api, map[string]string{"promo_title": "Mid-season"}, nil)
	if code != 200 || out["promo_title"] != "Mid-season" || out["name"] != "Shoes" {
		t.Fatalf("title-only update: status %d, body %v", code, out)
	}
	if _, hdr := getNoRedirect(t, ts, picPath); hdr.Get("Location") != firstLink {
		t.Fatal("picture link changed after a title-only update")
	}
	// a new WebP picture replaces the old one
	if code, out := upload(t, ts, "PUT", fmt.Sprintf("/api/v1/contents/%d", cid), api, map[string]string{}, testWEBP); code != 200 {
		t.Fatalf("replace picture: status %d, body %v", code, out)
	}
	if _, hdr := getNoRedirect(t, ts, picPath); hdr.Get("Location") == firstLink {
		t.Fatal("picture link did not change after a replace")
	}
	// an end date before the saved start date is refused, even when only the end is sent
	if code, out := upload(t, ts, "PUT", fmt.Sprintf("/api/v1/contents/%d", cid), api, map[string]string{"promo_end": "2026-11-30"}, nil); code != 400 || !strings.Contains(fmt.Sprint(out["error"]), "promo_end") {
		t.Fatalf("end before saved start: status %d, body %v", code, out)
	}

	// a second content with only the required fields gets the defaults; the list is oldest first
	code, out = upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api, map[string]string{"name": "Hat", "price": "0"}, testJPEG)
	if code != 201 || out["currency"] != "IDR" || out["old_price"] != 0.0 || out["promo_start"] != nil || out["discount_percent"] != 0.0 {
		t.Fatalf("defaults: status %d, body %v", code, out)
	}
	code, list := rawList(t, ts, fmt.Sprintf("/api/v1/groups/%d/contents", gid), api)
	if code != 200 || len(list) != 2 || list[0]["id"] != float64(cid) || list[1]["name"] != "Hat" {
		t.Fatalf("content list = %v (status %d); want two, oldest first", list, code)
	}

	// delete the first content
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/v1/contents/%d", cid), api, nil); code != 204 {
		t.Fatalf("delete content: status %d, want 204", code)
	}
	if _, list := rawList(t, ts, fmt.Sprintf("/api/v1/groups/%d/contents", gid), api); len(list) != 1 {
		t.Fatalf("contents after delete = %d, want 1", len(list))
	}
	if pcode, _, _ := getRaw(t, ts, picPath); pcode != 404 {
		t.Fatalf("picture after delete: status %d, want 404", pcode)
	}
}

func TestUploadValidation(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("up")
	if _, err := st.CreateClient(ctx, "Upload client", email, hash); err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)
	api := makeToken(t, ts, tok)
	sid, _ := makeScreen(t, ts, tok, "Upload screen")
	gid := groupOfScreen(t, ts, tok, sid)
	path := fmt.Sprintf("/api/v1/groups/%d/contents", gid)

	valid := map[string]string{"name": "Shoes", "price": "1000"}
	with := func(kv ...string) map[string]string {
		m := map[string]string{}
		for k, v := range valid {
			m[k] = v
		}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	tooBig := append(append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, maxPicture)...), 0)

	cases := []struct {
		name    string
		fields  map[string]string
		picture []byte
		field   string
	}{
		{"no picture on create", valid, nil, "picture"},
		{"text sent as a jpeg", valid, []byte("hello, this is not a picture"), "picture"},
		{"gif is not allowed", valid, []byte("GIF89a................"), "picture"},
		{"picture over 5 MB", valid, tooBig, "picture"},
		{"end before start", with("promo_start", "2026-12-10", "promo_end", "2026-12-01"), testPNG, "promo_end"},
		{"end time before start time", with("promo_start", "2026-12-10T10:00", "promo_end", "2026-12-10T09:00"), testPNG, "promo_end"},
		{"bad time", with("promo_start", "2026-12-10T25:00"), testPNG, "promo_start"},
		{"price not a number", with("price", "abc"), testPNG, "price"},
		{"price NaN", with("price", "NaN"), testPNG, "price"},
		{"price too big", with("price", "1000000000"), testPNG, "price"},
		{"empty name", with("name", ""), testPNG, "name"},
		{"lower case currency", with("currency", "idr"), testPNG, "currency"},
		{"discount over 100", with("discount_percent", "101"), testPNG, "discount_percent"},
		{"bad date", with("promo_start", "2026-02-30"), testPNG, "promo_start"},
	}
	for _, c := range cases {
		code, out := upload(t, ts, "POST", path, api, c.fields, c.picture)
		if code != 400 || !strings.Contains(fmt.Sprint(out["error"]), c.field) {
			t.Errorf("%s: status %d, body %v; want 400 naming %q", c.name, code, out, c.field)
		}
	}
	if _, list := rawList(t, ts, path, api); len(list) != 0 {
		t.Fatalf("refused uploads left %d contents, want 0", len(list))
	}
}

func TestUnknownScreenPictureIsNotFound(t *testing.T) {
	ts, _, _ := setup(t)
	if code, _, _ := getRaw(t, ts, "/screen/no-such-key/picture/1"); code != 404 {
		t.Fatalf("unknown screen picture: status %d, want 404", code)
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

// TestScreensInheritGroupSettingsOrKeepTheirOwn: a screen with "use group settings" on shows its group's layout and
// timing, follows later group changes, and goes back to its own values when the setting is off.
func TestScreensInheritGroupSettingsOrKeepTheirOwn(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("inherit")
	if _, err := st.CreateClient(ctx, "Inherit client", email, hash); err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)

	if code, out := call(t, ts, "POST", "/api/admin/groups", tok, map[string]any{"name": "Vintage", "template": "vintage-noir"}); code != 422 || out["error"] != "Pick a template." {
		t.Fatalf("group with an unknown template: status %d, body %v; want 422 Pick a template.", code, out)
	}
	code, out := call(t, ts, "POST", "/api/admin/groups", tok, map[string]any{"name": "Hall", "template": "bold", "slide_seconds": 7, "refresh_seconds": 120, "items_per_page": 6})
	if code != 201 {
		t.Fatalf("create group: status %d, body %v", code, out)
	}
	gid := int64(out["id"].(float64))
	screen := func(inherit bool) map[string]any {
		return map[string]any{"name": "Lobby", "template": "grid", "width": 1920, "height": 1080, "group_id": gid,
			"slide_seconds": 9, "refresh_seconds": 60, "items_per_page": 4, "use_group_settings": inherit}
	}
	code, out = call(t, ts, "POST", "/api/admin/screens", tok, screen(false))
	if code != 201 {
		t.Fatalf("create screen: status %d, body %v", code, out)
	}
	sid := int64(out["id"].(float64))
	key := out["screen_key"].(string)
	check := func(why, template string, slide, refresh, items float64) {
		t.Helper()
		code, cfg := getRawJSON(t, ts, "/screen/"+key+"/config")
		if code != 200 || cfg["template"] != template || cfg["slide_seconds"] != slide || cfg["refresh_seconds"] != refresh || cfg["items_per_page"] != items {
			t.Fatalf("%s: config = %d %v; want %s %v/%v/%v", why, code, cfg, template, slide, refresh, items)
		}
	}
	templateCount := func(id string) float64 {
		t.Helper()
		_, list := rawList(t, ts, "/api/admin/templates", tok)
		for _, row := range list {
			if row["id"] == id {
				return row["screen_count"].(float64)
			}
		}
		t.Fatalf("template %s not listed", id)
		return 0
	}

	check("own settings", "grid", 9, 60, 4)
	if code, out := call(t, ts, "PUT", fmt.Sprintf("/api/admin/screens/%d", sid), tok, screen(true)); code != 200 {
		t.Fatalf("switch on: status %d, body %v", code, out)
	}
	check("inherits the group", "bold", 7, 120, 6)
	// the screen's own settings are kept while it inherits: the reply still shows them
	if code, out := call(t, ts, "GET", fmt.Sprintf("/api/admin/screens/%d", sid), tok, nil); code != 200 {
		t.Fatalf("read screen: status %d, body %v", code, out)
	} else if own, _ := out["own_settings"].(map[string]any); own["template"] != "grid" || own["slide_seconds"] != 9.0 || own["refresh_seconds"] != 60.0 || own["items_per_page"] != 4.0 {
		t.Fatalf("own settings while inheriting = %v; want grid 9/60/4", out["own_settings"])
	}
	if templateCount("bold") != 1 || templateCount("grid") != 0 {
		t.Fatal("templates page does not count the inherited template")
	}

	if code, out := call(t, ts, "PUT", fmt.Sprintf("/api/admin/groups/%d", gid), tok, map[string]any{"name": "Hall", "template": "classic", "slide_seconds": 12, "refresh_seconds": 120, "items_per_page": 6}); code != 200 {
		t.Fatalf("change group: status %d, body %v", code, out)
	}
	check("a group change reaches the inheriting screen", "classic", 12, 120, 6)

	if code, out := call(t, ts, "PUT", fmt.Sprintf("/api/admin/screens/%d", sid), tok, screen(false)); code != 200 {
		t.Fatalf("switch off: status %d, body %v", code, out)
	}
	check("switching off brings back the screen's own settings", "grid", 9, 60, 4)
	if templateCount("grid") != 1 || templateCount("classic") != 0 {
		t.Fatal("templates page does not count the screen's own template after switching off")
	}
}

// TestGroupContentsShowOnEveryScreenOfTheGroup: a group's promos show on each of its screens, each with a picture path
// on that screen's address. A screen in another group does not get them.
func TestGroupContentsShowOnEveryScreenOfTheGroup(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("shared")
	_, err = st.CreateClient(ctx, "Shared client", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	// every client is capped at its free screens; this one buys room for the screens it makes
	tok := tokenFor(t, st, tk, email)
	api := makeToken(t, ts, tok)

	code, out := call(t, ts, "POST", "/api/admin/groups", tok, map[string]any{"name": "Hall"})
	if code != 201 {
		t.Fatalf("create group: status %d, body %v", code, out)
	}
	gid := int64(out["id"].(float64))
	sized := func(gid int64, name string) (int64, string) {
		t.Helper()
		code, out := call(t, ts, "POST", "/api/admin/screens", tok, map[string]any{
			"name": name, "template": "classic", "width": 1920, "height": 1080, "group_id": gid,
			"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6})
		if code != 201 {
			t.Fatalf("create screen: status %d, body %v", code, out)
		}
		return int64(out["id"].(float64)), out["screen_key"].(string)
	}
	_, key1 := sized(gid, "Entrance")
	_, key2 := sized(gid, "Lift lobby")
	_, otherKey := makeScreen(t, ts, tok, "Other hall")

	code, out = upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api, map[string]string{"name": "Shoes", "price": "1000"}, testPNG)
	if code != 201 {
		t.Fatalf("create content: status %d, body %v", code, out)
	}
	cid := int64(out["id"].(float64))

	for _, key := range []string{key1, key2} {
		_, promos := getRawJSON(t, ts, "/screen/"+key+"/promos")
		list, _ := promos["promos"].([]any)
		if len(list) != 1 || !strings.HasPrefix(fmt.Sprint(list[0].(map[string]any)["picture"]), fmt.Sprintf("/screen/%s/picture/%d", key, cid)) {
			t.Fatalf("promos for %s = %v; want the group's one promo with a picture path on that screen", key, promos)
		}
	}
	if _, promos := getRawJSON(t, ts, "/screen/"+otherKey+"/promos"); len(promos["promos"].([]any)) != 0 {
		t.Fatalf("another group's screen shows the promo: %v", promos)
	}
	if _, list := rawList(t, ts, fmt.Sprintf("/api/admin/groups/%d/contents", gid), tok); len(list) != 1 || list[0]["picture"] != nil {
		t.Fatalf("dashboard list of the group = %v; want one promo and no picture path", list)
	}
}

// TestDashboardContentRoutesAreScoped: the dashboard's content routes give another client's session "Not found", and
// the owner's session can change and delete its own promo slide.
func TestDashboardContentRoutesAreScoped(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	emailA, emailB := uniqEmail("scopeA"), uniqEmail("scopeB")
	if _, err := st.CreateClient(ctx, "Scope A", emailA, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateClient(ctx, "Scope B", emailB, hash); err != nil {
		t.Fatal(err)
	}
	tokA, tokB := tokenFor(t, st, tk, emailA), tokenFor(t, st, tk, emailB)

	code, out := call(t, ts, "POST", "/api/admin/groups", tokA, map[string]any{"name": "A hall"})
	if code != 201 {
		t.Fatalf("create group: status %d, body %v", code, out)
	}
	gid := int64(out["id"].(float64))
	code, out = upload(t, ts, "POST", fmt.Sprintf("/api/admin/groups/%d/contents", gid), tokA, map[string]string{"name": "Shoes", "price": "1000"}, testPNG)
	if code != 201 {
		t.Fatalf("A creates a promo slide: status %d, body %v", code, out)
	}
	cid := int64(out["id"].(float64))

	if code, out := upload(t, ts, "POST", fmt.Sprintf("/api/admin/groups/%d/contents", gid), tokB, map[string]string{"name": "Hat", "price": "5"}, testPNG); code != 404 || out["error"] != "Not found" {
		t.Fatalf("B adds to A's group: status %d, body %v; want 404 Not found", code, out)
	}
	if code, out := call(t, ts, "GET", fmt.Sprintf("/api/admin/groups/%d/contents", gid), tokB, nil); code != 404 || out["error"] != "Not found" {
		t.Fatalf("B lists A's group: status %d, body %v; want 404 Not found", code, out)
	}
	if code, out := upload(t, ts, "PUT", fmt.Sprintf("/api/admin/contents/%d", cid), tokB, map[string]string{"name": "Hat"}, nil); code != 404 || out["error"] != "Not found" {
		t.Fatalf("B changes A's promo slide: status %d, body %v; want 404 Not found", code, out)
	}
	if code, out := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/contents/%d", cid), tokB, nil); code != 404 || out["error"] != "Not found" {
		t.Fatalf("B deletes A's promo slide: status %d, body %v; want 404 Not found", code, out)
	}
	if _, list := rawList(t, ts, fmt.Sprintf("/api/admin/groups/%d/contents", gid), tokA); len(list) != 1 {
		t.Fatalf("A's promo slides after B's attempts = %d, want 1", len(list))
	}

	if code, out := upload(t, ts, "PUT", fmt.Sprintf("/api/admin/contents/%d", cid), tokA, map[string]string{"promo_title": "Sale"}, nil); code != 200 {
		t.Fatalf("A changes its promo slide: status %d, body %v", code, out)
	}
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/contents/%d", cid), tokA, nil); code != 204 {
		t.Fatalf("A deletes its promo slide: status %d, want 204", code)
	}
}

func TestBannersAndTimeSettings(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("banner")
	if _, err := st.CreateClient(ctx, "Banner client", email, hash); err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)
	api := makeToken(t, ts, tok)
	sid, key := makeScreen(t, ts, tok, "Banner screen")
	gid := groupOfScreen(t, ts, tok, sid)
	path := fmt.Sprintf("/api/v1/groups/%d/contents", gid)

	// a banner needs no picture and no price
	code, banner := upload(t, ts, "POST", path, api, map[string]string{
		"kind": "banner", "name": "Grand opening", "caption": "Open from 10:00", "banner_format": "strip", "banner_position": "bottom",
	}, nil)
	if code != 201 || banner["kind"] != "banner" || banner["caption"] != "Open from 10:00" || banner["banner_format"] != "strip" || banner["banner_position"] != "bottom" {
		t.Fatalf("create banner: status %d, body %v", code, banner)
	}
	// a promo keeps its picture rule and takes the time settings
	code, promo := upload(t, ts, "POST", path, api, map[string]string{
		"name": "Shoes", "price": "150000", "promo_start": "2026-12-01T10:00", "show_time": "true", "time_zone": "Asia/Makassar",
	}, testPNG)
	if code != 201 || promo["kind"] != "promo" || promo["show_time"] != true || promo["time_zone"] != "Asia/Makassar" || promo["promo_start"] != "2026-12-01T10:00" {
		t.Fatalf("create promo: status %d, body %v", code, promo)
	}
	// the defaults: a promo shows the day only, in Jakarta time
	code, plain := upload(t, ts, "POST", path, api, map[string]string{"name": "Hat", "price": "5"}, testPNG)
	if code != 201 || plain["show_time"] != false || plain["time_zone"] != "Asia/Jakarta" {
		t.Fatalf("create plain promo: status %d, body %v", code, plain)
	}

	// a slide that starts later is not on the screen yet: only its dates decide, so this one stays hidden
	code, later := upload(t, ts, "POST", path, api, map[string]string{"name": "Coming soon", "price": "7", "promo_start": "2099-01-01T10:00"}, testPNG)
	if code != 201 {
		t.Fatalf("create later promo: status %d, body %v", code, later)
	}

	// the screen gets the banner with no picture, and each promo with its time setting
	_, screen := getRawJSON(t, ts, "/screen/"+key+"/promos")
	list, _ := screen["promos"].([]any)
	if len(list) != 3 {
		t.Fatalf("screen promos = %v; want the banner and two promos", screen)
	}
	for _, item := range list {
		m := item.(map[string]any)
		if m["kind"] == "banner" && m["picture"] != nil {
			t.Fatalf("banner on the screen has a picture: %v", m)
		}
	}

	// a change to a banner's caption is saved; its kind does not change
	code, out := upload(t, ts, "PUT", fmt.Sprintf("/api/v1/contents/%d", int64(banner["id"].(float64))), api, map[string]string{"caption": "Open all day", "kind": "promo"}, nil)
	if code != 200 || out["caption"] != "Open all day" || out["kind"] != "banner" {
		t.Fatalf("update banner: status %d, body %v", code, out)
	}

	// bad values are refused, and each message names the field that is wrong
	bad := []struct {
		name    string
		fields  map[string]string
		picture []byte
		field   string
	}{
		{"unknown kind", map[string]string{"kind": "video", "name": "x"}, nil, "kind"},
		{"banner with nothing to show", map[string]string{"kind": "banner"}, nil, "banner"},
		{"banner size", map[string]string{"kind": "banner", "name": "x", "banner_format": "huge"}, nil, "banner_format"},
		{"banner position", map[string]string{"kind": "banner", "name": "x", "banner_position": "middle"}, nil, "banner_position"},
		{"banner caption too long", map[string]string{"kind": "banner", "name": "x", "caption": strings.Repeat("a", 201)}, nil, "caption"},
		{"time zone", map[string]string{"name": "x", "price": "1", "time_zone": "UTC"}, testPNG, "time_zone"},
		{"show time", map[string]string{"name": "x", "price": "1", "show_time": "yes"}, testPNG, "show_time"},
		{"promo without a picture", map[string]string{"name": "x", "price": "1"}, nil, "picture"},
	}
	for _, c := range bad {
		code, out := upload(t, ts, "POST", path, api, c.fields, c.picture)
		if code != 400 || !strings.Contains(fmt.Sprint(out["error"]), c.field) {
			t.Errorf("%s: status %d, body %v; want 400 naming %q", c.name, code, out, c.field)
		}
	}
}
