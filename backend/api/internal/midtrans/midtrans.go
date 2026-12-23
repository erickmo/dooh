// Package midtrans talks to the Midtrans payment API for QR code payments (QRIS). It uses only the server key.
// It does two things: open a QRIS payment, and ask how an order is doing. The status answer is what the server trusts.
package midtrans

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Base addresses. Sandbox is the test site with no real money; production is the live site.
const (
	Sandbox    = "https://api.sandbox.midtrans.com"
	Production = "https://api.midtrans.com"
)

// Client calls one Midtrans site with one server key.
type Client struct {
	base      string
	serverKey string
	http      *http.Client
}

// ErrKeyRefused means Midtrans did not accept the server key.
var ErrKeyRefused = errors.New("midtrans refused the server key")

// New returns a client for the given base address, or nil when serverKey is empty (online payment is then off).
func New(serverKey, base string) *Client {
	if serverKey == "" {
		return nil
	}
	return &Client{base: base, serverKey: serverKey, http: &http.Client{Timeout: 20 * time.Second}}
}

// Charge is Midtrans' answer to opening a QR payment.
type Charge struct {
	StatusCode        string `json:"status_code"`
	StatusMessage     string `json:"status_message"`
	TransactionID     string `json:"transaction_id"`
	TransactionStatus string `json:"transaction_status"`
	QRString          string `json:"qr_string"` // the QRIS text; the server draws it as a picture
}

// Status is Midtrans' answer to asking about one order.
type Status struct {
	StatusCode        string `json:"status_code"`
	StatusMessage     string `json:"status_message"`
	OrderID           string `json:"order_id"`
	TransactionID     string `json:"transaction_id"`
	TransactionStatus string `json:"transaction_status"` // pending, settlement, expire, cancel, deny, failure, ...
	GrossAmount       string `json:"gross_amount"`       // rupiah with two zeros, for example "10000.00"
}

// ChargeQRIS opens a QR payment of amount rupiah for orderID. The order id must be new for every payment.
func (c *Client) ChargeQRIS(ctx context.Context, orderID string, amount int64) (Charge, error) {
	body := map[string]any{
		"payment_type":        "qris",
		"transaction_details": map[string]any{"order_id": orderID, "gross_amount": amount},
	}
	var out Charge
	if err := c.do(ctx, http.MethodPost, "/v2/charge", body, &out); err != nil {
		return out, err
	}
	if out.StatusCode != "200" && out.StatusCode != "201" {
		return out, fmt.Errorf("midtrans charge refused: %s %s", out.StatusCode, out.StatusMessage)
	}
	return out, nil
}

// Status asks Midtrans how orderID is doing. A StatusCode of "404" means Midtrans has no such order yet.
func (c *Client) Status(ctx context.Context, orderID string) (Status, error) {
	var out Status
	err := c.do(ctx, http.MethodGet, "/v2/"+url.PathEscape(orderID)+"/status", nil, &out)
	return out, err
}

// do sends one request. Midtrans answers errors in the body (status_code), so callers check that field.
// A server error (5xx) is returned as an error. So is a refused key: its answer has no status_code at all.
func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.SetBasicAuth(c.serverKey, "")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("midtrans %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrKeyRefused
	}
	if resp.StatusCode >= 500 {
		return fmt.Errorf("midtrans %s %s: server error %d", method, path, resp.StatusCode)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("midtrans %s %s: answer could not be read: %w", method, path, err)
	}
	return nil
}
