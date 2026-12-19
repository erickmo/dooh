package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A client with one screen buys one more screen. Without credit the buy is refused. With credit the cap rises
// to two, and a third screen is refused with the plan message.
func TestClientBuysScreenQuota(t *testing.T) {
	_, client, clientID, _, env := billingSetup(t)
	buy := map[string]int{"slots": 1, "months": 1}
	if code, out := call(t, env.ts, "POST", "/api/admin/screen-quota/buy", client, buy); code != http.StatusPaymentRequired {
		t.Fatalf("buy with no credit: status %d, %v, want 402", code, out)
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/screen-quota/buy", client, map[string]int{"slots": 0, "months": 1}); code != http.StatusUnprocessableEntity {
		t.Fatalf("buy 0 screens: status %d, %v, want 422", code, out)
	}
	if err := env.st.AddCredit(context.Background(), clientID, 500000, "test"); err != nil {
		t.Fatal(err)
	}
	code, out := call(t, env.ts, "POST", "/api/admin/screen-quota/buy", client, buy)
	if code != http.StatusOK || out["balance"] != float64(450000) || out["screen_cap"] != float64(2) {
		t.Fatalf("buy: status %d, %v; want 200, balance 450000, screen_cap 2", code, out)
	}
	// the second screen goes in its own group; the third screen goes in that group and is refused at the cap
	id, _ := makeScreen(t, env.ts, client, "Second")
	gid := groupOfScreen(t, env.ts, client, id)
	code, out = call(t, env.ts, "POST", "/api/admin/screens", client, screenBody("Third", gid))
	if code != http.StatusUnprocessableEntity || !strings.Contains(fmt.Sprint(out["error"]), "2 screens") {
		t.Fatalf("third screen: status %d, %v; want 422 with the 2 screens message", code, out)
	}
}
