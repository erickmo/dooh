package server

import (
	"net/http"
	"time"

	"promodisplay/internal/store"
)

// screenOnlineWithin is how recent a connection must be for a screen to count as online. The player keeps its event
// stream open and sends a ping every 25 seconds, and a saved connection is at most one minute old (store.ScreenSeenGap).
const screenOnlineWithin = 3 * time.Minute

// screenConnection says how a screen connects, for the dashboard. "off": the client is turned off, or the screen's
// paid month has run out. "never": no connection yet. "online": connected within screenOnlineWithin. Else "offline".
func screenConnection(st store.Screen, now time.Time) string {
	switch {
	case !st.ClientActive || !st.Paid:
		return "off"
	case !st.LastSeenAt.Valid:
		return "never"
	case now.Sub(st.LastSeenAt.Time) <= screenOnlineWithin:
		return "online"
	default:
		return "offline"
	}
}

// markSeen records a connection of an active, paid screen. A failed write is logged; it never stops the screen.
// A preview opened from the dashboard (its requests carry ?preview) is not a TV, so it is not recorded: the
// dashboard's "connected" must mean a real screen opened the link.
func (s *Server) markSeen(r *http.Request, st store.Screen) {
	if !st.ClientActive || !st.Paid || r.URL.Query().Has("preview") {
		return
	}
	if err := s.store.TouchScreen(r.Context(), st.ID, time.Now()); err != nil {
		s.log.Error("screen connection not saved", "screen", st.ID, "error", err)
	}
}
