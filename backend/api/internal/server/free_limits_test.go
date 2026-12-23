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

// The bonus is saved with both numbers, and the billing reply shows the free and the billable screens. One month buys
// only the billable screens. When every screen is free, a month is refused and says so.
func TestFreeLimitsOnTheRoutes(t *testing.T) {
	dev, client, clientID, _, env := billingSetup(t)
	ctx := context.Background()
	freePath := fmt.Sprintf("/api/console/clients/%d/free", clientID)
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

	// bonus 2 screens and 5 MB: saved
	code, out := call(t, env.ts, "PUT", freePath, dev, map[string]any{"free_screens": 2, "free_storage_mb": 5})
	if code != http.StatusOK {
		t.Fatalf("PUT free 2/5: status %d, %v; want 200", code, out)
	}
	def := replyNumber(t, out, "default_free_screens")
	if replyNumber(t, out, "client_free_screens") != 2 || replyNumber(t, out, "client_free_storage_mb") != 5 {
		t.Fatalf("after bonus 2: %v; want bonus 2 screens and 5 MB", out)
	}

	// default + 3 screens in all (billingSetup already made one): the oldest default + 2 are free, so one is billable
	for n := int(replyNumber(t, out, "screens")); n < int(def)+3; n++ {
		makeScreen(t, env.ts, client, fmt.Sprintf("Lobby %d", n))
	}
	code, out = call(t, env.ts, "GET", billPath, dev, nil)
	if code != http.StatusOK || replyNumber(t, out, "screens") != def+3 || replyNumber(t, out, "free_screens") != def+2 || replyNumber(t, out, "billable_screens") != 1 {
		t.Fatalf("billing with %v screens: status %d, %v; want %v screens, %v free, 1 billable", def+3, code, out, def+3, def+2)
	}

	// one month pays for the one billable screen
	if err := env.st.AddCredit(ctx, clientID, 1000000, "test", false); err != nil {
		t.Fatal(err)
	}
	code, out = call(t, env.ts, "POST", "/api/admin/billing/buy", client, map[string]any{"months": 1})
	if code != http.StatusOK || replyNumber(t, out, "off") != 0 || replyNumber(t, out, "balance") >= 1000000 {
		t.Fatalf("buy one month: status %d, %v; want 200, nothing off, balance down", code, out)
	}

	// bonus 3: every screen is free, so a month has nothing to buy and is refused
	code, out = call(t, env.ts, "PUT", freePath, dev, map[string]any{"free_screens": 3, "free_storage_mb": 5})
	if code != http.StatusOK || replyNumber(t, out, "billable_screens") != 0 {
		t.Fatalf("bonus 3: status %d, %v; want 200 and 0 billable", code, out)
	}
	code, out = call(t, env.ts, "POST", "/api/admin/billing/buy", client, map[string]any{"months": 1})
	if code != http.StatusUnprocessableEntity || !strings.Contains(fmt.Sprint(out["error"]), "All your screens are free") {
		t.Fatalf("buy with all free: status %d, %v; want 422 with the all-free message", code, out)
	}

	// bonus 0 again: only the default is free, so every screen above it is billable
	code, out = call(t, env.ts, "PUT", freePath, dev, map[string]any{"free_screens": 0, "free_storage_mb": 0})
	if code != http.StatusOK || replyNumber(t, out, "billable_screens") != replyNumber(t, out, "screens")-def {
		t.Fatalf("bonus 0: status %d, %v; want 200 and the screens above the default billable", code, out)
	}
}
