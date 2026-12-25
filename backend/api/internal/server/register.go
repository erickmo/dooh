package server

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"promodisplay/internal/auth"
	"promodisplay/internal/mail"
	"promodisplay/internal/store"
)

// Sign-up for new clients. A new client can sign in only after it opens the link sent to its email,
// and enters the password it chose. The replies are the same whether or not an email has an account.
// The account work and the mail run after the reply, so the time taken does not show it either.

const (
	signUpAttemptsPerHour    = 5  // sign-up and resend attempts from one visitor address
	mailsPerRecipientPerHour = 3  // confirm emails to one address, from any path
	verifyTriesPerHour       = 10 // confirm attempts from one visitor address
)

const signUpSentMessage = "Check your email for a link to finish sign-up. If it does not come, send the link again."

// signUpClosedMessage is sent when no mail server or dashboard address is saved, so no one can sign up without a way to confirm.
const signUpClosedMessage = "Sign-up is not open yet."

const confirmSubject = "Confirm your TAMPILNO sign-up"

// signUpHost refuses sign-up on the developer console address. Clients sign up on the dashboard address.
func (s *Server) signUpHost(w http.ResponseWriter, r *http.Request) bool {
	if s.consoleHost != "" && strings.EqualFold(hostName(r.Host), s.consoleHost) {
		writeError(w, http.StatusForbidden, "Clients sign up on the client dashboard address.")
		return false
	}
	return true
}

