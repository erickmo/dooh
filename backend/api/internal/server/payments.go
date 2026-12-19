package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"promodisplay/internal/store"
)

// Online payment by QR code, through Midtrans (QRIS). One order is storage packs and/or extra screens. The price is
// worked out here, never taken from the browser. The client sees the QR code, and this server asks Midtrans, with the
// server key, whether it was paid. A background check does the same for orders the client left behind.

// paymentIn is what the buy dialog sends: a storage pack with how many, and how many extra screens.
type paymentIn struct {
	PackID  int64 `json:"pack_id"`
	PackQty int   `json:"pack_qty"`
	Slots   int   `json:"slots"`
}

// paymentView is what the dialog shows of an order. qr_image is set only while the order waits for payment.
type paymentView struct {
	ID      int64  `json:"id"`
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
	Amount  int64  `json:"amount"`
	PackQty int    `json:"pack_qty"`
	Slots   int    `json:"slots"`
	QRImage string `json:"qr_image"`
	Note    string `json:"note"`
}

func viewOf(p store.Payment) paymentView {
	v := paymentView{ID: p.ID, OrderID: p.OrderID, Status: p.Status, Amount: p.Amount, PackQty: p.PackQty, Slots: p.Slots, Note: p.Note}
	if p.Status == store.PaymentPending {
		v.QRImage = qrImage(p.QRString)
	}
	return v
}

// checkPurchase returns the message for a purchase the server will not sell, or "" when it is fine.
func checkPurchase(in paymentIn) string {
	switch {
	case in.PackQty < 0 || in.PackQty > 20 || in.Slots < 0 || in.Slots > 100:
		return "Choose up to 20 storage packs and up to 100 more screens."
	case in.PackQty == 0 && in.Slots == 0:
		return "Choose more storage, more screens, or both."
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
	case errors.Is(err, store.ErrNoPricing):
		writeError(w, http.StatusUnprocessableEntity, "Prices are not set yet. Ask your provider.")
	default:
		s.fail(w, err)
	}
	return true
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
	q, err := s.store.QuotePurchase(r.Context(), clientID(r), in.PackID, in.PackQty, in.Slots)
	if s.quoteFailed(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, q)
}

// createPayment opens an order and asks Midtrans for its QR code. The price is worked out again here.
func (s *Server) createPayment(w http.ResponseWriter, r *http.Request) {
	if s.pay == nil {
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
	q, err := s.store.QuotePurchase(r.Context(), id, in.PackID, in.PackQty, in.Slots)
	if s.quoteFailed(w, err) {
		return
	}
	if q.Total <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "Prices are not set yet. Ask your provider.")
		return
	}
	orderID, err := newOrderID()
	if err != nil {
		s.fail(w, err)
		return
	}
	p := store.Payment{ClientID: id, OrderID: orderID, Amount: q.Total, PackID: in.PackID, PackQty: in.PackQty, Slots: in.Slots}
	if err := s.store.CreatePayment(r.Context(), &p); err != nil {
		s.fail(w, err)
		return
	}
	charge, err := s.pay.ChargeQRIS(r.Context(), orderID, q.Total)
	if err != nil {
		s.log.Error("qr payment could not start", "order", orderID, "error", err)
		if cerr := s.store.CloseOrder(r.Context(), orderID); cerr != nil {
			s.log.Error("could not close the order", "order", orderID, "error", cerr)
		}
		writeError(w, http.StatusBadGateway, "Could not start the QR payment. Try again in a minute.")
		return
	}
	if err := s.store.SetPaymentQR(r.Context(), orderID, charge.QRString, charge.TransactionID); err != nil {
		s.fail(w, err)
		return
	}
	p.QRString = charge.QRString
	writeJSON(w, http.StatusCreated, viewOf(p))
}

// getPayment reads one order. While it waits for payment, the server asks Midtrans first, so the dialog sees a payment at once.
func (s *Server) getPayment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := s.store.PaymentFor(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Not found.") {
		return
	}
	if p.Status == store.PaymentPending && s.pay != nil {
		checked, err := s.askMidtrans(r.Context(), p)
		if err != nil {
			// Midtrans did not answer: the order stays pending and the dialog asks again
			s.log.Error("payment status check failed", "order", p.OrderID, "error", err)
		} else {
			p = checked
		}
	}
	writeJSON(w, http.StatusOK, viewOf(p))
}

// askMidtrans asks Midtrans about one pending order and applies the answer. The paid amount must match the order.
// It returns the order unchanged when Midtrans has no payment for it yet.
func (s *Server) askMidtrans(ctx context.Context, p store.Payment) (store.Payment, error) {
	st, err := s.pay.Status(ctx, p.OrderID)
	if err != nil {
		return p, err
	}
	if st.StatusCode == "404" {
		return p, nil // Midtrans has no payment for this order yet
	}
	// The status words decide what happens (paid, expired, cancelled), whatever the code is.
	if st.TransactionStatus == "settlement" {
		paid, err := strconv.ParseFloat(st.GrossAmount, 64)
		if err != nil || int64(math.Round(paid)) != p.Amount {
			return p, fmt.Errorf("order %s: Midtrans amount %q does not match %d", p.OrderID, st.GrossAmount, p.Amount)
		}
	}
	return s.store.SettleOrder(ctx, p.OrderID, st.TransactionStatus, st.TransactionID)
}

// SettlePendingPayments asks Midtrans about orders still waiting for payment after a minute. This covers a client who
// closed the dialog before the payment came through. main calls it once a minute.
func (s *Server) SettlePendingPayments(ctx context.Context) error {
	if s.pay == nil {
		return nil
	}
	orders, err := s.store.PendingPayments(ctx, time.Minute)
	if err != nil {
		return err
	}
	for _, p := range orders {
		if _, err := s.askMidtrans(ctx, p); err != nil {
			s.log.Error("payment status check failed", "order", p.OrderID, "error", err)
		}
	}
	return nil
}

// newOrderID makes a new order id: DOOH- and 16 random hex digits. Midtrans accepts letters, digits, - and _.
func newOrderID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "DOOH-" + hex.EncodeToString(b), nil
}
