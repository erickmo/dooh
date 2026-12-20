package server

import (
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"promodisplay/internal/midtrans"
	"promodisplay/internal/store"
)

// notifyBody is what Midtrans posts: the signature is SHA-512 over order id, status code, gross amount and the server key.
func notifyBody(t *testing.T, order, status, gross, key string) []byte {
	t.Helper()
	sum := sha512.Sum512([]byte(order + status + gross + key))
	b, err := json.Marshal(map[string]string{
		"order_id": order, "status_code": status, "gross_amount": gross,
		"signature_key": hex.EncodeToString(sum[:]), "transaction_status": "settlement",
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func postNotify(t *testing.T, ts *httptest.Server, body []byte) int {
	t.Helper()
	resp, err := http.Post(ts.URL+"/api/payments/midtrans", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// TestMidtransNotificationCreditsOnceAndRefusesForgery: a signed notification makes the server ask Midtrans, which
// credits the order once. A wrong signature changes nothing. A repeat of the notification changes nothing. An order the
// server does not know gets 200 and nothing else.
func TestMidtransNotificationCreditsOnceAndRefusesForgery(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, mid := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", mid.URL)
	env.srv.payPollGap = 0
	ctx := context.Background()
	if err := env.st.SaveStoragePacks(ctx, []store.StoragePack{{SizeMB: 100, PricePerMonth: 20000}}); err != nil {
		t.Fatal(err)
	}
	packs, err := env.st.ListStoragePacks(ctx)
	if err != nil || len(packs) == 0 {
		t.Fatalf("storage packs: %v, %v", packs, err)
	}
	choice := map[string]any{"pack_id": packs[0].ID, "pack_qty": 1, "slots": 1}
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, choice)
	if code != http.StatusCreated || out["amount"] != float64(70000) {
		t.Fatalf("create: status %d, %v; want 201 and amount 70000", code, out)
	}
	path := fmt.Sprintf("/api/admin/payments/%v", out["id"])
	order := site.order
	if order == "" {
		t.Fatal("the fake Midtrans did not get the order")
	}

	// Midtrans says paid, but the notification's signature is wrong: refused, and the order stays pending
	site.setStatus("settlement")
	forged := notifyBody(t, order, "200", "70000.00", "not-the-key")
	if got := postNotify(t, env.ts, forged); got != http.StatusForbidden {
		t.Fatalf("forged notification: status %d, want 403", got)
	}
	if p, err := env.st.PaymentByOrder(ctx, order); err != nil || p.Status != store.PaymentPending {
		t.Fatalf("after a forged notification the order is %q (%v); want pending", p.Status, err)
	}

	// the real notification: the order is credited through Midtrans' answer
	if got := postNotify(t, env.ts, notifyBody(t, order, "200", "70000.00", "sb-test-key")); got != http.StatusOK {
		t.Fatalf("signed notification: status %d, want 200", got)
	}
	if code, out := call(t, env.ts, "GET", path, client, nil); code != http.StatusOK || out["status"] != "done" {
		t.Fatalf("after the notification: status %d, %v; want done", code, out)
	}
	code, billing := call(t, env.ts, "GET", "/api/admin/billing", client, nil)
	if code != http.StatusOK || billing["storage_extra_mb"] != float64(100) || billing["balance"] != float64(0) {
		t.Fatalf("billing after the notification: status %d, %v; want 100 MB extra and balance 0", code, billing)
	}

	// the same notification again: nothing is credited twice
	if got := postNotify(t, env.ts, notifyBody(t, order, "200", "70000.00", "sb-test-key")); got != http.StatusOK {
		t.Fatalf("repeat notification: status %d, want 200", got)
	}
	code, billing = call(t, env.ts, "GET", "/api/admin/billing", client, nil)
	if code != http.StatusOK || billing["storage_extra_mb"] != float64(100) || billing["balance"] != float64(0) {
		t.Fatalf("billing after the repeat: status %d, %v; want no change", code, billing)
	}

	// an order this server never made: signed, but nothing to do, and 200 so Midtrans stops sending it
	if got := postNotify(t, env.ts, notifyBody(t, "DOOH-unknown0000000", "200", "70000.00", "sb-test-key")); got != http.StatusOK {
		t.Fatalf("unknown order: status %d, want 200", got)
	}
}

// With online payment off, a notification gets 503: there is no key to check it with.
func TestMidtransNotificationNeedsOnlinePayment(t *testing.T) {
	_, _, _, _, env := billingSetup(t)
	env.srv.pay = nil
	if got := postNotify(t, env.ts, notifyBody(t, "DOOH-x", "200", "1.00", "sb-test-key")); got != http.StatusServiceUnavailable {
		t.Fatalf("notification with payment off: status %d, want 503", got)
	}
}
