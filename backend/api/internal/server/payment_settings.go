package server

// Developer console API for the Midtrans setup: off, test (sandbox) or live (production), one server key for each side,
// and a connection test. Keys are stored encrypted and are never sent back. Until something is saved here, the server
// keys from the environment (MIDTRANS_SERVER_KEY, MIDTRANS_PRODUCTION) still apply.

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"promodisplay/internal/midtrans"
	"promodisplay/internal/store"
)

type paymentSettingsDTO struct {
	Mode               string `json:"mode"`
	SandboxKeySaved    bool   `json:"sandbox_key_saved"`
	ProductionKeySaved bool   `json:"production_key_saved"`
	FromServerFile     bool   `json:"from_server_file"` // nothing saved in the console; the environment decides
}

// payKeys reads the setup in use. A test or environment client (s.pay) counts only while nothing is saved.
func (s *Server) paySettings(ctx context.Context) (v store.PaymentSettings, saved bool, err error) {
	v, err = s.store.GetPaymentSettings(ctx)
	if errors.Is(err, store.ErrNotFound) {
		v = store.PaymentSettings{Mode: store.PayOff}
		if s.pay != nil {
			v.Mode = store.PayProduction
			if s.paySandbox {
				v.Mode = store.PaySandbox
			}
		}
		return v, false, nil
	}
	return v, err == nil, err
}

// payClientFor returns the Midtrans client for one side, whatever the mode is now, or nil when it has no key.
// An order is always checked on the side it was opened on.
func (s *Server) payClientFor(ctx context.Context, sandbox bool) (*midtrans.Client, error) {
	v, saved, err := s.paySettings(ctx)
	if err != nil {
		return nil, err
	}
	enc, base := v.ProductionEnc, s.payProductionBase
	if sandbox {
		enc, base = v.SandboxEnc, s.paySandboxBase
	}
	if enc == "" {
		if s.pay != nil && s.paySandbox == sandbox { // the environment key: the only key, or orders older than the console setup
			return s.pay, nil
		}
		return nil, nil
	}
	if !saved {
		return nil, nil
	}
	key, err := s.box.Open(enc)
	if err != nil {
		return nil, err
	}
	return midtrans.New(key, base), nil
}

// payNow returns the client new orders are opened with, and whether it is the test side. Nil when online payment is off.
func (s *Server) payNow(ctx context.Context) (client *midtrans.Client, sandbox bool, err error) {
	v, _, err := s.paySettings(ctx)
	if err != nil || v.Mode == store.PayOff {
		return nil, false, err
	}
	sandbox = v.Mode == store.PaySandbox
	client, err = s.payClientFor(ctx, sandbox)
	return client, sandbox, err
}

func (s *Server) replyPaymentSettings(w http.ResponseWriter, r *http.Request) {
	v, saved, err := s.paySettings(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	env := func(sandbox bool) bool { return s.pay != nil && s.paySandbox == sandbox }
	writeJSON(w, http.StatusOK, paymentSettingsDTO{
		Mode:               v.Mode,
		SandboxKeySaved:    v.SandboxEnc != "" || env(true),
		ProductionKeySaved: v.ProductionEnc != "" || env(false),
		FromServerFile:     !saved && s.pay != nil,
	})
}

func (s *Server) getPaymentSettings(w http.ResponseWriter, r *http.Request) {
	s.replyPaymentSettings(w, r)
}

// checkServerKey returns a message when text is clearly not a Midtrans server key, or "". An empty key keeps the saved one.
func checkServerKey(key string, sandbox bool) string {
	switch {
	case key == "":
		return ""
	case len(key) > 200 || strings.ContainsAny(key, " \t\r\n"):
		return "The server key must be one line without spaces, 200 characters or fewer."
	case strings.Contains(key, "-client-"):
		return "That is a client key. Use the server key from the same page in Midtrans."
	case !sandbox && strings.HasPrefix(key, "SB-"):
		return "That is a test key (it starts with SB-). Live payments need the live server key."
	}
	return ""
}

// savePaymentSettings saves the mode and any new key. A blank key keeps the saved one.
func (s *Server) savePaymentSettings(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Mode          string `json:"mode"`
		SandboxKey    string `json:"sandbox_key"`
		ProductionKey string `json:"production_key"`
	}
	if !decode(w, r, &in) {
		return
	}
	ctx := r.Context()
	in.SandboxKey, in.ProductionKey = strings.TrimSpace(in.SandboxKey), strings.TrimSpace(in.ProductionKey)
	msg := checkServerKey(in.SandboxKey, true)
	if msg == "" {
		msg = checkServerKey(in.ProductionKey, false)
	}
	if in.Mode != store.PayOff && in.Mode != store.PaySandbox && in.Mode != store.PayProduction {
		msg = "Pick off, test or live."
	}
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	cur, err := s.store.GetPaymentSettings(ctx)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, err)
		return
	}
	v := store.PaymentSettings{Mode: in.Mode, SandboxEnc: cur.SandboxEnc, ProductionEnc: cur.ProductionEnc}
	for _, k := range []struct {
		plain string
		enc   *string
	}{{in.SandboxKey, &v.SandboxEnc}, {in.ProductionKey, &v.ProductionEnc}} {
		if k.plain == "" {
			continue
		}
		if *k.enc, err = s.box.Seal(k.plain); err != nil {
			s.fail(w, err)
			return
		}
	}
	env := func(sandbox bool) bool { return s.pay != nil && s.paySandbox == sandbox }
	if (v.Mode == store.PaySandbox && v.SandboxEnc == "" && !env(true)) || (v.Mode == store.PayProduction && v.ProductionEnc == "" && !env(false)) {
		writeError(w, http.StatusUnprocessableEntity, "Enter the server key for this mode first.")
		return
	}
	if err := s.store.SavePaymentSettings(ctx, v); err != nil {
		s.fail(w, err)
		return
	}
	s.replyPaymentSettings(w, r)
}

// testPaymentSettings asks Midtrans about an order that does not exist. "Not found" means the key was accepted;
// nothing is charged. The reply never has the key in it.
func (s *Server) testPaymentSettings(w http.ResponseWriter, r *http.Request) {
	reply := func(ok bool, msg string) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": ok, "message": msg})
	}
	client, sandbox, err := s.payNow(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if client == nil {
		writeError(w, http.StatusUnprocessableEntity, "Online payment is off. Pick test or live and save a server key first.")
		return
	}
	id, err := newOrderID()
	if err != nil {
		s.fail(w, err)
		return
	}
	st, err := client.Status(r.Context(), id)
	side := "live"
	if sandbox {
		side = "test"
	}
	switch {
	case errors.Is(err, midtrans.ErrKeyRefused):
		reply(false, "Midtrans refused the "+side+" server key. Check that you copied the server key for this mode.")
	case err != nil:
		s.log.Error("midtrans connection test failed", "error", err)
		reply(false, "Could not reach Midtrans. Try again in a minute.")
	case st.StatusCode == "404":
		reply(true, "Midtrans accepted the "+side+" server key.")
	default:
		reply(false, "Midtrans gave an answer we did not expect ("+st.StatusCode+"). Try again.")
	}
}
