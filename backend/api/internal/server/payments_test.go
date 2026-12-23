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
	"time"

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
	gross  int64 // when set, the amount the site reports as paid, instead of the amount charged
}

// reportedAmount is the amount the fake site says was paid.
func (p *paySite) reportedAmount() int64 {
	if p.gross != 0 {
		return p.gross
	}
	return p.amount
}

func (p *paySite) setGross(amount int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.gross = amount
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
				site.code, site.order, site.status, site.reportedAmount())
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
	if code, out := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env)); code != http.StatusServiceUnavailable {
		t.Fatalf("payment with no key: status %d, %v; want 503", code, out)
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/payments/quote", client, onePack(t, env)); code != http.StatusOK || out["total"] != float64(20000) {
		t.Fatalf("quote: status %d, %v; want total 20000", code, out)
	}
}

// Bad choices are refused before any order is opened.
func TestPaymentRefusesBadChoices(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, ts := newPaySite(t)
	_ = site
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	env.srv.payPollGap = 0
	for _, body := range []map[string]any{
		{},                                  // nothing chosen
		{"pack_id": 999999, "pack_qty": 21}, // too many packs
		{"pack_qty": 1},                     // storage with no pack
		{"pack_id": 999999, "pack_qty": 1},  // a pack that is not for sale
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
	env.srv.payPollGap = 0
	ctx := context.Background()
	if err := env.st.SaveStoragePacks(ctx, []store.StoragePack{{SizeMB: 100, PricePerMonth: 20000}}); err != nil {
		t.Fatal(err)
	}
	packs, err := env.st.ListStoragePacks(ctx)
	if err != nil || len(packs) == 0 {
		t.Fatalf("storage packs: %v, %v", packs, err)
	}
	// one pack (20,000)
	choice := map[string]any{"pack_id": packs[0].ID, "pack_qty": 1}
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, choice)
	if code != http.StatusCreated || out["amount"] != float64(20000) || out["status"] != "pending" {
		t.Fatalf("create: status %d, %v; want 201, amount 20000, pending", code, out)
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
	if code != http.StatusOK || out["balance"] != float64(0) || out["storage_extra_mb"] != float64(100) {
		t.Fatalf("billing after payment: status %d, %v; want balance 0, 100 MB extra", code, out)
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
	env.srv.payPollGap = 0
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env))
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
	env.srv.payPollGap = 0
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env))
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

// A paid amount that does not match the order is never credited. The order is set aside as failed, for a person to check.
func TestWrongAmountIsSetAsideNotCredited(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, ts := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	env.srv.payPollGap = 0
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env))
	if code != http.StatusCreated {
		t.Fatalf("create: status %d, %v", code, out)
	}
	path := fmt.Sprintf("/api/admin/payments/%v", out["id"])
	site.setGross(49999)
	site.setStatus("settlement")
	code, out = call(t, env.ts, "GET", path, client, nil)
	if code != http.StatusOK || out["status"] != "review" {
		t.Fatalf("wrong amount: status %d, %v; want review, so the client is not told to pay again", code, out)
	}
	// a look after that still credits nothing
	if code, out := call(t, env.ts, "GET", path, client, nil); code != http.StatusOK || out["status"] != "review" {
		t.Fatalf("second look: status %d, %v; want review", code, out)
	}
	if code, out := call(t, env.ts, "GET", "/api/admin/billing", client, nil); code != http.StatusOK || out["balance"] != float64(0) {
		t.Fatalf("billing after wrong amount: status %d, %v; want balance 0", code, out)
	}
}

// The same choice asked twice gives the same waiting order, with its QR picture, and no second order.
func TestSameChoiceGivesTheWaitingOrder(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	_, ts := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	env.srv.payPollGap = 0
	code, first := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env))
	if code != http.StatusCreated {
		t.Fatalf("first: status %d, %v", code, first)
	}
	code, again := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env))
	if code != http.StatusOK || again["id"] != first["id"] {
		t.Fatalf("second: status %d, %v; want 200 with order %v", code, again, first["id"])
	}
	if qr, _ := again["qr_image"].(string); !strings.HasPrefix(qr, "data:image/png;base64,") {
		t.Fatalf("second: qr_image %.40q; want the QR picture again", qr)
	}
}

// A client may have five orders waiting at once. The sixth is refused until one of them is paid or closed.
func TestSixthWaitingOrderIsRefused(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	_, ts := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	env.srv.payPollGap = 0
	ctx := context.Background()
	if err := env.st.SaveStoragePacks(ctx, []store.StoragePack{{SizeMB: 100, PricePerMonth: 20000}}); err != nil {
		t.Fatal(err)
	}
	packs, err := env.st.ListStoragePacks(ctx)
	if err != nil || len(packs) == 0 {
		t.Fatalf("storage packs: %v, %v", packs, err)
	}
	for qty := 1; qty <= 5; qty++ {
		code, out := call(t, env.ts, "POST", "/api/admin/payments", client, map[string]any{"pack_id": packs[0].ID, "pack_qty": qty})
		if code != http.StatusCreated {
			t.Fatalf("order %d: status %d, %v; want 201", qty, code, out)
		}
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/payments", client, map[string]any{"pack_id": packs[0].ID, "pack_qty": 6}); code != http.StatusUnprocessableEntity {
		t.Fatalf("sixth: status %d, %v; want 422", code, out)
	}
}

