package server

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"promodisplay/internal/auth"
	"promodisplay/internal/mail"
	"promodisplay/internal/store"
)

// Sign-up for new clients. A new client can sign in only after it opens the link sent to its email.
// The replies do not say whether an email already has an account, so sign-up cannot be used to
// find out who has one.

// signUpAttemptsPerHour caps sign-up and resend attempts per visitor address. Every attempt counts,
// not only failed ones.
const signUpAttemptsPerHour = 5

const signUpSentMessage = "Check your email for a link to finish sign-up. If it does not come, send the link again."

// signUpClosedMessage is sent when no mail server is set up, so no one can sign up without a way to confirm.
const signUpClosedMessage = "Sign-up is not open yet."

// signUpHost refuses sign-up on the developer console address. Clients sign up on the dashboard address.
func (s *Server) signUpHost(w http.ResponseWriter, r *http.Request) bool {
	if s.consoleHost != "" && strings.EqualFold(hostName(r.Host), s.consoleHost) {
		writeError(w, http.StatusForbidden, "Clients sign up on the client dashboard address.")
		return false
	}
	return true
}

// signUpAllowed counts one attempt from this visitor and refuses when the hourly cap is reached.
func (s *Server) signUpAllowed(w http.ResponseWriter, r *http.Request) bool {
	ip := s.clientIP(r)
	if s.signUpLimiter.Blocked(ip) {
		writeError(w, http.StatusTooManyRequests, "Too many sign-up tries from this address. Try again in an hour.")
		return false
	}
	s.signUpLimiter.Failed(ip)
	return true
}

// register makes a new client and emails it the confirm link.
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if s.mailer == nil {
		writeError(w, http.StatusServiceUnavailable, signUpClosedMessage)
		return
	}
	if !s.signUpHost(w, r) || !s.signUpAllowed(w, r) {
		return
	}
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		TimeZone string `json:"time_zone"`
	}
	if !decode(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	email := cleanEmail(in.Email)
	zone := strings.TrimSpace(in.TimeZone)
	if zone == "" {
		zone = defaultTimeZone
	}
	switch {
	case name == "" || utf8.RuneCountInString(name) > 100:
		writeError(w, http.StatusUnprocessableEntity, "Enter your company name, up to 100 letters.")
		return
	case !mail.ValidAddress(email):
		writeError(w, http.StatusUnprocessableEntity, "Enter a valid email address.")
		return
	case len(in.Password) < 8 || len(in.Password) > 200:
		writeError(w, http.StatusUnprocessableEntity, "The password must be 8 to 200 characters.")
		return
	case !validTimeZone(zone):
		writeError(w, http.StatusUnprocessableEntity, "Pick a time zone from the list.")
		return
	}
	ctx := r.Context()
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		s.fail(w, err)
		return
	}
	// An email that already has an account gets the same reply and no mail, so the reply does not show it.
	if _, err := s.store.UserByEmail(ctx, email); err == nil {
		writeJSON(w, http.StatusAccepted, map[string]string{"message": signUpSentMessage})
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		s.fail(w, err)
		return
	}
	token, err := randomHex(32)
	if err != nil {
		s.fail(w, err)
		return
	}
	// The mail goes out before the account is saved. If the mail fails, no account is left behind
	// that the person can never confirm.
	if err := s.mailer.Send(ctx, email, confirmSubject, confirmBody(s.dashboardURL, token)); err != nil {
		s.log.Error("sign-up email not sent", "err", err)
		writeError(w, http.StatusServiceUnavailable, "We could not send the email. Try again in a few minutes.")
		return
	}
	err = s.store.RegisterClient(ctx, name, email, hash, zone, store.LinkHash(token))
	if err != nil && !errors.Is(err, store.ErrEmailTaken) {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"message": signUpSentMessage})
}

// resendSignUp sends a new confirm link to a sign-up that has not confirmed yet.
func (s *Server) resendSignUp(w http.ResponseWriter, r *http.Request) {
	if s.mailer == nil {
		writeError(w, http.StatusServiceUnavailable, signUpClosedMessage)
		return
	}
	if !s.signUpHost(w, r) || !s.signUpAllowed(w, r) {
		return
	}
	var in struct {
		Email string `json:"email"`
	}
	if !decode(w, r, &in) {
		return
	}
	ctx := r.Context()
	u, err := s.store.UnverifiedClientByEmail(ctx, cleanEmail(in.Email))
	switch {
	case errors.Is(err, store.ErrNotFound):
		// Same reply as a real resend, so the reply does not show which emails have a sign-up.
	case err != nil:
		s.fail(w, err)
		return
	default:
		token, err := randomHex(32)
		if err != nil {
			s.fail(w, err)
			return
		}
		if err := s.mailer.Send(ctx, u.Email, confirmSubject, confirmBody(s.dashboardURL, token)); err != nil {
			s.log.Error("confirm link not resent", "err", err)
			break
		}
		if err := s.store.ResendEmailCheck(ctx, u.ID, store.LinkHash(token)); err != nil && !errors.Is(err, store.ErrNotFound) {
			s.fail(w, err)
			return
		}
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"message": signUpSentMessage})
}

// verifySignUp opens a confirm link and marks the email as confirmed.
func (s *Server) verifySignUp(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &in) {
		return
	}
	const badLink = "This link is wrong or has expired. Send a new link from the sign-up page."
	if len(in.Token) != 64 {
		writeError(w, http.StatusUnprocessableEntity, badLink)
		return
	}
	err := s.store.VerifyEmail(r.Context(), store.LinkHash(in.Token))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnprocessableEntity, badLink)
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "verified"})
}

const confirmSubject = "Confirm your Promo Display sign-up"

// confirmBody is the text of the confirm email. The link uses the dashboard address from the server
// settings, never the address the request came in on.
func confirmBody(dashboardURL, token string) string {
	return fmt.Sprintf("Hello,\n\nOpen this link to confirm your email. It works once and for 24 hours.\n\n%s/verify?token=%s\n\nIf you did not sign up, ignore this email.\n",
		dashboardURL, token)
}
