package server

// Developer console API for the mail server that sends sign-up confirm emails, and the test send.
// The password is stored encrypted and is never sent back.

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"promodisplay/internal/mail"
	"promodisplay/internal/store"
)

var mailHost = regexp.MustCompile(`^[A-Za-z0-9.-]{1,255}$`)

const (
	mailTestSubject = "Promo Display mail test"
	mailTestBody    = "This is a test email from Promo Display. Sign-up emails use this mail server."
)

type mailDTO struct {
	Host          string `json:"host"`
	Port          int    `json:"port"`
	Username      string `json:"username"`
	From          string `json:"from"`
	PasswordSaved bool   `json:"password_saved"`
	Configured    bool   `json:"configured"`
}

// toMailDTO is for saved settings. Nothing saved is the zero value: all empty, configured false.
func toMailDTO(v store.MailSettings) mailDTO {
	return mailDTO{
		Host: v.Host, Port: v.Port, Username: v.Username, From: v.From,
		PasswordSaved: v.PasswordEnc != "", Configured: true,
	}
}

func (s *Server) getMail(w http.ResponseWriter, r *http.Request) {
	v, err := s.store.GetMailSettings(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, mailDTO{})
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMailDTO(v))
}

// saveMail saves the mail server. A blank password keeps the saved one.
func (s *Server) saveMail(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		Username string `json:"username"`
		From     string `json:"from"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Host = strings.TrimSpace(in.Host)
	in.Username = strings.TrimSpace(in.Username)
	in.From = strings.TrimSpace(in.From)
	if msg := checkMail(in.Host, in.Port, in.Username, in.From, in.Password); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	cur, err := s.store.GetMailSettings(r.Context())
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, err)
		return
	}
	v := store.MailSettings{Host: in.Host, Port: in.Port, Username: in.Username, From: in.From, PasswordEnc: cur.PasswordEnc}
	if in.Password != "" {
		sealed, err := s.box.Seal(in.Password)
		if err != nil {
			s.fail(w, err)
			return
		}
		v.PasswordEnc = sealed
	}
	if err := s.store.SaveMailSettings(r.Context(), v); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMailDTO(v))
}

// checkMail returns a message for the first problem with the mail server setup, or "".
func checkMail(host string, port int, username, from, password string) string {
	switch {
	case !mailHost.MatchString(host):
		return "The mail server must be a host name, for example smtp.example.com."
	case port < 1 || port > 65535:
		return "The port must be a number from 1 to 65535. Usually 587."
	case len(username) > 255 || strings.ContainsAny(username, "\r\n"):
		return "The user name must be 255 characters or fewer, on one line."
	case len(from) > 255 || !mail.ValidAddress(from):
		return "Enter a valid sender address, for example noreply@example.com."
	case len(password) > 256 || strings.ContainsAny(password, "\r\n"):
		return "The password must be 256 characters or fewer, on one line."
	}
	return ""
}

// testMail sends one test email to the developer who is signed in. The reply never has the password in it.
func (s *Server) testMail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sender, err := s.savedSender(ctx)
	if err != nil {
		s.fail(w, err)
		return
	}
	if sender == nil {
		writeError(w, http.StatusUnprocessableEntity, "Save the mail server first.")
		return
	}
	u, err := s.store.UserByID(ctx, principalOf(r).userID)
	if err != nil {
		s.fail(w, err)
		return
	}
	if err := sender.Send(ctx, u.Email, mailTestSubject, mailTestBody); err != nil {
		msg := err.Error()
		if v, err := s.store.GetMailSettings(ctx); err == nil && v.PasswordEnc != "" {
			if plain, err := s.box.Open(v.PasswordEnc); err == nil && plain != "" {
				msg = strings.ReplaceAll(msg, plain, "")
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": msg})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Test email sent to " + u.Email + "."})
}

// savedSender returns the mail sender built from the saved mail server, or nil when none is saved.
// A test sender replaces it in the tests.
func (s *Server) savedSender(ctx context.Context) (mail.Sender, error) {
	if s.mailOverride != nil {
		return s.mailOverride, nil
	}
	v, err := s.store.GetMailSettings(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	password := ""
	if v.PasswordEnc != "" {
		if password, err = s.box.Open(v.PasswordEnc); err != nil {
			return nil, err
		}
	}
	return mail.SMTP{Host: v.Host, Port: v.Port, User: v.Username, Password: password, From: v.From}, nil
}

// signUpSetup returns the sender for confirm emails and the client dashboard address used in their links.
// A nil sender means sign-up is closed: the dashboard address or the mail server is not set.
// A saved mail server always wins; the log is used only when none is saved and logLinks is on.
func (s *Server) signUpSetup(ctx context.Context) (mail.Sender, string, error) {
	base, err := s.store.GetDashboardAddress(ctx)
	if errors.Is(err, store.ErrNotFound) || (err == nil && base == "") {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	sender, err := s.savedSender(ctx)
	if err != nil {
		return nil, "", err
	}
	if sender == nil && s.logLinks {
		sender = mail.Logger{Log: s.log} // development only
	}
	return sender, strings.TrimRight(base, "/"), nil
}
