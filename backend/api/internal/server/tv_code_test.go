package server

import (
	"context"
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"promodisplay/internal/auth"
	"promodisplay/internal/store"
)

var sixDigitCode = regexp.MustCompile(`^[0-9]{6}$`)

// tvClient makes a client with one group and one screen through the API. It returns the owner's token, the screen
// id and the screen key.
func tvClient(t *testing.T, ts *httptest.Server, st *store.Store, tk *auth.Tokens, name string) (string, int64, string) {
	t.Helper()
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("tv")
	_, err = st.CreateClient(ctx, name, email, hash)
	if err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)
	code, out := call(t, ts, "POST", "/api/admin/groups", tok, map[string]any{"name": "Hall"})
	if code != 201 {
		t.Fatalf("create group: status %d, body %v", code, out)
	}
	code, out = call(t, ts, "POST", "/api/admin/screens", tok, map[string]any{
		"name": "Entrance", "template": "classic", "width": 1920, "height": 1080, "group_id": int64(out["id"].(float64)),
		"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6})
	if code != 201 {
		t.Fatalf("create screen: status %d, body %v", code, out)
	}
	return tok, int64(out["id"].(float64)), out["screen_key"].(string)
}

// newCode asks for a TV code for a screen and returns it.
func newCode(t *testing.T, ts *httptest.Server, tok string, screenID int64) string {
	t.Helper()
	code, out := call(t, ts, "POST", fmt.Sprintf("/api/admin/screens/%d/tv-code", screenID), tok, nil)
	tv, _ := out["code"].(string)
	if code != 201 || !sixDigitCode.MatchString(tv) || out["minutes"] != float64(store.TVCodeMinutes) || out["expires_at"] == nil {
		t.Fatalf("new TV code: status %d, body %v; want 201 with six digits, minutes and expires_at", code, out)
	}
	return tv
}

// The dashboard makes a code for a screen; the TV sends it and gets the screen's address. The code works once,
// and a newer code replaces it.
func TestTVCodeOpensTheScreen(t *testing.T) {
	ts, st, tk := setup(t)
	tok, screenID, key := tvClient(t, ts, st, tk, "TV client")

	tv := newCode(t, ts, tok, screenID)
	// spaces typed between the digits are fine: the dashboard shows the code as "123 456"
	code, out := call(t, ts, "POST", "/api/tv-code", "", map[string]string{"code": tv[:3] + " " + tv[3:]})
	if code != 200 || out["path"] != "/screen/"+key+"/" {
		t.Fatalf("use TV code: status %d, body %v; want 200 with the screen path", code, out)
	}
	if code, _, _ := getRaw(t, ts, out["path"].(string)); code != 200 {
		t.Fatalf("the path from the code: status %d, want the screen page", code)
	}
	if code, out := call(t, ts, "POST", "/api/tv-code", "", map[string]string{"code": tv}); code != 404 {
		t.Fatalf("second use of a code: status %d, body %v; want 404", code, out)
	}

	old := newCode(t, ts, tok, screenID)
	fresh := newCode(t, ts, tok, screenID)
	if code, _ := call(t, ts, "POST", "/api/tv-code", "", map[string]string{"code": old}); code != 404 && old != fresh {
		t.Fatalf("a replaced code: status %d, want 404", code)
	}
	if code, out := call(t, ts, "POST", "/api/tv-code", "", map[string]string{"code": fresh}); code != 200 || out["path"] != "/screen/"+key+"/" {
		t.Fatalf("the newest code: status %d, body %v; want 200 with the screen path", code, out)
	}
}

// Only the owner and editors of the screen's client can make a code. A code that is not six digits is refused
// before the database is asked.
func TestTVCodeGuards(t *testing.T) {
	ts, st, tk := setup(t)
	ownerA, screenA, _ := tvClient(t, ts, st, tk, "TV client A")
	ownerB, _, _ := tvClient(t, ts, st, tk, "TV client B")

	if code, out := call(t, ts, "POST", fmt.Sprintf("/api/admin/screens/%d/tv-code", screenA), ownerB, nil); code != 404 {
		t.Fatalf("code for another client's screen: status %d, body %v; want 404", code, out)
	}
	if code, _ := call(t, ts, "POST", fmt.Sprintf("/api/admin/screens/%d/tv-code", screenA), "", nil); code != 401 {
		t.Fatalf("code without a sign-in: status %d, want 401", code)
	}

	viewerEmail, editorEmail := uniqEmail("tv-viewer"), uniqEmail("tv-editor")
	for email, role := range map[string]string{viewerEmail: "viewer", editorEmail: "editor"} {
		if code, out := call(t, ts, "POST", "/api/admin/team", ownerA, map[string]string{"email": email, "password": "member-pass-1", "role": role}); code != 201 {
			t.Fatalf("add %s: status %d, body %v", role, code, out)
		}
	}
	if code, _ := call(t, ts, "POST", fmt.Sprintf("/api/admin/screens/%d/tv-code", screenA), tokenFor(t, st, tk, viewerEmail), nil); code != 403 {
		t.Fatalf("code as a viewer: status %d, want 403", code)
	}
	newCode(t, ts, tokenFor(t, st, tk, editorEmail), screenA)

	for _, bad := range []string{"", "12345", "1234567", "12ab56", "１２３４５６"} {
		if code, out := call(t, ts, "POST", "/api/tv-code", "", map[string]string{"code": bad}); code != 422 {
			t.Fatalf("code %q: status %d, body %v; want 422", bad, code, out)
		}
	}
	if code, out := call(t, ts, "POST", "/api/tv-code", "", map[string]string{"code": "000000"}); code != 404 {
		t.Fatalf("a well-formed code with no live match: status %d, body %v; want 404", code, out)
	}
}

// The limit counts an IPv6 visitor by its /64 block, so one line cannot get new tries by changing its address.
func TestVisitorBlock(t *testing.T) {
	if got := visitorBlock("203.0.113.7"); got != "203.0.113.7" {
		t.Fatalf("IPv4 = %q, want it unchanged", got)
	}
	a, b := visitorBlock("2001:db8:1:2:aaaa::1"), visitorBlock("2001:db8:1:2:bbbb::2")
	if a != b || a != "2001:db8:1:2::/64" {
		t.Fatalf("two addresses of one /64 = %q and %q, want both 2001:db8:1:2::/64", a, b)
	}
	if other := visitorBlock("2001:db8:1:3::1"); other == a {
		t.Fatalf("an address of another /64 got the same key %q", other)
	}
	if got := visitorBlock("::ffff:203.0.113.7"); got != "::ffff:203.0.113.7" {
		t.Fatalf("IPv4 written as IPv6 = %q, want it unchanged", got)
	}
	if got := visitorBlock("not an address"); got != "not an address" {
		t.Fatalf("unreadable address = %q, want it unchanged", got)
	}
}

// One visitor address gets tvCodeTriesPerHour tries an hour, so the six digits cannot be guessed by trying them all.
func TestTVCodeTriesAreLimited(t *testing.T) {
	ts, st, tk := setup(t)
	tok, screenID, _ := tvClient(t, ts, st, tk, "TV limit client")
	tv := newCode(t, ts, tok, screenID)

	wrong := "000001"
	if wrong == tv {
		wrong = "000002"
	}
	for i := 0; i < tvCodeTriesPerHour; i++ {
		if code, out := call(t, ts, "POST", "/api/tv-code", "", map[string]string{"code": wrong}); code != 404 {
			t.Fatalf("wrong try %d: status %d, body %v; want 404", i+1, code, out)
		}
	}
	// past the limit even the right code is refused, and it is not used up
	if code, out := call(t, ts, "POST", "/api/tv-code", "", map[string]string{"code": tv}); code != 429 {
		t.Fatalf("try past the limit: status %d, body %v; want 429", code, out)
	}
}

// The page a TV opens to type its code is public and loads its own script only.
func TestTVPage(t *testing.T) {
	ts, _, _ := setup(t)
	code, head, body := getRaw(t, ts, "/tv")
	if code != 200 || !strings.HasPrefix(head.Get("Content-Type"), "text/html") || !strings.Contains(string(body), "/player/tv.js") {
		t.Fatalf("/tv: status %d, type %q; want an HTML page that loads /player/tv.js", code, head.Get("Content-Type"))
	}
	if csp := head.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") {
		t.Fatalf("/tv Content-Security-Policy = %q; want default-src 'none'", csp)
	}
	// the brand font comes from this server, so the policy has to let it in
	if csp := head.Get("Content-Security-Policy"); !strings.Contains(csp, "font-src 'self'") || !strings.Contains(string(body), "/site/font.woff2") {
		t.Fatalf("/tv: the page uses /site/font.woff2 and Content-Security-Policy = %q; want font-src 'self'", csp)
	}
	if code, _, _ := getRaw(t, ts, "/site/font.woff2"); code != 200 {
		t.Fatalf("/site/font.woff2: status %d, want 200", code)
	}
	if code, _, _ := getRaw(t, ts, "/player/tv.js"); code != 200 {
		t.Fatalf("/player/tv.js: status %d, want 200", code)
	}
}
