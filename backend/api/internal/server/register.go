package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"promodisplay/internal/auth"
	"promodisplay/internal/mail"
	"promodisplay/internal/store"
)

// Sign-up for new clients. A new client can sign in only after it opens the link sent to its email,
// and enters the password it chose. The replies are the same whether or not an email has an account,
// and mail goes out in the background, so the time taken does not show it either.

const (
	signUpAttemptsPerHour    = 5  // sign-up and resend attempts from one visitor address
	mailsPerRecipientPerHour = 3  // confirm emails to one address, from any path
	verifyTriesPerHour       = 10 // confirm attempts from one visitor address
)

const signUpSentMessage = "Check your email for a link to finish sign-up. If it does not come, send the link again."

// signUpClosedMessage is sent when no mail server is set up, so no one can sign up without a way to confirm.
const signUpClosedMessage = "Sign-up is not open yet."

const confirmSubject = "Confirm your Promo Display sign-up"

// signUpHost refuses sign-up on the developer console address. Clients sign up on the dashboard address.
func (s *Server) signUpHost(w http.ResponseWriter, r *http.Request) bool {
	if s.consoleHost != "" && strings.EqualFold(hostName(r.Host), s.consoleHost) {
		writeError(w, http.StatusForbidden, "Clients sign up on the client dashboard address.")
		return false
	}
	return true
}

// visitorAllowed counts one attempt from this visitor and refuses past the hourly cap.
func (s *Server) visitorAllowed(w http.ResponseWriter, r *http.Request) bool {
	if !s.signUpLimiter.Allow(s.clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "Too many sign-up tries from this address. Try again in an hour.")
		return false
	}
	return true
}

// register makes a new client, or replaces an unconfirmed sign-up, and emails the confirm link.
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if s.mailer == nil {
		writeError(w, http.StatusServiceUnavailable, signUpClosedMessage)
		return
	}
	if !s.signUpHost(w, r) || !s.visitorAllowed(w, r) {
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
	// A confirmed account is left alone and gets the same reply, with no mail.
	existing, err := s.store.UserByEmail(ctx, email)
	if err == nil && existing.Verified {
		writeJSON(w, http.StatusAccepted, map[string]string{"message": signUpSentMessage})
		return
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, err)
		return
	}
	// Past the per-address cap nothing changes and no mail goes out. The reply stays the same.
	if !s.recipientLimiter.Allow(email) {
		writeJSON(w, http.StatusAccepted, map[string]string{"message": signUpSentMessage})
		return
	}
	token, err := randomHex(32)
	if err != nil {
		s.fail(w, err)
		return
	}
	outcome, err := s.store.SignUp(ctx, store.SignUpInput{
		Name: name, Email: email, PasswordHash: hash, TimeZone: zone, LinkHash: store.LinkHash(token),
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	if outcome != store.SignUpTaken {
		s.sendInBackground(email, confirmSubject, confirmBody(s.dashboardURL, token))
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"message": signUpSentMessage})
}

// resendSignUp sends a new confirm link to a sign-up that has not confirmed yet.
func (s *Server) resendSignUp(w http.ResponseWriter, r *http.Request) {
	if s.mailer == nil {
		writeError(w, http.StatusServiceUnavailable, signUpClosedMessage)
		return
	}
	if !s.signUpHost(w, r) || !s.visitorAllowed(w, r) {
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
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, err)
		return
	}
	// Unknown, confirmed, or over the cap: the same reply, and nothing is sent.
	if err == nil && s.recipientLimiter.Allow(u.Email) {
		token, err := randomHex(32)
		if err != nil {
			s.fail(w, err)
			return
		}
		err = s.store.ResendEmailCheck(ctx, u.ID, store.LinkHash(token))
		switch {
		case err == nil:
			s.sendInBackground(u.Email, confirmSubject, confirmBody(s.dashboardURL, token))
		case errors.Is(err, store.ErrNotFound):
			// confirmed in the meantime; nothing to send
		default:
			s.fail(w, err)
			return
		}
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"message": signUpSentMessage})
}

// verifySignUp opens a confirm link and checks the password chosen at sign-up. Only then is the email confirmed.
func (s *Server) verifySignUp(w http.ResponseWriter, r *http.Request) {
	if !s.verifyLimiter.Allow(s.clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "Too many tries. Try again in an hour.")
		return
	}
	var in struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	const badLink = "This link is wrong or has expired. Send a new link from the sign-up page."
	if len(in.Token) != 64 {
		writeError(w, http.StatusUnprocessableEntity, badLink)
		return
	}
	if in.Password == "" {
		writeError(w, http.StatusUnprocessableEntity, "Enter the password you chose at sign-up.")
		return
	}
	err := s.store.VerifyEmail(r.Context(), store.LinkHash(in.Token), func(hash string) bool {
		return auth.CheckPassword(in.Password, hash)
	})
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]string{"status": "verified"})
	case errors.Is(err, store.ErrLinkUsed):
		writeError(w, http.StatusUnprocessableEntity, "This link was already used, or a newer link replaced it. Sign in instead, or send a new link.")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusUnprocessableEntity, badLink)
	case errors.Is(err, store.ErrWrongPassword):
		writeError(w, http.StatusUnprocessableEntity, "That is not the password you chose at sign-up.")
	default:
		s.fail(w, err)
	}
}

// sendInBackground sends one email without making the request wait. A failure is only logged: the
// sign-up stays, and the person can ask for the link again.
func (s *Server) sendInBackground(to, subject, body string) {
	s.mailWG.Add(1)
	go func() {
		defer s.mailWG.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.mailer.Send(ctx, to, subject, body); err != nil {
			s.log.Error("sign-up email not sent", "err", err)
		}
	}()
}

// confirmBody is the text of the confirm email. The link uses the dashboard address from the server
// settings, never the address the request came in on.
func confirmBody(dashboardURL, token string) string {
	return fmt.Sprintf("Hello,\n\nOpen this link to confirm your email, then type the password you chose at sign-up. It works once and for 24 hours.\n\n%s/verify?token=%s\n\nIf you did not sign up, ignore this email.\n",
		dashboardURL, token)
}
