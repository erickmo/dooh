package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"promodisplay/internal/midtrans"
	"promodisplay/internal/store"
)

// paySite is a fake Midtrans for one key. It remembers the last charge and reports it with the status set in status.
type paySite struct {
	mu     sync.Mutex
	order  string
	amount int64
	status string
	code   string
}

func (p *paySite) setStatus(status string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status = status
}

func (p *paySite) setCode(code string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.code = code
}

func newPaySite(t *testing.T) (*paySite, *httptest.Server) {
	t.Helper()
	site := &paySite{status: "pending", code: "200"}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		site.mu.Lock()
		defer site.mu.Unlock()
		if user, _, _ := r.BasicAuth(); user != "sb-test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"status_code":"401","status_message":"Access denied"}`))
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/v2/charge" {
			var in struct {
				Details struct {
					OrderID     string `json:"order_id"`
					GrossAmount int64  `json:"gross_amount"`
				} `json:"transaction_details"`
			}
			_ = json.NewDecoder(r.Body).Decode(&in)
			site.order, site.amount = in.Details.OrderID, in.Details.GrossAmount
			_, _ = w.Write([]byte(`{"status_code":"201","transaction_id":"tx-1","transaction_status":"pending","qr_string":"00020101021226QRIS"}`))
			return
		}
		if r.Method == http.MethodGet && site.order != "" && r.URL.Path == "/v2/"+site.order+"/status" {
			_, _ = fmt.Fprintf(w, `{"status_code":"%s","order_id":"%s","transaction_id":"tx-1","transaction_status":"%s","gross_amount":"%d.00"}`,
				site.code, site.order, site.status, site.amount)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"status_code":"404","status_message":"not found"}`))
	}))
	t.Cleanup(ts.Close)
	return site, ts
}

// Without a server key, the quote still works, but no order can be opened.
func TestOnlinePaymentIsOffWithoutAKey(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	if code, out := call(t, env.ts, "POST", "/api/admin/payments", client, map[string]any{"slots": 1}); code != http.StatusServiceUnavailable {
		t.Fatalf("payment with no key: status %d, %v; want 503", code, out)
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/payments/quote", client, map[string]any{"slots": 1}); code != http.StatusOK || out["total"] != float64(50000) {
		t.Fatalf("quote: status %d, %v; want total 50000", code, out)
	}
}

// Bad choices are refused before any order is opened.
func TestPaymentRefusesBadChoices(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, ts := newPaySite(t)
	_ = site
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	for _, body := range []map[string]any{
		{},                                 // nothing chosen
		{"slots": 101},                     // too many screens
		{"pack_qty": 1},                    // storage with no pack
		{"pack_id": 999999, "pack_qty": 1}, // a pack that is not for sale
	} {
		if code, out := call(t, env.ts, "POST", "/api/admin/payments", client, body); code != http.StatusUnprocessableEntity {
			t.Fatalf("payment %v: status %d, %v; want 422", body, code, out)
		}
	}
}

// The whole flow: the price is worked out by the server, the QR picture is returned, and the order is credited
// and bought once the site reports it paid. A second look does not pay again.
func TestOnlinePaymentIsCreditedOnceAndBought(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, ts := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	ctx := context.Background()
	if err := env.st.SaveStoragePacks(ctx, []store.StoragePack{{SizeMB: 100, PricePerMonth: 20000}}); err != nil {
		t.Fatal(err)
	}
	packs, err := env.st.ListStoragePacks(ctx)
	if err != nil || len(packs) == 0 {
		t.Fatalf("storage packs: %v, %v", packs, err)
	}
	// one pack (20,000) and one more screen (50,000 at the tier for two screens)
	choice := map[string]any{"pack_id": packs[0].ID, "pack_qty": 1, "slots": 1}
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, choice)
	if code != http.StatusCreated || out["amount"] != float64(70000) || out["status"] != "pending" {
		t.Fatalf("create: status %d, %v; want 201, amount 70000, pending", code, out)
	}
	if qr, _ := out["qr_image"].(string); !strings.HasPrefix(qr, "data:image/png;base64,") {
		t.Fatalf("create: qr_image %.40q; want a PNG picture", qr)
	}
	path := fmt.Sprintf("/api/admin/payments/%v", out["id"])

	// still waiting: the site has not been paid
	if code, out := call(t, env.ts, "GET", path, client, nil); code != http.StatusOK || out["status"] != "pending" {
		t.Fatalf("waiting: status %d, %v; want pending", code, out)
	}

	// the site reports the payment: the next look credits the wallet and buys from it
	site.setStatus("settlement")
	code, out = call(t, env.ts, "GET", path, client, nil)
	if code != http.StatusOK || out["status"] != "done" || out["qr_image"] != "" {
		t.Fatalf("paid: status %d, %v; want done with no QR picture", code, out)
	}
	code, out = call(t, env.ts, "GET", "/api/admin/billing", client, nil)
	if code != http.StatusOK || out["balance"] != float64(0) || out["screen_cap"] != float64(2) || out["storage_extra_mb"] != float64(100) {
		t.Fatalf("billing after payment: status %d, %v; want balance 0, screen cap 2, 100 MB extra", code, out)
	}

	// a look after that does not pay again
	if code, out := call(t, env.ts, "GET", path, client, nil); code != http.StatusOK || out["status"] != "done" {
		t.Fatalf("second look: status %d, %v; want done", code, out)
	}
	code, out = call(t, env.ts, "GET", "/api/admin/billing", client, nil)
	if code != http.StatusOK || out["balance"] != float64(0) || out["storage_extra_mb"] != float64(100) {
		t.Fatalf("billing after second look: status %d, %v; want no change", code, out)
	}
}

// An order the site reports as expired is closed, even when the site answers with a status code other than 200.
func TestExpiredOrderIsClosedWhateverTheStatusCode(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, ts := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, map[string]any{"slots": 1})
	if code != http.StatusCreated {
		t.Fatalf("create: status %d, %v", code, out)
	}
	path := fmt.Sprintf("/api/admin/payments/%v", out["id"])
	site.setCode("407")
	site.setStatus("expire")
	code, out = call(t, env.ts, "GET", path, client, nil)
	if code != http.StatusOK || out["status"] != "failed" {
		t.Fatalf("expired: status %d, %v; want failed", code, out)
	}
}

// A client sees only its own orders.
func TestOrdersAreOnlyForTheirClient(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, ts := newPaySite(t)
	_ = site
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, map[string]any{"slots": 1})
	if code != http.StatusCreated {
		t.Fatalf("create: status %d, %v", code, out)
	}
	path := fmt.Sprintf("/api/admin/payments/%v", out["id"])
	if code, out := call(t, env.ts, "GET", path, "", nil); code != http.StatusUnauthorized {
		t.Fatalf("no sign-in: status %d, %v; want 401", code, out)
	}
	// another client's order is not found
	otherEmail := uniqEmail("other")
	if _, err := env.st.CreateClient(context.Background(), "Other client", otherEmail, "hash"); err != nil {
		t.Fatal(err)
	}
	other := tokenFor(t, env.st, env.tk, otherEmail)
	if code, out := call(t, env.ts, "GET", path, other, nil); code != http.StatusNotFound {
		t.Fatalf("another client: status %d, %v; want 404", code, out)
	}
}
