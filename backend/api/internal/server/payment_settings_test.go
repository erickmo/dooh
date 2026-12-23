package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"promodisplay/internal/store"
)

// clearPaySetup removes the saved setup, so the other payment tests start with none.
func clearPaySetup(t *testing.T, env *testServer) {
	t.Helper()
	reset := func() {
		if err := env.st.SavePaymentSettings(context.Background(), store.PaymentSettings{Mode: store.PayOff}); err != nil {
			t.Fatal(err)
		}
		if err := env.st.DeletePaymentSettings(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	reset()
	t.Cleanup(reset)
}

// The owner saves a test key in the console, checks it, and a client then buys months for its paid screen by QR code.
// The money is kept as a test payment, and an order opened in test mode still settles after online payment is turned off.
func TestScreenMonthsBoughtWithTheConsoleKey(t *testing.T) {
	dev, client, clientID, _, env := billingSetup(t)
	clearPaySetup(t, env)
	site, ts := newPaySite(t)
	env.srv.paySandboxBase, env.srv.payProductionBase = ts.URL, ts.URL
	env.srv.payPollGap = 0
	makeScreen(t, env.ts, client, "Second TV") // the first one may be free; this one is not

	save := func(body map[string]any) (int, map[string]any) {
		return call(t, env.ts, "PUT", "/api/console/payment-settings", dev, body)
	}
	for _, bad := range []map[string]any{
		{"mode": "sandbox"}, // no key saved
		{"mode": "sometimes", "sandbox_key": "sb-test-key"},         // no such mode
		{"mode": "production", "production_key": "SB-Mid-server-x"}, // a test key for live
		{"mode": "sandbox", "sandbox_key": "SB-Mid-client-x"},       // the wrong kind of key
	} {
		if code, out := save(bad); code != http.StatusUnprocessableEntity {
			t.Fatalf("save %v: status %d, %v; want 422", bad, code, out)
		}
	}
	if code, _ := call(t, env.ts, "GET", "/api/console/payment-settings", client, nil); code != http.StatusForbidden && code != http.StatusUnauthorized {
		t.Fatalf("a client can read the payment settings: status %d", code)
	}

	code, out := save(map[string]any{"mode": "sandbox", "sandbox_key": "wrong-key"})
	if code != 200 || out["sandbox_key_saved"] != true || strings.Contains(fmt.Sprint(out), "wrong-key") {
		t.Fatalf("save: status %d, %v", code, out)
	}
	if _, out := call(t, env.ts, "POST", "/api/console/payment-settings/test", dev, nil); out["ok"] != false {
		t.Fatalf("a wrong key passed the test: %v", out)
	}
	save(map[string]any{"mode": "sandbox", "sandbox_key": "sb-test-key"})
	if _, out := call(t, env.ts, "POST", "/api/console/payment-settings/test", dev, nil); out["ok"] != true {
		t.Fatalf("the right key failed the test: %v", out)
	}
	if _, out := call(t, env.ts, "GET", "/api/admin/billing", client, nil); out["online_payment"] != true {
		t.Fatalf("billing does not say online payment is on: %v", out)
	}

	b, err := env.st.BillingFor(context.Background(), clientID)
	if err != nil || b.BillableScreens == 0 {
		t.Fatalf("billing %+v, %v; want a paid screen", b, err)
	}
	want := float64(50000 * 2 * b.BillableScreens)
	code, out = call(t, env.ts, "POST", "/api/admin/payments", client, map[string]any{"months": 2})
	if code != http.StatusCreated || out["amount"] != want || out["test"] != true {
		t.Fatalf("order: status %d, %v; want 201, %v, test", code, out, want)
	}
	save(map[string]any{"mode": "off"}) // turned off while the client still holds the QR code
	if code, _ := call(t, env.ts, "POST", "/api/admin/payments", client, map[string]any{"months": 1}); code != http.StatusServiceUnavailable {
		t.Fatalf("a new order while off: status %d, want 503", code)
	}
	site.setStatus("settlement")
	path := fmt.Sprintf("/api/admin/payments/%v", out["id"])
	for range 2 { // asking again must not pay again
		if code, out = call(t, env.ts, "GET", path, client, nil); code != 200 || out["status"] != "done" {
			t.Fatalf("after payment: status %d, %v; want done", code, out)
		}
	}
	after, err := env.st.BillingFor(context.Background(), clientID)
	if err != nil || after.Off != 0 || after.Balance != b.Balance || after.NextEnd == nil {
		t.Fatalf("after: %+v, %v; want every paid screen on and the wallet unchanged", after, err)
	}
	money, err := env.st.PaymentsReport(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range money.Orders {
		if o.ClientID == clientID && !o.Test {
			t.Fatalf("a test order is not marked: %+v", o)
		}
	}
}

// Every report opens for the developer and for nobody else, and a call can be marked as done.
func TestReportsAreForTheDeveloper(t *testing.T) {
	dev, client, clientID, _, env := billingSetup(t)
	for _, name := range []string{"summary", "steps", "money", "payments"} {
		if code, out := call(t, env.ts, "GET", "/api/console/reports/"+name, dev, nil); code != 200 {
			t.Fatalf("report %s: status %d, %v", name, code, out)
		}
		if code, _ := call(t, env.ts, "GET", "/api/console/reports/"+name, client, nil); code == 200 {
			t.Fatalf("a client can read report %s", name)
		}
	}
	if code, _ := call(t, env.ts, "GET", "/api/console/reports/none", dev, nil); code != http.StatusNotFound {
		t.Fatalf("an unknown report: status %d, want 404", code)
	}
	for _, c := range []struct {
		body map[string]any
		want int
	}{
		{map[string]any{"client_id": clientID, "reason": "dark", "note": "TV is broken"}, http.StatusNoContent},
		{map[string]any{"client_id": clientID, "reason": "weather"}, http.StatusUnprocessableEntity},
		{map[string]any{"client_id": 999999999, "reason": "dark"}, http.StatusNotFound},
	} {
		if code, out := call(t, env.ts, "POST", "/api/console/follow-ups", dev, c.body); code != c.want {
			t.Fatalf("follow-up %v: status %d, %v; want %d", c.body, code, out, c.want)
		}
	}
}
