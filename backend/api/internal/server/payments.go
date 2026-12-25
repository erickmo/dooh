package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"promodisplay/internal/midtrans"
	"promodisplay/internal/store"
)

// Online payment by QR code, through Midtrans (QRIS). One order is storage packs and/or months for the client's paid
// screens, or a top-up of the wallet. The price is
// worked out here, never taken from the browser. The client sees the QR code, and this server asks Midtrans, with the
// server key, whether it was paid. A background check does the same for orders the client left behind.

const (
	maxWaitingOrders    = 5         // orders a client may have waiting for payment at once
	ordersPerHour       = 20        // order attempts a client may make in an hour
	maxQuotaScreens     = 1000      // places of screen quota in one purchase: not a sales limit, only a guard against a typing mistake
	noPaymentCloseAfter = time.Hour // an order Midtrans has never heard of is closed after this long
)

// paymentIn is what the buy dialog sends: a storage pack with how many, or months for the paid screens, or both; or
// screens, with or without a storage pack, to add that many places to the screen quota for one month (the wallet renews them); or top_up alone, the rupiah to put in the wallet.
type paymentIn struct {
	PackID  int64 `json:"pack_id"`
	PackQty int   `json:"pack_qty"`
	Months  int   `json:"months"`
	Screens int   `json:"screens"`
	TopUp   int64 `json:"top_up"`
}

// paymentView is what the dialog shows of an order. qr_image is set only while the order waits for payment.
type paymentView struct {
	ID      int64  `json:"id"`
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
	Amount  int64  `json:"amount"`
	PackQty int    `json:"pack_qty"`
	Months  int    `json:"months"`
	Screens int    `json:"screens"`
	Test    bool   `json:"test"` // opened on the test site: no real money
	QRImage string `json:"qr_image"`
	Note    string `json:"note"`
}

func viewOf(p store.Payment) paymentView {
	v := paymentView{ID: p.ID, OrderID: p.OrderID, Status: p.Status, Amount: p.Amount, PackQty: p.PackQty, Months: p.Months, Screens: p.Screens, Test: p.Sandbox, Note: p.Note}
	switch p.Status {
	case store.PaymentPending:
		// a reused order may still be getting its QR text from the company; the dialog polls until it appears
		if p.QRString != "" {
			v.QRImage = qrImage(p.QRString)
		}
	case store.PaymentReview:
		// the money did arrive, so the dialog must not look like a failed payment or offer to pay again
		v.Note = "" // the saved note is for the developer
	}
	return v
}

// checkPurchase returns the message for a purchase the server will not sell, or "" when it is fine.
func checkPurchase(in paymentIn) string {
	switch {
	case in.TopUp != 0 && (in.PackQty != 0 || in.Months != 0 || in.Screens != 0):
		return "Top up the wallet on its own, without storage or months."
	case in.TopUp != 0 && (in.TopUp < store.MinTopUp || in.TopUp > store.MaxTopUp):
		return "Top up from Rp 10.000 to Rp 10.000.000 at a time."
	case in.TopUp != 0:
		return ""
	case in.Screens < 0 || in.Screens > maxQuotaScreens:
		return "Add at most 1000 screens at a time."
	case in.Screens > 0 && in.Months != 0:
		return "Buy screen quota on its own, without extra months."
	case in.Months < 0 || in.Months > 12:
		return "Choose from 1 to 12 months."
	case in.PackQty < 0 || in.PackQty > 20 || (in.PackQty == 0 && in.Months == 0 && in.Screens == 0):
		return "Choose from 1 to 20 storage packs."
	case in.PackQty > 0 && in.PackID == 0:
		return "Choose a storage pack."
	}
	return ""
}

// quoteFailed writes the reply for a failed quote. It returns true when the caller must stop.
func (s *Server) quoteFailed(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusUnprocessableEntity, "That storage pack is no longer for sale. Pick another.")
	case errors.Is(err, store.ErrBillingOff):
		writeError(w, http.StatusConflict, "Billing is off for this account. Ask your provider.")
	case errors.Is(err, store.ErrNoScreens):
		writeError(w, http.StatusUnprocessableEntity, "Add a screen before you buy months.")
	case errors.Is(err, store.ErrNoPaidScreens):
		writeError(w, http.StatusUnprocessableEntity, "All your screens are free, so there is nothing to buy.")
	case errors.Is(err, store.ErrNoPricing):
		writeError(w, http.StatusUnprocessableEntity, "Prices are not set yet. Ask your provider.")
	default:
		s.fail(w, err)
	}
	return true
}

