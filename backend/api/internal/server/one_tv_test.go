package server

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"promodisplay/internal/store"
)

// One link shows on one TV. A second TV is refused until the first has been silent; a reload on the same TV works at once,
// and closes the older page. A preview takes nothing.
func TestOneScreenOnOneTV(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "One TV", uniqEmail("onetv"))
	sid, key := makeScreen(t, env.ts, tok, "Lobby")
	get := func(path, want string) {
		t.Helper()
		code, out := getRawJSON(t, env.ts, "/screen/"+key+path)
		if got, _ := out["reason"].(string); got != want || (want == "") != (code == 200) || (want != "") != (code == 409) {
			t.Fatalf("%s: status %d, reason %q; want %q", path, code, got, want)
		}
	}
	const a1, a2, b1 = "?tv=aaaaaaaa.page0001", "?tv=aaaaaaaa.page0002", "?tv=bbbbbbbb.page0001"
	get("/config"+a1+"&open=1", "")
	get("/promos"+a1, "")
	get("/config"+b1+"&open=1", "device")
	get("/promos"+b1, "device")
	get("/events"+b1, "device")
	get("/promos", "device") // no name: an old player, or a name taken out by hand
	get("/config?preview=1", "")
	get("/promos"+a1, "")
	get("/config"+a2+"&open=1", "") // the same TV was reloaded
	get("/promos"+a1, "tab")
	get("/promos"+a2, "")

	ctx, now := context.Background(), time.Now()
	hold := func(device string, at time.Time, want string) {
		t.Helper()
		if got, err := env.st.HoldScreen(ctx, key, device, "page0001", true, at); err != nil || got != want {
			t.Fatalf("%s: %q, %v; want %q", device, got, err, want)
		}
	}
	hold("bbbbbbbb", now.Add(store.TVHoldFor/2), "device")
	hold("bbbbbbbb", now.Add(store.TVHoldFor+5*time.Second), "") // the first TV is off
	hold("aaaaaaaa", now.Add(store.TVHoldFor+6*time.Second), "device")

	// a new key is for a new TV: it does not wait for the old one
	code, out := call(t, env.ts, "POST", fmt.Sprintf("/api/admin/screens/%d/new-key", sid), tok, nil)
	if code != 200 {
		t.Fatalf("new key: status %d, %v", code, out)
	}
	oldKey := key
	key = out["screen_key"].(string)
	// the old TV is still on: its next ping must not take the screen back
	if got, err := env.st.HoldScreen(ctx, oldKey, "aaaaaaaa", "page0001", false, time.Now()); err != nil || got != "device" {
		t.Fatalf("the old key: %q, %v; want refused", got, err)
	}
	get("/config?tv=cccccccc.page0001&open=1", "")
}

// A refused TV shows where to buy one more screen, with today's price. A client that is not billed gets no price.
func TestMoreScreens(t *testing.T) {
	dev, _, clientID, key, env := billingSetup(t)
	more := func(wantPath string, wantPrice float64) {
		t.Helper()
		code, out := getRawJSON(t, env.ts, "/screen/"+key+"/more")
		link, _ := out["url"].(string)
		qr, _ := out["qr"].(string)
		if code != 200 || !strings.HasSuffix(link, wantPath) || !strings.HasPrefix(qr, "data:image/png") || out["price"] != wantPrice {
			t.Fatalf("status %d, url %q, price %v; want %s and %v", code, link, out["price"], wantPath, wantPrice)
		}
	}
	more("/billing?dialog=buy-quota", 50000)
	if code, out := call(t, env.ts, "PUT", fmt.Sprintf("/api/console/clients/%d/billing", clientID), dev, map[string]bool{"billed": false}); code != 200 {
		t.Fatalf("turn billing off: status %d, %v", code, out)
	}
	more("/screens", 0)
	if code, _ := getRawJSON(t, env.ts, "/screen/nokey/more"); code != 404 {
		t.Fatalf("a wrong key: status %d, want 404", code)
	}
}
