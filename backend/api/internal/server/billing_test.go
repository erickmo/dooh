package server

import (
	"context"
	"fmt"
	"testing"

	"promodisplay/internal/auth"
)

// billingSetup makes a developer, a prices list (50,000 a screen a month) and one client with one screen.
func billingSetup(t *testing.T) (dev string, client string, clientID int64, screenKey string, env *testServer) {
	t.Helper()
	env = newTestServer(t, true)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	devEmail, email := uniqEmail("dev"), uniqEmail("bill")
	if err := env.st.CreateDeveloper(ctx, devEmail, hash); err != nil {
		t.Fatal(err)
	}
	clientID, err = env.st.CreateClient(ctx, "Billing client", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := env.st.SetBilled(ctx, clientID, true); err != nil {
		t.Fatal(err)
	}
	dev = tokenFor(t, env.st, env.tk, devEmail)
	client = tokenFor(t, env.st, env.tk, email)
	if code, out := call(t, env.ts, "PUT", "/api/console/pricing", dev, []map[string]any{{"from_screens": 1, "price_per_month": 50000}}); code != 200 {
		t.Fatalf("set prices: status %d, body %v", code, out)
	}
	_, screenKey = makeScreen(t, env.ts, client, "Lobby TV")
	return dev, client, clientID, screenKey, env
}

func TestPricingIsSetInTheConsole(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	hash, _ := auth.HashPassword("correct-horse")
	devEmail := uniqEmail("dev")
	if err := env.st.CreateDeveloper(ctx, devEmail, hash); err != nil {
		t.Fatal(err)
	}
	dev := tokenFor(t, env.st, env.tk, devEmail)
	bad := []any{
		[]map[string]any{{"from_screens": 2, "price_per_month": 50000}},                                        // no tier starts at 1
		[]map[string]any{{"from_screens": 1, "price_per_month": 0}},                                            // price must be above 0
		[]map[string]any{{"from_screens": 1, "price_per_month": 1}, {"from_screens": 1, "price_per_month": 2}}, // same screen count twice
	}
	for i, b := range bad {
		if code, out := call(t, env.ts, "PUT", "/api/console/pricing", dev, b); code != 422 {
			t.Fatalf("bad tiers %d: status %d, body %v; want 422", i, code, out)
		}
	}
	tiers := []map[string]any{{"from_screens": 1, "price_per_month": 50000}, {"from_screens": 10, "price_per_month": 40000}}
	if code, out := call(t, env.ts, "PUT", "/api/console/pricing", dev, tiers); code != 200 {
		t.Fatalf("save tiers: status %d, body %v", code, out)
	}
	code, list := rawList(t, env.ts, "/api/console/pricing", dev)
	if code != 200 || len(list) != 2 {
		t.Fatalf("read tiers: status %d, %d tiers; want 200 with 2", code, len(list))
	}
}

func TestClientBuysMonthsAndTheScreenTurnsOn(t *testing.T) {
	dev, client, clientID, _, env := billingSetup(t)
	// the first screen is free (default 1); this second one is billable, so it is off until bought
	_, key := makeScreen(t, env.ts, client, "Paid screen")
	if code, _ := getRawJSON(t, env.ts, "/screen/"+key+"/config"); code != 403 {
		t.Fatalf("screen before any purchase: status %d, want 403", code)
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/billing/buy", client, map[string]int{"months": 1}); code != 402 {
		t.Fatalf("buy with empty wallet: status %d, body %v; want 402", code, out)
	}
	credit := fmt.Sprintf("/api/console/clients/%d/credit", clientID)
	if code, out := call(t, env.ts, "POST", credit, dev, map[string]any{"amount": 0, "note": "x"}); code != 422 {
		t.Fatalf("credit of 0: status %d, body %v; want 422", code, out)
	}
	if code, out := call(t, env.ts, "POST", credit, dev, map[string]any{"amount": 50000, "note": "bank transfer"}); code != 200 || out["balance"] != float64(50000) {
		t.Fatalf("add credit: status %d, body %v; want balance 50000", code, out)
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/billing/buy", client, map[string]int{"months": 1}); code != 200 || out["balance"] != float64(0) {
		t.Fatalf("buy one month: status %d, body %v; want balance 0", code, out)
	}
	if code, _ := getRawJSON(t, env.ts, "/screen/"+key+"/config"); code != 200 {
		t.Fatalf("screen after purchase: status %d, want 200", code)
	}
}

func TestBillingOffKeepsScreensOn(t *testing.T) {
	dev, client, clientID, key, env := billingSetup(t)
	off := fmt.Sprintf("/api/console/clients/%d/billing", clientID)
	if code, out := call(t, env.ts, "PUT", off, dev, map[string]bool{"billed": false}); code != 200 || out["billed"] != false {
		t.Fatalf("turn billing off: status %d, body %v", code, out)
	}
	if code, _ := getRawJSON(t, env.ts, "/screen/"+key+"/config"); code != 200 {
		t.Fatalf("screen of an unbilled client: status %d, want 200", code)
	}
	if code, _ := call(t, env.ts, "POST", "/api/admin/billing/buy", client, map[string]int{"months": 1}); code != 409 {
		t.Fatalf("buy on an unbilled client: status %d, want 409", code)
	}
}
