package server

import (
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"strings"

	"promodisplay/internal/store"
)

// TV codes: six digits that stand in for a screen's long link while a person sets up a TV.
// The dashboard asks for a code for one screen (owner or editor). The TV's browser opens /tv, a small public page,
// and sends the code; the answer is the screen's address, and the page goes there. A code lasts
// store.TVCodeMinutes and works once (see store/tv_code.go).
//
// What a right guess gives: the address of one screen, which shows that client's promo slides. To keep guessing
// out, one visitor address gets tvCodeTriesPerHour tries an hour, and codes exist only while someone sets up a TV.

// tvCodeTriesPerHour is how many codes one visitor address may send in an hour, right or wrong.
const tvCodeTriesPerHour = 20

//go:embed tv.html
var tvPage []byte

var tvCodeShape = regexp.MustCompile(`^[0-9]{6}$`)

// randomTVCode makes six random digits.
func randomTVCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// newTVCode makes the one live code of a screen. An older code of the screen stops working.
func (s *Server) newTVCode(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	code, until, err := s.store.NewTVCode(r.Context(), clientID(r), id, randomTVCode)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"code": code, "expires_at": until, "minutes": store.TVCodeMinutes})
}

// useTVCode is what the /tv page calls: a live code gives the address of its screen, once. It is public.
func (s *Server) useTVCode(w http.ResponseWriter, r *http.Request) {
	if !s.tvCodeLimiter.Allow(s.clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "Too many tries. Try again in an hour.")
		return
	}
	var in struct {
		Code string `json:"code"`
	}
	if !decode(w, r, &in) {
		return
	}
	// the dashboard shows the code as "123 456", so spaces between the digits are dropped
	code := strings.ReplaceAll(in.Code, " ", "")
	if !tvCodeShape.MatchString(code) {
		writeError(w, http.StatusUnprocessableEntity, "Enter the 6 digits of the TV code.")
		return
	}
	key, err := s.store.UseTVCode(r.Context(), code)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "That code is not right, or it has run out. Get a new code on the screen page.")
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	noStore(w)
	writeJSON(w, http.StatusOK, map[string]string{"path": "/screen/" + key + "/"})
}

// tvCodePage serves the page a TV opens to type its code. It loads one script of its own (/player/tv.js) and may
// call this server only.
func (s *Server) tvCodePage(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-cache")
	w.Write(tvPage)
}
