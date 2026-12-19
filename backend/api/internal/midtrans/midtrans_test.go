package midtrans

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A fake Midtrans: it accepts one server key, opens QRIS charges, and reports one order as settled.
func fakeMidtrans(t *testing.T, key string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, _, ok := r.BasicAuth(); !ok || user != key {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"status_code":"401","status_message":"Access denied"}`))
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/charge":
			var in struct {
				PaymentType        string `json:"payment_type"`
				TransactionDetails struct {
					OrderID     string `json:"order_id"`
					GrossAmount int64  `json:"gross_amount"`
				} `json:"transaction_details"`
			}
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.PaymentType != "qris" || in.TransactionDetails.GrossAmount != 15000 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"status_code":"201","transaction_id":"t-1","transaction_status":"pending","qr_string":"00020101QRIS"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v2/DOOH-1/status":
			_, _ = w.Write([]byte(`{"status_code":"200","order_id":"DOOH-1","transaction_id":"t-1","transaction_status":"settlement","gross_amount":"15000.00"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"status_code":"404","status_message":"not found"}`))
		}
	}))
}

func TestChargeAndStatusUseTheServerKey(t *testing.T) {
	ts := fakeMidtrans(t, "sb-key")
	defer ts.Close()
	c := New("sb-key", ts.URL)

	charge, err := c.ChargeQRIS(context.Background(), "DOOH-1", 15000)
	if err != nil || charge.QRString != "00020101QRIS" || charge.TransactionID != "t-1" {
		t.Fatalf("charge: %+v, %v; want the QRIS text and transaction t-1", charge, err)
	}
	st, err := c.Status(context.Background(), "DOOH-1")
	if err != nil || st.TransactionStatus != "settlement" || st.GrossAmount != "15000.00" {
		t.Fatalf("status: %+v, %v; want settlement for 15000.00", st, err)
	}
}

// A wrong key is refused in the answer body, and the charge reports it as an error.
func TestWrongKeyIsRefused(t *testing.T) {
	ts := fakeMidtrans(t, "sb-key")
	defer ts.Close()
	c := New("other-key", ts.URL)
	if _, err := c.ChargeQRIS(context.Background(), "DOOH-2", 15000); err == nil {
		t.Fatal("charge with a wrong key succeeded, want an error")
	}
}

// With no key set there is no client at all: online payment stays off.
func TestNoKeyMeansNoClient(t *testing.T) {
	if New("", Sandbox) != nil {
		t.Fatal("New with an empty key returned a client, want nil")
	}
}
