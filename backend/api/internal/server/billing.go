package server

import (
	"errors"
	"net/http"
	"strings"

	"promodisplay/internal/store"
)

// Billing. The developer sets prices, turns billing on and adds credit. A client sees its wallet and buys months from it.

func (s *Server) getPricing(w http.ResponseWriter, r *http.Request) {
	tiers, err := s.store.PriceTiers(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tiers)
}

func (s *Server) savePricing(w http.ResponseWriter, r *http.Request) {
	var in []store.PriceTier
	if !decode(w, r, &in) {
		return
	}
	if len(in) > 20 {
		writeError(w, http.StatusUnprocessableEntity, "Use at most 20 price tiers.")
		return
	}
	seen := map[int]bool{}
	for _, t := range in {
		switch {
		case t.FromScreens < 1 || t.FromScreens > 10000 || seen[t.FromScreens]:
			writeError(w, http.StatusUnprocessableEntity, "Each tier needs its own screen count, from 1 up.")
			return
		case t.PricePerMonth < 1 || t.PricePerMonth > 100000000:
			writeError(w, http.StatusUnprocessableEntity, "Each price must be from 1 to 100,000,000 rupiah a month.")
			return
		}
		seen[t.FromScreens] = true
	}
	if len(in) > 0 && !seen[1] {
		writeError(w, http.StatusUnprocessableEntity, "The first tier must start at 1 screen.")
		return
	}
	if err := s.store.SetPriceTiers(r.Context(), in); err != nil {
		s.fail(w, err)
		return
	}
	s.getPricing(w, r)
}

// replyBilling sends a client's wallet and paid months.
func (s *Server) replyBilling(w http.ResponseWriter, r *http.Request, id int64) {
	b, err := s.store.BillingFor(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) consoleBilling(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	s.replyBilling(w, r, id)
}

func (s *Server) setClientBilling(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	var in struct {
		Billed bool `json:"billed"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := s.store.SetBilled(r.Context(), id, in.Billed); err != nil {
		s.fail(w, err)
		return
	}
	s.replyBilling(w, r, id)
}

// setClientFree: the developer sets one client's bonus free screens and free storage, both required; 0 means no bonus.
func (s *Server) setClientFree(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	var in struct {
		FreeScreens   *int `json:"free_screens"`
		FreeStorageMB *int `json:"free_storage_mb"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.FreeScreens == nil || in.FreeStorageMB == nil {
		writeError(w, http.StatusUnprocessableEntity, "Enter both numbers. Use 0 for none.")
		return
	}
	if *in.FreeScreens < 0 || *in.FreeScreens > 1000 {
		writeError(w, http.StatusUnprocessableEntity, "Enter from 0 to 1000 extra free screens.")
		return
	}
	if *in.FreeStorageMB < 0 || *in.FreeStorageMB > 10000 {
		writeError(w, http.StatusUnprocessableEntity, "Enter from 0 to 10000 MB of extra free storage.")
		return
	}
	if err := s.store.SetClientFree(r.Context(), id, *in.FreeScreens, *in.FreeStorageMB); err != nil {
		s.fail(w, err)
		return
	}
	s.replyBilling(w, r, id)
}

func (s *Server) addCredit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	var in struct {
		Amount int64  `json:"amount"`
		Note   string `json:"note"`
		Gift   bool   `json:"gift"` // credit the client did not pay for
	}
	if !decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if in.Amount < 1 || in.Amount > 1000000000 {
		writeError(w, http.StatusUnprocessableEntity, "Enter an amount from 1 to 1,000,000,000 rupiah.")
		return
	}
	if len(in.Note) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "The note can be at most 200 characters.")
		return
	}
	if err := s.store.AddCredit(r.Context(), id, in.Amount, in.Note, in.Gift); err != nil {
		s.fail(w, err)
		return
	}
	s.replyBilling(w, r, id)
}

// clientBilling is the client's own view: its billing, the prices, and whether it can pay online now.
func (s *Server) clientBilling(w http.ResponseWriter, r *http.Request) {
	b, err := s.store.BillingFor(r.Context(), clientID(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	pay, _, err := s.payNow(r.Context())
	if err != nil {
		s.log.Error("payment settings could not be read", "error", err) // the billing page still opens
	}
	tiers, err := s.store.PriceTiers(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		store.Billing
		OnlinePayment bool              `json:"online_payment"`
		PriceTiers    []store.PriceTier `json:"price_tiers"` // what a screen costs, before there is one to pay for
	}{b, pay != nil, tiers})
}

// dropUnusedQuota removes the paid places that no screen uses, so they are not renewed.
func (s *Server) dropUnusedQuota(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DropUnusedQuota(r.Context(), clientID(r)); err != nil {
		s.fail(w, err)
		return
	}
	s.replyBilling(w, r, clientID(r))
}

// buyMonths pays from the wallet: months for the paid screens the client has, or that many more places (screens) for one month.
func (s *Server) buyMonths(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Months  int `json:"months"`
		Screens int `json:"screens"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Screens == 0 && (in.Months < 1 || in.Months > 12) {
		writeError(w, http.StatusUnprocessableEntity, "Choose from 1 to 12 months.")
		return
	}
	if in.Screens < 0 || in.Screens > maxQuotaScreens {
		writeError(w, http.StatusUnprocessableEntity, "Choose from 1 to 20 screens.")
		return
	}
	var err error
	if in.Screens > 0 {
		_, err = s.store.BuyQuota(r.Context(), clientID(r), in.Screens)
	} else {
		_, err = s.store.Buy(r.Context(), clientID(r), in.Months)
	}
	switch {
	case errors.Is(err, store.ErrBillingOff):
		writeError(w, http.StatusConflict, "Billing is off for this account. Ask your provider.")
	case errors.Is(err, store.ErrNoScreens):
		writeError(w, http.StatusUnprocessableEntity, "Add a screen before you buy months.")
	case errors.Is(err, store.ErrNoPaidScreens):
		writeError(w, http.StatusUnprocessableEntity, "All your screens are free, so there is nothing to buy.")
	case errors.Is(err, store.ErrNoPricing):
		writeError(w, http.StatusUnprocessableEntity, "Prices are not set yet. Ask your provider.")
	case errors.Is(err, store.ErrNotEnoughCredit):
		writeError(w, http.StatusPaymentRequired, "Not enough credit. Top up your wallet first.")
	case err != nil:
		s.fail(w, err)
	default:
		s.replyBilling(w, r, clientID(r))
	}
}
