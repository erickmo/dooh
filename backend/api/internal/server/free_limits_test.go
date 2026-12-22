package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// replyNumber reads one number from a JSON reply, and fails the test when it is missing.
func replyNumber(t *testing.T, out map[string]any, key string) float64 {
	t.Helper()
	v, ok := out[key].(float64)
	if !ok {
		t.Fatalf("reply has no number %q: %v", key, out)
	}
	return v
}

// The bonus save and the hand grant may not put the screen total below the screens that have a paid month. A refused
// save changes nothing. The default free screens are read from the replies, because other tests in this package change them.
func TestFreeLimitsOnTheRoutes(t *testing.T) {
	dev, client, clientID, _, env := billingSetup(t)
	ctx := context.Background()
	freePath := fmt.Sprintf("/api/console/clients/%d/free", clientID)
	grantPath := fmt.Sprintf("/api/console/clients/%d/screen-quota", clientID)
	billPath := fmt.Sprintf("/api/console/clients/%d/billing", clientID)

	// both numbers are required, and each has a range
	for _, body := range []map[string]any{
		{"free_screens": 1},
		{"free_storage_mb": 5},
		{"free_screens": 1001, "free_storage_mb": 0},
		{"free_screens": 0, "free_storage_mb": 10001},
		{"free_screens": -1, "free_storage_mb": 0},
	} {
		if code, out := call(t, env.ts, "PUT", freePath, dev, body); code != http.StatusUnprocessableEntity {
			t.Fatalf("PUT free %v: status %d, %v; want 422", body, code, out)
		}
	}

	// bonus 2 screens and 5 MB: saved, and the screen cap goes up by the bonus
	code, out := call(t, env.ts, "PUT", freePath, dev, map[string]any{"free_screens": 2, "free_storage_mb": 5})
	if code != http.StatusOK {
		t.Fatalf("PUT free 2/5: status %d, %v; want 200", code, out)
	}
	def := replyNumber(t, out, "default_free_screens")
	capNow := replyNumber(t, out, "screen_cap")
	if capNow != def+2 || replyNumber(t, out, "client_free_screens") != 2 || replyNumber(t, out, "client_free_storage_mb") != 5 {
		t.Fatalf("after bonus 2: %v; want cap default+2, bonus 2, storage bonus 5", out)
	}

	// fill the screens up to the cap, then pay for all of them: every screen now has a paid month
	for n := replyNumber(t, out, "screens"); n < capNow; n++ {
		makeScreen(t, env.ts, client, fmt.Sprintf("Lobby %d", int(n)))
	}
	if err := env.st.AddCredit(ctx, clientID, 1000000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := env.st.Buy(ctx, clientID, 1); err != nil {
		t.Fatalf("pay one month for all screens: %v", err)
	}
	want := fmt.Sprintf("paid for %d screens", int(capNow))

	// the bonus cannot drop to 0: the cap would be the default, below the paid screens. Refused, bonus stays 2.
	code, out = call(t, env.ts, "PUT", freePath, dev, map[string]any{"free_screens": 0, "free_storage_mb": 5})
	if code != http.StatusUnprocessableEntity || !strings.Contains(fmt.Sprint(out["error"]), want) {
		t.Fatalf("bonus 0 below paid: status %d, %v; want 422 with %q", code, out, want)
	}
	code, out = call(t, env.ts, "GET", billPath, dev, nil)
	if code != http.StatusOK || replyNumber(t, out, "client_free_screens") != 2 {
		t.Fatalf("after refused bonus: status %d, %v; want bonus still 2", code, out)
	}

	// hand grant of 1 extra screen for one month: cap goes up, allowed
	code, out = call(t, env.ts, "PUT", grantPath, dev, map[string]any{"extra": 1, "months": 1})
	if code != http.StatusOK || replyNumber(t, out, "screen_cap") != capNow+1 {
		t.Fatalf("grant 1: status %d, %v; want 200 and cap %v", code, out, capNow+1)
	}
	// bonus goes to 1: cap is default + 1 + 1, equal to the paid screens, allowed
	code, out = call(t, env.ts, "PUT", freePath, dev, map[string]any{"free_screens": 1, "free_storage_mb": 5})
	if code != http.StatusOK || replyNumber(t, out, "screen_cap") != capNow {
		t.Fatalf("bonus 1 with grant 1: status %d, %v; want 200 and cap %v", code, out, capNow)
	}
	// clearing the grant drops the cap to default + 1, below the paid screens: refused, grant stays 1
	code, out = call(t, env.ts, "PUT", grantPath, dev, map[string]any{"extra": 0, "months": 0})
	if code != http.StatusUnprocessableEntity || !strings.Contains(fmt.Sprint(out["error"]), want) {
		t.Fatalf("clear grant below paid: status %d, %v; want 422 with %q", code, out, want)
	}
	code, out = call(t, env.ts, "GET", billPath, dev, nil)
	if code != http.StatusOK || replyNumber(t, out, "extra_screens") != 1 || replyNumber(t, out, "screen_cap") != capNow {
		t.Fatalf("after refused clear: status %d, %v; want extra 1 and cap %v", code, out, capNow)
	}
}
