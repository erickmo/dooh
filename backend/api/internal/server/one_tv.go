package server

import (
	"net/http"
	"regexp"
	"time"

	"promodisplay/internal/store"
)

// tvName is what the player sends as ?tv=: a random name for the browser and one for the page.
var tvName = regexp.MustCompile(`^([a-z0-9]{6,40})\.([a-z0-9]{6,40})$`)

// holdTV checks that this TV may show the screen (see store.HoldScreen). It returns why not, or "". A preview from the
// dashboard holds nothing: the player marks it as a preview and stops it after 10 minutes.
func (s *Server) holdTV(r *http.Request, st store.Screen) (string, error) {
	q := r.URL.Query()
	if q.Has("preview") {
		return "", nil
	}
	device, tab := "", ""
	if m := tvName.FindStringSubmatch(q.Get("tv")); m != nil {
		device, tab = m[1], m[2]
	}
	return s.store.HoldScreen(r.Context(), st.Key, device, tab, q.Has("open"), time.Now())
}

// tvAllowed is holdTV for a request: it answers 409 with the reason, and returns false, when the TV may not show the screen.
func (s *Server) tvAllowed(w http.ResponseWriter, r *http.Request, st store.Screen) bool {
	reason, err := s.holdTV(r, st)
	if err != nil {
		s.fail(w, err)
		return false
	}
	if reason != "" {
		noStore(w)
		writeJSON(w, http.StatusConflict, map[string]string{"error": "This screen is in use on another TV.", "reason": reason})
		return false
	}
	return true
}
