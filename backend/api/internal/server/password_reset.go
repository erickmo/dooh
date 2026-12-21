package server

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"promodisplay/internal/auth"
	"promodisplay/internal/mail"
	"promodisplay/internal/store"
)

// Password reset by email, for a client who forgot the password. The person asks for a link on the sign-in page;
// the link opens a page that sets a new password. It follows the rules of sign-up (register.go): the reply is the
// same whether or not the email has an account, the work and the email happen after the reply, and the link is
// built from the dashboard address saved in the console, never from the address the request came in on.
// Only a client whose email is confirmed gets a link. Developers do not: they have no page for it.

const (
	resetRequestsPerHour = 5  // "forgot password" requests from one visitor address
	resetMailsPerHour    = 3  // reset emails to one address; counted apart from sign-up emails
	resetTriesPerHour    = 10 // new-password tries from one visitor address
)

// resetSentMessage is the reply to every "forgot password" request that was taken.
const resetSentMessage = "If this email has an account, a link to set a new password is on its way."

// resetClosedMessage is sent when no mail server or dashboard address is saved, so no link can be sent.
const resetClosedMessage = "Password reset by email is not open yet. Ask the person who set up your account."

const resetBadLink = "This link is wrong or has expired. Ask for a new link on the sign-in page."

// forgotPassword takes an email and, after the reply, sends a reset link to it when it belongs to a confirmed client.
func (s *Server) forgotPassword(w http.ResponseWriter, r *http.Request) {
	sender, base, err := s.signUpSetup(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if sender == nil {
		writeError(w, http.StatusServiceUnavailable, resetClosedMessage)
		return
	}
	if msg := s.wrongAddress(r, "client"); msg != "" {
		writeError(w, http.StatusForbidden, msg)
		return
	}
	if !s.resetLimiter.Allow(s.clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "Too many tries. Try again in an hour.")
		return
	}
	var in struct {
		Email string `json:"email"`
		Lang  string `json:"lang"`
	}
	if !decode(w, r, &in) {
		return
	}
	email := cleanEmail(in.Email)
	if !mail.ValidAddress(email) {
		writeError(w, http.StatusUnprocessableEntity, "Enter a valid email address.")
		return
	}
	token, err := randomHex(32)
	if err != nil {
		s.fail(w, err)
		return
	}
	lang := mailLang(in.Lang)
	s.inBackground(mailKey(email), func(ctx context.Context) error {
		return s.runForgot(ctx, email, token, base, lang, sender)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"message": resetSentMessage})
}

// runForgot stores a reset link and mails it. It runs after the reply. An unknown email, a sign-up that has not
// confirmed yet, a developer, or an address past its hourly cap changes nothing and gets no mail.
func (s *Server) runForgot(ctx context.Context, email, token, base, lang string, sender mail.Sender) error {
	u, err := s.store.UserByEmail(ctx, email)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if u.Role != "client" || !u.Verified {
		return nil
	}
	if !s.resetMailLimiter.Allow(mailKey(u.Email)) {
		return nil
	}
	if err := s.store.AddPasswordReset(ctx, u.ID, store.LinkHash(token)); err != nil {
		return err
	}
	subject, body := resetMail(lang, base, token)
	return sender.Send(ctx, u.Email, subject, body)
}

// resetPassword opens a reset link and sets the new password. A reset that works also signs the person in, under
// the gates of sign-in (see sessionReply): they have just shown the link from their inbox and chosen the password.
func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	// clients set a new password on the dashboard address, the same as asking for the link
	if msg := s.wrongAddress(r, "client"); msg != "" {
		writeError(w, http.StatusForbidden, msg)
		return
	}
	ip := s.clientIP(r)
	if s.limiter.Blocked(ip) {
		writeError(w, http.StatusTooManyRequests, tooManyWrongTries)
		return
	}
	if !s.resetTryLimiter.Allow(ip) {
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
	if len(in.Token) != 64 {
		writeError(w, http.StatusUnprocessableEntity, resetBadLink)
		return
	}
	if len(in.Password) < 8 || len(in.Password) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "The password must be 8 to 200 characters.")
		return
	}
	// the token is hex: a link typed or pasted in capitals is the same link
	linkHash := store.LinkHash(strings.ToLower(in.Token))
	// The slow password hash is made only for a link that can still be used.
	err := s.store.PasswordResetLive(r.Context(), linkHash)
	var userID int64
	if err == nil {
		var hash string
		if hash, err = auth.HashPassword(in.Password); err != nil {
			s.fail(w, err)
			return
		}
		userID, err = s.store.ResetPassword(r.Context(), linkHash, hash)
	}
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, s.sessionReply(r, userID, "reset"))
	case errors.Is(err, store.ErrLinkUsed):
		writeError(w, http.StatusUnprocessableEntity, "This link was already used, or a newer link replaced it. Ask for a new link on the sign-in page.")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusUnprocessableEntity, resetBadLink)
	default:
		s.fail(w, err)
	}
}

// resetMail is the subject and text of the reset email, in the language of the page it was asked from:
// Indonesian for "id", English otherwise.
func resetMail(lang, base, token string) (subject, body string) {
	link := base + "/reset?token=" + token
	if lang == "id" {
		return "Atur kata sandi TAMPILNO yang baru",
			"Halo,\n\nAda permintaan untuk mengatur kata sandi baru bagi akun TAMPILNO dengan email ini. Buka tautan ini untuk memilih kata sandi baru. Tautan berlaku satu kali dan selama 1 jam.\n\n" +
				link + "\n\nJika Anda tidak memintanya, abaikan email ini. Kata sandi Anda tidak berubah.\n"
	}
	return "Set a new TAMPILNO password",
		"Hello,\n\nSomeone asked to set a new password for the TAMPILNO account of this email. Open this link to choose a new password. It works once and for 1 hour.\n\n" +
			link + "\n\nIf you did not ask for this, ignore this email. Your password stays the same.\n"
}
