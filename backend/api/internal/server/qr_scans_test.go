package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"testing"
	"time"

	"promodisplay/internal/store"
)

// openLink opens a QR link on the public website's address the way a phone does, and does not follow it.
func openLink(t *testing.T, base, path, method, agent string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, base+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "site.test"
	req.Header.Set("User-Agent", agent)
	c := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	io.Copy(io.Discard, res.Body)
	return res.StatusCode, res.Header.Get("Location")
}

// A scan goes on to the group's link and is counted once; programs that open links by themselves are not counted. The
// code stays the same, follows a changed link, and stops when the client is turned off.
func TestQRScanIsCountedAndSentOn(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	tok, cid := clientToken(t, env, "Scan client", uniqEmail("scan"))
	sid, key := makeScreen(t, env.ts, tok, "Scan screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	group := fmt.Sprintf("/api/admin/groups/%d", gid)
	if code, out := call(t, env.ts, "PUT", group, tok, map[string]any{"qr_enabled": true, "qr_url": "https://example.com/join?a=1&b=2"}); code != 200 {
		t.Fatalf("QR on: status %d, body %v", code, out)
	}
	codeOf := func() string {
		getRaw(t, env.ts, "/screen/"+key+"/config") // the screen asks for its QR code
		st, err := env.st.GetScreenByKey(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		return st.QRCode
	}
	short := codeOf()
	if !regexp.MustCompile(`^[a-z2-9]{8}$`).MatchString(short) || codeOf() != short {
		t.Fatalf("code %q; want 8 letters and digits that stay the same", short)
	}
	path := "/q/" + short
	const android, iphone = "Mozilla/5.0 (Linux; Android 15) Chrome/140 Mobile", "Mozilla/5.0 (iPhone; CPU iPhone OS 19_0 like Mac OS X) Safari/604.1"
	for _, c := range []struct{ method, agent string }{{"GET", android}, {"GET", android}, {"GET", iphone}, {"HEAD", iphone}, {"GET", "WhatsApp/2.23"}, {"GET", "Googlebot/2.1"}} {
		if code, to := openLink(t, env.ts.URL, path, c.method, c.agent); code != 302 || to != "https://example.com/join?a=1&b=2" {
			t.Fatalf("%s as %q: status %d to %q; want 302 to the group's link", c.method, c.agent, code, to)
		}
	}
	code, out := call(t, env.ts, "GET", group+"/qr-scans", tok, nil)
	phones, _ := out["phones"].(map[string]any)
	screens, _ := out["screens"].([]any)
	days, _ := out["days"].([]any)
	if code != 200 || out["total"] != float64(3) || phones["android"] != float64(2) || phones["iphone"] != float64(1) || len(screens) != 1 || len(days) != 28 || days[27].(map[string]any)["scans"] != float64(3) {
		t.Fatalf("scans: status %d, body %v; want 3 today, 2 android and 1 iphone, on one screen", code, out)
	}
	other, _ := clientToken(t, env, "Other client", uniqEmail("scan2"))
	if code, _ := call(t, env.ts, "GET", group+"/qr-scans", other, nil); code != 404 {
		t.Fatalf("another client's scans: status %d, want 404", code)
	}
	if code, out := call(t, env.ts, "PUT", group, tok, map[string]any{"qr_enabled": false, "qr_url": "https://example.com/new"}); code != 200 {
		t.Fatalf("change the link: status %d, body %v", code, out)
	}
	if code, to := openLink(t, env.ts.URL, path, "GET", iphone); code != 302 || to != "https://example.com/new" {
		t.Fatalf("after the link changed and the code went off: status %d to %q", code, to)
	}
	if code, _ := openLink(t, env.ts.URL, "/q/zzzzzzzz", "GET", iphone); code != 404 {
		t.Fatalf("unknown code: status %d, want 404", code)
	}
	if err := env.st.UpdateClient(ctx, cid, "Scan client", false); err != nil {
		t.Fatal(err)
	}
	if code, to := openLink(t, env.ts.URL, path, "GET", iphone); code != 404 || to != "" {
		t.Fatalf("client turned off: status %d to %q; want 404", code, to)
	}
}

// Scans are put in days and hours on the client's own clock, and scans older than the days asked for are left out.
func TestGroupScansUseTheClientsClock(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	tok, _ := clientToken(t, env, "Clock client", uniqEmail("clock"))
	sid, _ := makeScreen(t, env.ts, tok, "Clock screen")
	target := store.QRTarget{ScreenID: sid, GroupID: groupOfScreen(t, env.ts, tok, sid)}
	jakarta := time.FixedZone("WIB", 7*3600)
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, jakarta)
	for _, at := range []time.Time{
		time.Date(2026, 12, 24, 0, 30, 0, 0, jakarta),  // still the 23rd in UTC
		time.Date(2026, 12, 23, 23, 59, 0, 0, jakarta), // the day before
		time.Date(2026, 12, 21, 12, 0, 0, 0, jakarta),  // too old for 3 days
	} {
		if err := env.st.CountScan(ctx, target, "android", at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := env.st.GroupScans(ctx, target.GroupID, 3, jakarta, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 || got.Days[2] != (store.DayScans{Day: "2026-12-24", Scans: 1}) || got.Days[1].Scans != 1 || got.Days[0].Scans != 0 || got.Hours[0] != 1 || got.Hours[23] != 1 || got.Week[3][0] != 1 || got.Week[2][23] != 1 {
		t.Fatalf("scans %+v; want one on Thursday the 24th at 0, one on Wednesday the 23rd at 23", got)
	}
}