// quote prices what the buy dialog asks for, at today's prices.
func (s *Server) quote(r *http.Request, in paymentIn) (store.Quote, error) {
	q, err := s.store.QuotePurchase(r.Context(), clientID(r), in.PackID, in.PackQty, in.Months)
	if err != nil {
		return q, err
	}
	if in.Screens > 0 {
		quota, err := s.store.QuoteQuota(r.Context(), clientID(r), in.Screens)
		if err != nil {
			return q, err
		}
		q.Screens, q.ScreensCost = quota.Screens, quota.ScreensCost
		q.Total += quota.Total
	}
	q.Total += in.TopUp
	return q, nil
}

// quotePayment prices a purchase at today's prices.
func (s *Server) quotePayment(w http.ResponseWriter, r *http.Request) {
	var in paymentIn
	if !decode(w, r, &in) {
		return
	}
	if msg := checkPurchase(in); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	q, err := s.quote(r, in)
	if s.quoteFailed(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, q)
}

// createPayment opens an order and asks Midtrans for its QR code. The price is worked out again here. Asking again for
// the same choice gives back the order already waiting, so a double click shows one QR code.
func (s *Server) createPayment(w http.ResponseWriter, r *http.Request) {
	pay, sandbox, err := s.payNow(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if pay == nil {
		writeError(w, http.StatusServiceUnavailable, "Online payment is not set up yet. Ask your provider.")
		return
	}
	var in paymentIn
	if !decode(w, r, &in) {
		return
	}
	if msg := checkPurchase(in); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	id := clientID(r)
	if !s.orderLimiter.Allow(strconv.FormatInt(id, 10)) {
		writeError(w, http.StatusTooManyRequests, "Too many payment tries. Wait a few minutes and try again.")
		return
	}
	q, err := s.quote(r, in)
	if s.quoteFailed(w, err) {
		return
	}
	if q.Total <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "Prices are not set yet. Ask your provider.")
		return
	}
	if q.Total > store.MaxTopUp {
		writeError(w, http.StatusUnprocessableEntity, "One QR payment can be at most Rp 10.000.000. Choose less, and buy the rest after it.")
		return
	}
	orderID, err := newOrderID()
	if err != nil {
		s.fail(w, err)
		return
	}
	p := store.Payment{ClientID: id, OrderID: orderID, Amount: q.Total, PackID: in.PackID, PackQty: in.PackQty, Months: in.Months, Screens: in.Screens, Sandbox: sandbox}
	reused, err := s.store.OpenPayment(r.Context(), &p, maxWaitingOrders)
	switch {
	case errors.Is(err, store.ErrTooManyOpen):
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("You already have %d orders waiting for payment. Pay or wait for one of them first.", maxWaitingOrders))
		return
	case err != nil:
		s.fail(w, err)
		return
	}
	if reused {
		writeJSON(w, http.StatusOK, viewOf(p))
		return
	}
	charge, err := pay.ChargeQRIS(r.Context(), orderID, q.Total)
	if err != nil {
		s.log.Error("qr payment could not start", "order", orderID, "error", err)
		// the close must happen even if the client has gone away
		if cerr := s.store.CloseOrder(context.WithoutCancel(r.Context()), orderID); cerr != nil {
			s.log.Error("could not close the order", "order", orderID, "error", cerr)
		}
		writeError(w, http.StatusBadGateway, "Could not start the QR payment. Try again in a minute.")
		return
	}
	if err := s.store.SetPaymentQR(context.WithoutCancel(r.Context()), orderID, charge.QRString, charge.TransactionID); err != nil {
		s.fail(w, err)
		return
	}
	p.QRString = charge.QRString
	writeJSON(w, http.StatusCreated, viewOf(p))
}

// getPayment reads one order. While it waits for payment, the server asks Midtrans first, so the dialog sees a payment
// at once. Midtrans is asked at most once per payPollGap, so the dialog's polling does not hammer it.
func (s *Server) getPayment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := s.store.PaymentFor(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Not found.") {
		return
	}
	if p.Status == store.PaymentPending && time.Since(p.CheckedAt) >= s.payPollGap {
		// the client may have gone away: the check and any purchase must still finish
		checked, err := s.askMidtrans(context.WithoutCancel(r.Context()), p)
		if err != nil {
			s.log.Error("payment status check failed", "order", p.OrderID, "error", err)
		} else {
			p = checked
		}
	}
	writeJSON(w, http.StatusOK, viewOf(p))
}

