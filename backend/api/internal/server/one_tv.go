package server

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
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

// moreScreens is what a TV that was refused shows to get a screen of its own: the address of the purchase form, that address
// as a QR code for a phone, and today's price of one more screen for a month. The price is 0 when none is saved. A client
// that is not billed only adds a screen, so it gets the screens page and no price.
func (s *Server) moreScreens(w http.ResponseWriter, r *http.Request) {
	st, ok := s.screenByKey(w, r)
	if !ok {
		return
	}
	base, err := s.store.GetDashboardAddress(r.Context())
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, err)
		return
	}
	if base == "" {
		base = "http://" + r.Host
		if r.TLS != nil || s.trustProxy {
			base = "https://" + r.Host
		}
	}
	link := strings.TrimRight(base, "/") + "/billing?dialog=buy-quota"
	q, err := s.store.QuoteQuota(r.Context(), st.ClientID, 1)
	if errors.Is(err, store.ErrBillingOff) {
		link = strings.TrimRight(base, "/") + "/screens"
	} else if err != nil {
		s.log.Warn("no price for one more screen", "client", st.ClientID, "error", err) // the page still sells, without a price
		q.Total = 0
	}
	noStore(w)
	writeJSON(w, http.StatusOK, map[string]any{"url": link, "qr": qrImage(link), "price": q.Total})
}