// signUpStatus tells the sign-up page, before it shows the form, whether sign-up is open at this address and how
// many free screens a new account gets. The website also reads it, for the lowest price of a paid screen (price_from)
// and the price of the first one (price_first). Both are null when no price is saved. popup: whether the website offers the free screens in a window. It is public and changes nothing.
func (s *Server) signUpStatus(w http.ResponseWriter, r *http.Request) {
	sender, _, err := s.signUpSetup(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	free, err := s.store.GetFreeScreens(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	tiers, err := s.store.PriceTiers(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	popup, err := s.store.SitePopup(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	var lowest, first *store.PriceTier
	for i, t := range tiers {
		if t.FromScreens == 1 {
			first = &tiers[i]
		}
		if lowest == nil || t.PricePerMonth < lowest.PricePerMonth {
			lowest = &tiers[i]
		}
	}
	onConsole := s.consoleHost != "" && strings.EqualFold(hostName(r.Host), s.consoleHost)
	writeJSON(w, http.StatusOK, map[string]any{"open": sender != nil && !onConsole, "free_screens": free, "popup": popup, "price_from": lowest, "price_first": first})
}

// visitorAllowed counts one attempt from this visitor and refuses past the hourly cap.
func (s *Server) visitorAllowed(w http.ResponseWriter, r *http.Request) bool {
	if !s.signUpLimiter.Allow(s.clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "Too many sign-up tries from this address. Try again in an hour.")
		return false
	}
	return true
}

// mailKey is the address the per-recipient cap counts. The plus tag is dropped, so a+1@x.com and a+2@x.com
// share one cap. The stored address keeps its tag.
func mailKey(email string) string {
	at := strings.LastIndexByte(email, '@')
	if at < 0 {
		return email
	}
	local := email[:at]
	if plus := strings.IndexByte(local, '+'); plus >= 0 {
		local = local[:plus]
	}
	return local + email[at:]
}

// signUpJob is one sign-up, ready to save and mail after the reply.
type signUpJob struct {
	source                                             string // where the visitor came from, "" when not known
	name, email, zone, passwordHash, token, base, lang string
	sender                                             mail.Sender
}

// signUpSource is what a ref in a sign-up link may look like.
var signUpSource = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,60}$`)

// register checks the form, then saves the sign-up and sends the confirm link after the reply.
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	sender, base, err := s.signUpSetup(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if sender == nil {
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
		Lang     string `json:"lang"`
		Source   string `json:"source"` // the ref in the sign-up link, for the reports
	}
	if !decode(w, r, &in) {
		return
	}
	if !signUpSource.MatchString(in.Source) {
		in.Source = "" // never a reason to refuse a sign-up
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
	// The hash costs the same for every email, so it stays in the request.
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		s.fail(w, err)
		return
	}
	token, err := randomHex(32)
	if err != nil {
		s.fail(w, err)
		return
	}
	job := signUpJob{name: name, email: email, zone: zone, passwordHash: hash, token: token, base: base, lang: mailLang(in.Lang), sender: sender, source: in.Source}
	s.inBackground(mailKey(email), func(ctx context.Context) error { return s.runSignUp(ctx, job) })
	writeJSON(w, http.StatusAccepted, map[string]string{"message": signUpSentMessage})
}

// runSignUp saves the sign-up and sends the confirm email. It runs after the reply.
func (s *Server) runSignUp(ctx context.Context, j signUpJob) error {
	// A confirmed account is left alone: nothing changes and no mail goes out.
	existing, err := s.store.UserByEmail(ctx, j.email)
	if err == nil && existing.Verified {
		return nil
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	// Past the per-address cap nothing changes and no mail goes out.
	if !s.recipientLimiter.Allow(mailKey(j.email)) {
		return nil
	}
	outcome, err := s.store.SignUp(ctx, store.SignUpInput{
		Name: j.name, Email: j.email, PasswordHash: j.passwordHash, TimeZone: j.zone, LinkHash: store.LinkHash(j.token), Source: j.source,
	})
	if err != nil {
		return err
	}
	if outcome == store.SignUpTaken {
		return nil
	}
	subject, body := confirmMail(j.lang, j.base, j.token)
	return j.sender.Send(ctx, j.email, subject, body)
}

// resendSignUp sends a new confirm link to a sign-up that has not confirmed yet. The link goes out after the reply.
func (s *Server) resendSignUp(w http.ResponseWriter, r *http.Request) {
	sender, base, err := s.signUpSetup(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if sender == nil {
		writeError(w, http.StatusServiceUnavailable, signUpClosedMessage)
		return
	}
	if !s.signUpHost(w, r) || !s.visitorAllowed(w, r) {
		return
	}
	var in struct {
		Email string `json:"email"`
		Lang  string `json:"lang"`
	}
	if !decode(w, r, &in) {
		return
	}
	token, err := randomHex(32)
	if err != nil {
		s.fail(w, err)
		return
	}
	email := cleanEmail(in.Email)
	lang := mailLang(in.Lang)
	s.inBackground(mailKey(email), func(ctx context.Context) error {
		return s.runResend(ctx, email, token, base, lang, sender)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"message": signUpSentMessage})
}

// runResend replaces the link of an unconfirmed sign-up and mails the new one. An unknown, confirmed or
// over-cap email changes nothing.
func (s *Server) runResend(ctx context.Context, email, token, base, lang string, sender mail.Sender) error {
	u, err := s.store.UnverifiedClientByEmail(ctx, email)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !s.recipientLimiter.Allow(mailKey(u.Email)) {
		return nil
	}
	err = s.store.ResendEmailCheck(ctx, u.ID, store.LinkHash(token))
	if errors.Is(err, store.ErrNotFound) {
		return nil // confirmed in the meantime; nothing to send
	}
	if err != nil {
		return err
	}
	subject, body := confirmMail(lang, base, token)
	return sender.Send(ctx, u.Email, subject, body)
}

// verifySignUp opens a confirm link and checks the password chosen at sign-up. Only then is the email confirmed.
func (s *Server) verifySignUp(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	// A confirm that works gives a session, so an address that sign-in has blocked for wrong passwords is refused here too.
	if s.limiter.Blocked(ip) {
		writeError(w, http.StatusTooManyRequests, tooManyWrongTries)
		return
	}
	if !s.verifyLimiter.Allow(ip) {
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
	userID, err := s.store.VerifyEmail(r.Context(), store.LinkHash(in.Token), func(hash string) bool {
		return auth.CheckPassword(in.Password, hash)
	})
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, s.sessionReply(r, userID, "verified"))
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

// sessionReply is the answer to an email link that worked: a confirm ("verified") or a password reset ("reset").
// The person has just shown the link from their inbox and the account's password (or chosen a new one), which is
// more than sign-in asks, so the reply also signs them in. The gates of sign-in still apply: a client that is
// turned off, or a request on the console address, gets no session. What the link did stays done either way, and
// the person can sign in the usual way.
func (s *Server) sessionReply(r *http.Request, userID int64, status string) map[string]any {
	reply := map[string]any{"status": status}
	u, err := s.store.UserByID(r.Context(), userID)
	if err != nil {
		s.log.Error("email link: could not load the sign-in for a session", "error", err)
		return reply
	}
	if u.Role != "client" || !u.ClientActive || s.wrongAddress(r, u.Role) != "" {
		return reply
	}
	token, exp := s.tokens.Issue(u.ID)
	reply["token"], reply["expires_at"], reply["role"], reply["client_role"] = token, exp, u.Role, u.ClientRole
	return reply
}

// inBackground runs one sign-up job after the reply has gone out. The job gets its own 30 second limit. A failure
// is only logged, without the address: the person can ask for the link again.
// key is the address the job is about. Jobs for one key run in the order their requests came in, so a resend
// never runs before the sign-up it follows. The place in line is taken here, before the reply.
func (s *Server) inBackground(key string, job func(ctx context.Context) error) {
	done := make(chan struct{})
	s.jobs.mu.Lock()
	prev := s.jobs.last[key]
	s.jobs.last[key] = done
	s.jobs.mu.Unlock()
	s.mailWG.Add(1)
	go func() {
		defer s.mailWG.Done()
		defer func() {
			s.jobs.mu.Lock()
			if s.jobs.last[key] == done {
				delete(s.jobs.last, key)
			}
			s.jobs.mu.Unlock()
			close(done)
		}()
		if prev != nil {
			<-prev
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := job(ctx); err != nil {
			s.log.Error("sign-up step failed", "err", err)
		}
	}()
}

// jobOrder holds, for each address, the done channel of its newest sign-up job.
type jobOrder struct {
	mu   sync.Mutex
	last map[string]chan struct{}
}

// confirmMail is the subject and text of the confirm email, in the language of the sign-up page: Indonesian for "id",
// English otherwise. The link uses the dashboard address saved in the console,
// never the address the request came in on.
func confirmMail(lang, base, token string) (subject, body string) {
	link := base + "/verify?token=" + token
	if lang == "id" {
		return "Konfirmasi pendaftaran TAMPILNO Anda",
			"Halo,\n\nBuka tautan ini untuk mengonfirmasi email Anda, lalu ketik kata sandi yang Anda pilih saat mendaftar. Setelah itu Anda langsung masuk ke dasbor. Tautan berlaku satu kali dan selama 24 jam.\n\n" +
				link + "\n\nJika Anda tidak mendaftar, abaikan email ini.\n"
	}
	return confirmSubject,
		"Hello,\n\nOpen this link to confirm your email, then type the password you chose at sign-up. You are then signed in to your dashboard. It works once and for 24 hours.\n\n" +
			link + "\n\nIf you did not sign up, ignore this email.\n"
}

// mailLang is the language of a confirm email: "id" when the sign-up page was in Indonesian, "en" for anything else.
func mailLang(lang string) string {
	if strings.EqualFold(strings.TrimSpace(lang), "id") {
		return "id"
	}
	return "en"
}