// midtransNotify takes Midtrans' payment notification, sent to the address set in the Midtrans dashboard. It is not
// signed in: the signature is the check. A notification with a wrong signature gets 403. Its status is not trusted:
// the order is asked about at Midtrans and the answer is applied as a status check does. An order this server does not
// know gets 200, so Midtrans stops sending it. A failed check gets 502, so Midtrans sends it again.
func (s *Server) midtransNotify(w http.ResponseWriter, r *http.Request) {
	// a key for either side may have signed it: an order can outlive a change of mode
	var keys []*midtrans.Client
	for _, sandbox := range []bool{true, false} {
		c, err := s.payClientFor(r.Context(), sandbox)
		if err != nil {
			s.fail(w, err)
			return
		}
		if c != nil {
			keys = append(keys, c)
		}
	}
	if len(keys) == 0 {
		writeError(w, http.StatusServiceUnavailable, "Online payment is off.")
		return
	}
	var in struct {
		OrderID      string `json:"order_id"`
		StatusCode   string `json:"status_code"`
		GrossAmount  string `json:"gross_amount"`
		SignatureKey string `json:"signature_key"`
	}
	if !decode(w, r, &in) {
		return
	}
	if !slices.ContainsFunc(keys, func(c *midtrans.Client) bool {
		return c.NotificationValid(in.OrderID, in.StatusCode, in.GrossAmount, in.SignatureKey)
	}) {
		s.log.Warn("midtrans notification refused: bad signature", "order", in.OrderID)
		writeError(w, http.StatusForbidden, "The signature does not match.")
		return
	}
	// the check and any purchase must finish even if Midtrans closes its connection early
	ctx := context.WithoutCancel(r.Context())
	p, err := s.store.PaymentByOrder(ctx, in.OrderID)
	if errors.Is(err, store.ErrNotFound) {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	if p.Status == store.PaymentPending {
		if _, err := s.askMidtrans(ctx, p); err != nil {
			s.log.Error("midtrans notification: status check failed", "order", p.OrderID, "error", err)
			writeError(w, http.StatusBadGateway, "The status check failed. Midtrans will send it again.")
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}

// askMidtrans asks Midtrans about one pending order and applies the answer. A paid amount that does not match the order
// is never credited: the order is set aside for a person to check.
func (s *Server) askMidtrans(ctx context.Context, p store.Payment) (store.Payment, error) {
	pay, err := s.payClientFor(ctx, p.Sandbox)
	if err != nil || pay == nil { // no key for the side this order was opened on: nothing can be asked
		return p, err
	}
	// recorded before the call, so an order that keeps failing moves to the back of the sweep queue
	if err := s.store.TouchChecked(ctx, p.OrderID, time.Now()); err != nil {
		return p, err
	}
	st, err := pay.Status(ctx, p.OrderID)
	if err != nil {
		return p, err
	}
	if st.StatusCode == "404" {
		// Midtrans has no payment for this order. After an hour nobody can pay it any more, so it is closed.
		if err := s.store.CloseStaleOrder(ctx, p.OrderID, noPaymentCloseAfter); err != nil {
			return p, err
		}
		return s.store.PaymentByOrder(ctx, p.OrderID)
	}
	if st.TransactionStatus == "settlement" {
		paid, err := strconv.ParseFloat(st.GrossAmount, 64)
		if err != nil || paid != float64(p.Amount) {
			s.log.Error("paid amount does not match the order; set aside for a check", "order", p.OrderID, "order_amount", p.Amount, "paid", st.GrossAmount)
			if err := s.store.FlagReview(ctx, p.OrderID, "Paid amount does not match the order. Needs a check."); err != nil {
				return p, err
			}
			return s.store.PaymentByOrder(ctx, p.OrderID)
		}
	}
	// the status words decide what happens (paid, expired, cancelled), whatever the status code is
	return s.store.SettleOrder(ctx, p.OrderID, st.TransactionStatus, st.TransactionID)
}

// SettlePendingPayments asks Midtrans about orders still waiting for payment after a minute, and retries purchases that
// paid orders still wait for. This covers a client who closed the dialog before the payment came through.
// main calls it once a minute, with a deadline.
func (s *Server) SettlePendingPayments(ctx context.Context) error {
	orders, err := s.store.PendingPayments(ctx, time.Minute)
	if err != nil {
		return err
	}
	for _, p := range orders {
		if ctx.Err() != nil {
			break
		}
		if _, err := s.askMidtrans(ctx, p); err != nil {
			s.log.Error("payment status check failed", "order", p.OrderID, "error", err)
		}
	}
	return s.store.RetryPaidOrders(ctx)
}

// newOrderID makes a new order id: DOOH- and 16 random hex digits. Midtrans accepts letters, digits, - and _.
func newOrderID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "DOOH-" + hex.EncodeToString(b), nil
}
