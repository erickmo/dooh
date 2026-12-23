package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"promodisplay/internal/auth"
	"promodisplay/internal/store"
)

// Fingerprint sign-in, with passkeys (WebAuthn). The device checks the fingerprint, face or screen lock itself and
// signs a one-time challenge; the server checks the signature with the public key it kept.
//
// Between "start" and "finish" the browser holds the challenge record, sealed with the app secret. So a flood of
// starts costs the server no memory. A sign-in challenge works once: usedChallenges remembers the ones that worked.

const (
	passkeyMinutes = 5
	badPasskey     = "This fingerprint sign-in did not work. Sign in with your password."
)

type passkeyTicket struct {
	For     string               `json:"for"` // "login" or "add", so one cannot stand in for the other
	Session webauthn.SessionData `json:"session"`
}

type usedChallenges struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

// use marks a challenge as used. It is false when it was used before. Old ones are dropped: they have run out anyway.
func (u *usedChallenges) use(challenge string, now time.Time) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	for c, at := range u.seen {
		if now.Sub(at) > 2*passkeyMinutes*time.Minute {
			delete(u.seen, c)
		}
	}
	if _, ok := u.seen[challenge]; ok {
		return false
	}
	u.seen[challenge] = now
	return true
}

// passkeyUser is a sign-in with its devices, in the shape the library asks for.
type passkeyUser struct {
	store.User
	creds []webauthn.Credential
}

func (u passkeyUser) WebAuthnID() []byte                         { return []byte(strconv.FormatInt(u.ID, 10)) }
func (u passkeyUser) WebAuthnName() string                       { return u.Email }
func (u passkeyUser) WebAuthnDisplayName() string                { return u.Email }
func (u passkeyUser) WebAuthnCredentials() []webauthn.Credential { return u.creds }

// passkeyHost is the web address a device is tied to. The browser refuses to use it on any other address.
func passkeyHost(r *http.Request) string { return strings.ToLower(hostName(r.Host)) }

func passkeyChecker(r *http.Request) (*webauthn.WebAuthn, error) {
	host := passkeyHost(r)
	origins := []string{"https://" + strings.ToLower(r.Host)}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		origins = append(origins, "http://"+strings.ToLower(r.Host)) // on a developer's own computer
	}
	life := webauthn.TimeoutConfig{Enforce: true, Timeout: passkeyMinutes * time.Minute, TimeoutUVD: passkeyMinutes * time.Minute}
	return webauthn.New(&webauthn.Config{
		RPID: host, RPDisplayName: "TAMPILNO", RPOrigins: origins,
		Timeouts: webauthn.TimeoutsConfig{Login: life, Registration: life},
	})
}

func (s *Server) passkeyUser(r *http.Request, id int64) (passkeyUser, error) {
	u, err := s.store.UserByID(r.Context(), id)
	if err != nil {
		return passkeyUser{}, err
	}
	keys, err := s.store.Passkeys(r.Context(), id, passkeyHost(r))
	if err != nil {
		return passkeyUser{}, err
	}
	out := passkeyUser{User: u}
	for _, k := range keys {
		var c webauthn.Credential
		if err := json.Unmarshal([]byte(k.Data), &c); err != nil {
			return passkeyUser{}, err
		}
		out.creds = append(out.creds, c)
	}
	return out, nil
}

func (s *Server) sealTicket(purpose string, session *webauthn.SessionData) (string, error) {
	b, err := json.Marshal(passkeyTicket{For: purpose, Session: *session})
	if err != nil {
		return "", err
	}
	return s.box.Seal(string(b))
}

func (s *Server) openTicket(purpose, sealed string) (webauthn.SessionData, bool) {
	var t passkeyTicket
	plain, err := s.box.Open(sealed)
	if err != nil || json.Unmarshal([]byte(plain), &t) != nil || t.For != purpose || t.Session.Challenge == "" {
		return webauthn.SessionData{}, false
	}
	return t.Session, true
}

// passkeyLoginStart gives the browser a challenge. It names no account: the device offers the accounts it holds.
func (s *Server) passkeyLoginStart(w http.ResponseWriter, r *http.Request) {
	wa, err := passkeyChecker(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	options, session, err := wa.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		s.fail(w, err)
		return
	}
	ticket, err := s.sealTicket("login", session)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"options": options.Response, "ticket": ticket})
}

