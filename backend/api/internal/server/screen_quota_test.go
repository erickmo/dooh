package server

import (
	"fmt"
	"testing"
)

// The owner of an account buys places from the wallet over the API, and a screen made after it is on.
func TestClientBuysScreenQuota(t *testing.T) {
	dev, client, clientID, _, env := billingSetup(t)
	if code, out := call(t, env.ts, "POST", fmt.Sprintf("/api/console/clients/%d/credit", clientID), dev, map[string]any{"amount": 500000, "note": "x"}); code != 200 {
		t.Fatalf("credit: status %d, %v", code, out)
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/payments/quote", client, map[string]int{"screens": 2}); code != 200 || out["total"] != float64(100000) {
		t.Fatalf("quote: status %d, %v; want 100000", code, out)
	}
	for name, bad := range map[string]map[string]int{
		"with months": {"screens": 1, "months": 2}, "too many": {"screens": 1001}, "below zero": {"screens": -1}, "unknown pack": {"screens": 1, "pack_id": 999999, "pack_qty": 1},
	} {
		if code, _ := call(t, env.ts, "POST", "/api/admin/payments/quote", client, bad); code != 422 {
			t.Errorf("quote %s: status %d, want 422", name, code)
		}
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/payments/quote", client, map[string]int{"screens": 250}); code != 200 || out["total"] != float64(12500000) {
		t.Fatalf("quote for 250: status %d, %v; want 12500000", code, out)
	}
	code, out := call(t, env.ts, "POST", "/api/admin/billing/buy", client, map[string]int{"screens": 2})
	if code != 200 || out["screens"] != float64(3) || out["unused"] != float64(2) || out["balance"] != float64(400000) {
		t.Fatalf("buy: status %d, %v; want 3 screens, 2 of them unused, 400000 left", code, out)
	}
	_, key := makeScreen(t, env.ts, client, "New TV")
	if code, _ := getRawJSON(t, env.ts, "/screen/"+key+"/config"); code != 200 {
		t.Fatalf("a screen on a bought place: status %d, want 200", code)
	}
	if code, out := call(t, env.ts, "DELETE", "/api/admin/billing/unused-screens", client, nil); code != 200 || out["screens"] != float64(2) || out["unused"] != float64(0) {
		t.Fatalf("drop: status %d, %v; want 2 screens, none unused", code, out)
	}
}
