package server

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// TestQRLinkRules: a QR code needs a web link when it is on; a typed link must start with http:// or https://.
func TestQRLinkRules(t *testing.T) {
	cases := []struct {
		name string
		on   bool
		link string
		want string // "" when the link is fine
	}{
		{"off and empty", false, "", ""},
		{"on and empty", true, "  ", "Type the link for the QR code, or turn the QR code off."},
		{"https", true, "https://example.com/promo", ""},
		{"http with spaces around", true, "  http://example.com  ", ""},
		{"no scheme", true, "example.com", "The QR code link must start with http:// or https://."},
		{"other scheme", false, "ftp://example.com", "The QR code link must start with http:// or https://."},
		{"no host", true, "https://", "The QR code link must start with http:// or https://."},
		{"too long", true, "https://example.com/" + strings.Repeat("a", 500), "The QR code link can be up to 500 characters."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			link := c.link
			if got := checkQR(c.on, &link); got != c.want {
				t.Fatalf("checkQR(%v, %q) = %q; want %q", c.on, c.link, got, c.want)
			}
		})
	}
}

// TestQRImageIsPNG: the screen gets the QR code as a PNG address, and nothing when there is no link.
func TestQRImageIsPNG(t *testing.T) {
	if got := qrImage(""); got != "" {
		t.Fatalf("qrImage of no link = %q; want empty", got)
	}
	got := qrImage("https://example.com/promo")
	if !strings.HasPrefix(got, "data:image/png;base64,iVBORw0KGgo") {
		t.Fatalf("qrImage = %.40s...; want a PNG address", got)
	}
}

// TestQRGroupSavesAndReachesTheScreen: each group has its own QR code. It shows on every screen of the group with the
// group's link, and it is kept out of the screen when switched off.
func TestQRGroupSavesAndReachesTheScreen(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "QR client", uniqEmail("qr"))
	sid, key := makeScreen(t, env.ts, tok, "QR screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	group := fmt.Sprintf("/api/admin/groups/%d", gid)

	if code, out := call(t, env.ts, "PUT", group, tok, map[string]any{"qr_enabled": true, "qr_url": ""}); code != 422 {
		t.Fatalf("QR on without a link: status %d, body %v; want 422", code, out)
	}
	if code, out := call(t, env.ts, "PUT", group, tok, map[string]any{"qr_enabled": true, "qr_url": "https://example.com/join"}); code != 200 ||
		out["qr_enabled"] != true || out["qr_url"] != "https://example.com/join" {
		t.Fatalf("QR on: status %d, body %v", code, out)
	}
	_, _, cfg := getRaw(t, env.ts, "/screen/"+key+"/config")
	if !strings.Contains(string(cfg), `"qr":"data:image/png;base64,`) {
		t.Fatalf("config %s has no QR code", cfg)
	}

	if code, out := call(t, env.ts, "PUT", group, tok, map[string]any{"qr_enabled": false}); code != 200 || out["qr_url"] != "https://example.com/join" {
		t.Fatalf("QR off keeps the link: status %d, body %v", code, out)
	}
	_, _, cfg = getRaw(t, env.ts, "/screen/"+key+"/config")
	if !strings.Contains(string(cfg), `"qr":""`) {
		t.Fatalf("config %s still has a QR code after it was turned off", cfg)
	}
}

// TestOldStationLinksStillWork: screens in the field still use the old /station/ links. They must keep working next
// to the new /screen/ links, and the old screen page link goes to the new address.
func TestOldStationLinksStillWork(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Old links client", uniqEmail("old"))
	_, key := makeScreen(t, env.ts, tok, "Field screen")
	for _, path := range []string{"/screen/" + key + "/config", "/station/" + key + "/config"} {
		if code, _, body := getRaw(t, env.ts, path); code != 200 || !strings.Contains(string(body), `"height":1080`) {
			t.Fatalf("GET %s: status %d, body %.80s; want 200 with the screen's config", path, code, body)
		}
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(env.ts.URL + "/station/" + key)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMovedPermanently || resp.Header.Get("Location") != "/screen/"+key+"/" {
		t.Fatalf("old screen page: status %d, Location %q; want a redirect to /screen/%s/", resp.StatusCode, resp.Header.Get("Location"), key)
	}
}