// passkeyLoginFinish checks the signed challenge and signs the person in, with the same rules as a password sign-in.
func (s *Server) passkeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if s.limiter.Blocked(ip) {
		writeError(w, http.StatusTooManyRequests, tooManyWrongTries)
		return
	}
	var in struct {
		Ticket     string          `json:"ticket"`
		Credential json.RawMessage `json:"credential"`
	}
	if !decode(w, r, &in) {
		return
	}
	refuse := func() {
		s.limiter.Failed(ip)
		writeError(w, http.StatusUnauthorized, badPasskey)
	}
	session, ok := s.openTicket("login", in.Ticket)
	if !ok {
		refuse()
		return
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(in.Credential)
	if err != nil {
		refuse()
		return
	}
	wa, err := passkeyChecker(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	var dbErr error // a database error is not the visitor's fault, so it must not count as a wrong try
	find := func(_, handle []byte) (webauthn.User, error) {
		id, err := strconv.ParseInt(string(handle), 10, 64)
		if err != nil {
			return nil, err
		}
		u, err := s.passkeyUser(r, id)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			dbErr = err
		}
		return u, err
	}
	found, cred, err := wa.ValidatePasskeyLogin(find, session, parsed)
	if dbErr != nil {
		s.fail(w, dbErr)
		return
	}
	// CloneWarning: the device's use counter went back, so a copy of the key may be in use
	if err != nil || cred.Authenticator.CloneWarning || !s.usedChallenges.use(session.Challenge, time.Now()) {
		refuse()
		return
	}
	u := found.(passkeyUser).User
	if !u.Verified {
		refuse()
		return
	}
	data, err := json.Marshal(cred)
	if err != nil {
		s.fail(w, err)
		return
	}
	switch err := s.store.UsePasskey(r.Context(), u.ID, cred.ID, string(data)); {
	case errors.Is(err, store.ErrNotFound): // removed a moment ago
		refuse()
		return
	case err != nil:
		s.fail(w, err)
		return
	}
	s.limiter.Reset(ip)
	s.finishLogin(w, r, u)
}

// listPasskeys shows the signed-in person's devices on this web address.
func (s *Server) listPasskeys(w http.ResponseWriter, r *http.Request) {
	keys, err := s.store.Passkeys(r.Context(), principalOf(r).userID, passkeyHost(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	type row struct {
		ID         int64      `json:"id"`
		Name       string     `json:"name"`
		CreatedAt  time.Time  `json:"created_at"`
		LastUsedAt *time.Time `json:"last_used_at"`
	}
	out := make([]row, 0, len(keys))
	for _, k := range keys {
		out = append(out, row{k.ID, k.Name, k.CreatedAt, k.LastUsedAt})
	}
	writeJSON(w, http.StatusOK, out)
}

// addPasskeyStart asks for the password first, so someone at an open, signed-in screen cannot add their own finger.
func (s *Server) addPasskeyStart(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	id := principalOf(r).userID
	tries := "user:" + strconv.FormatInt(id, 10)
	if s.limiter.Blocked(tries) {
		writeError(w, http.StatusTooManyRequests, tooManyWrongTries)
		return
	}
	u, err := s.passkeyUser(r, id)
	if err != nil {
		s.fail(w, err)
		return
	}
	if !auth.CheckPassword(in.Password, u.PasswordHash) {
		s.limiter.Failed(tries)
		writeError(w, http.StatusUnprocessableEntity, "Your current password is not right.")
		return
	}
	s.limiter.Reset(tries)
	wa, err := passkeyChecker(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	options, session, err := wa.BeginRegistration(u,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			AuthenticatorAttachment: protocol.Platform, // the device itself, not a USB key
			ResidentKey:             protocol.ResidentKeyRequirementRequired,
			RequireResidentKey:      protocol.ResidentKeyRequired(),
			UserVerification:        protocol.VerificationRequired,
		}),
		webauthn.WithExclusions(webauthn.Credentials(u.creds).CredentialDescriptors()), // the same device cannot be added twice
	)
	if err != nil {
		s.fail(w, err)
		return
	}
	ticket, err := s.sealTicket("add", session)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"options": options.Response, "ticket": ticket})
}

func (s *Server) addPasskeyFinish(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Ticket     string          `json:"ticket"`
		Name       string          `json:"name"`
		Credential json.RawMessage `json:"credential"`
	}
	if !decode(w, r, &in) {
		return
	}
	const failed = "This device could not be added. Try again."
	session, ok := s.openTicket("add", in.Ticket)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, failed)
		return
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(in.Credential)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, failed)
		return
	}
	u, err := s.passkeyUser(r, principalOf(r).userID)
	if err != nil {
		s.fail(w, err)
		return
	}
	wa, err := passkeyChecker(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	// this also checks that the ticket was made for the same person
	cred, err := wa.CreateCredential(u, session, parsed)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, failed)
		return
	}
	data, err := json.Marshal(cred)
	if err != nil {
		s.fail(w, err)
		return
	}
	name := []rune(strings.TrimSpace(in.Name))
	if len(name) == 0 {
		name = []rune("Device")
	}
	err = s.store.AddPasskey(r.Context(), u.ID, passkeyHost(r), cred.ID, string(name[:min(len(name), 60)]), string(data))
	switch {
	case errors.Is(err, store.ErrTooManyPasskeys):
		writeError(w, http.StatusUnprocessableEntity, "You can add up to 10 devices. Remove one first.")
	case errors.Is(err, store.ErrPasskeyTaken):
		writeError(w, http.StatusUnprocessableEntity, "This device is already added.")
	case err != nil:
		s.fail(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Server) deletePasskey(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	switch err := s.store.DeletePasskey(r.Context(), principalOf(r).userID, id); {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "Not found.")
	case err != nil:
		s.fail(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