// While an order waits, Midtrans is asked at most once per gap, so the dialog's polling does not hammer it.
func TestStatusCheckWaitsForTheGap(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, ts := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	env.srv.payPollGap = time.Hour
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env))
	if code != http.StatusCreated {
		t.Fatalf("create: status %d, %v", code, out)
	}
	path := fmt.Sprintf("/api/admin/payments/%v", out["id"])
	// the first look asks Midtrans and sees it still pending
	if code, out := call(t, env.ts, "GET", path, client, nil); code != http.StatusOK || out["status"] != "pending" {
		t.Fatalf("first look: status %d, %v; want pending", code, out)
	}
	site.setStatus("settlement")
	// inside the gap the payment is not seen yet
	if code, out := call(t, env.ts, "GET", path, client, nil); code != http.StatusOK || out["status"] != "pending" {
		t.Fatalf("inside the gap: status %d, %v; want still pending", code, out)
	}
	env.srv.payPollGap = 0
	if code, out := call(t, env.ts, "GET", path, client, nil); code != http.StatusOK || out["status"] != "done" {
		t.Fatalf("after the gap: status %d, %v; want done", code, out)
	}
}

// Midtrans has no record of a new order yet (status 404): the order stays pending. It is closed only after an hour.
func TestNewOrderMidtransNeverSawStaysPending(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, ts := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	env.srv.payPollGap = 0
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env))
	if code != http.StatusCreated {
		t.Fatalf("create: status %d, %v", code, out)
	}
	site.setCode("404")
	path := fmt.Sprintf("/api/admin/payments/%v", out["id"])
	if code, out := call(t, env.ts, "GET", path, client, nil); code != http.StatusOK || out["status"] != "pending" {
		t.Fatalf("404 on a new order: status %d, %v; want pending", code, out)
	}
}

// A client may make ordersPerHour order attempts an hour. The next attempt is refused with 429.
func TestOrderAttemptsAreLimitedPerHour(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	_, ts := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	env.srv.payPollGap = 0
	for i := 1; i <= ordersPerHour; i++ {
		if code, out := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env)); code != http.StatusCreated && code != http.StatusOK {
			t.Fatalf("attempt %d: status %d, %v", i, code, out)
		}
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/payments", client, onePack(t, env)); code != http.StatusTooManyRequests {
		t.Fatalf("attempt %d: status %d, %v; want 429", ordersPerHour+1, code, out)
	}
}

// onePack returns the choice that buys one storage pack once. It saves one pack for sale the first time only, so the
// same choice always has the same pack id.
func onePack(t *testing.T, env *testServer) map[string]any {
	t.Helper()
	ctx := context.Background()
	packs, err := env.st.ListStoragePacks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) == 0 {
		if err := env.st.SaveStoragePacks(ctx, []store.StoragePack{{SizeMB: 100, PricePerMonth: 20000}}); err != nil {
			t.Fatal(err)
		}
		if packs, err = env.st.ListStoragePacks(ctx); err != nil || len(packs) == 0 {
			t.Fatalf("storage packs: %v, %v", packs, err)
		}
	}
	return map[string]any{"pack_id": packs[0].ID, "pack_qty": 1}
}

// A top-up puts exactly the paid amount in the wallet, once, and buys nothing.
func TestWalletTopUp(t *testing.T) {
	_, client, _, _, env := billingSetup(t)
	site, ts := newPaySite(t)
	env.srv.pay = midtrans.New("sb-test-key", ts.URL)
	env.srv.payPollGap = 0
	for _, body := range []map[string]any{
		{"top_up": 9999}, {"top_up": -50000}, {"top_up": 10000001}, {"top_up": 50000, "months": 1}, {"top_up": 50000, "pack_id": 1, "pack_qty": 1},
	} {
		if code, out := call(t, env.ts, "POST", "/api/admin/payments", client, body); code != http.StatusUnprocessableEntity {
			t.Errorf("top up %v: status %d, %v; want 422", body, code, out)
		}
	}
	_, before := call(t, env.ts, "GET", "/api/admin/billing", client, nil)
	code, out := call(t, env.ts, "POST", "/api/admin/payments", client, map[string]any{"top_up": 50000})
	if code != http.StatusCreated || out["amount"] != float64(50000) {
		t.Fatalf("top up: status %d, %v", code, out)
	}
	path := fmt.Sprintf("/api/admin/payments/%v", out["id"])
	site.setStatus("settlement")
	for range 2 {
		if code, out := call(t, env.ts, "GET", path, client, nil); code != http.StatusOK || out["status"] != "done" {
			t.Fatalf("after paying: status %d, %v; want done", code, out)
		}
	}
	_, after := call(t, env.ts, "GET", "/api/admin/billing", client, nil)
	if after["balance"].(float64)-before["balance"].(float64) != 50000 {
		t.Errorf("balance %v to %v; want 50000 more", before["balance"], after["balance"])
	}
	if after["next_end"] != before["next_end"] {
		t.Error("a top-up bought screen months")
	}
}
