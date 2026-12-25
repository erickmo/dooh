package server

import (
	"net/http"
	"time"

	"promodisplay/internal/store"
)

// A screen tells the server what it showed, and the client reads it per group and month. When a screen was connected is
// noted by the server itself (see markSeen).

const (
	screenOnlineDays = 14
	// a screen without internet keeps its numbers and sends them later; it drops what is older than about 3 days
	shownMaxAgo = 75 * 3600
	// one report covers 15 minutes at most; the rest is room for a slow TV
	shownMaxSeconds = 20 * 60
	shownMaxItems   = 1000
)

// screenShown saves what a screen showed: {"ago": seconds since then, "shown": {"<content id>": [times, seconds]}}.
// The TV's own clock is often wrong, so it sends how long ago it was and not the time.
// shortcut: the key in the screen's link is the only check, so a client can raise its own numbers; upgrade to signed
// reports when someone else must be able to trust them without the client.
func (s *Server) screenShown(w http.ResponseWriter, r *http.Request) {
	st, ok := s.screenByKey(w, r)
	if !ok {
		return
	}
	if !st.ClientActive || !st.Paid {
		turnedOff(w, st)
		return
	}
	var in struct {
		Ago   int              `json:"ago"`
		Shown map[int64][2]int `json:"shown"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10) // room for more than shownMaxItems
	if !decode(w, r, &in) {
		return
	}
	valid := in.Ago >= 0 && in.Ago <= shownMaxAgo && len(in.Shown) <= shownMaxItems
	shown := make(map[int64]store.Shown, len(in.Shown))
	for id, n := range in.Shown {
		// a slide is on for a second at least, so it cannot come on more often than that
		valid = valid && n[0] >= 0 && n[1] >= 0 && n[1] <= shownMaxSeconds && n[0] <= n[1]+1
		shown[id] = store.Shown{Times: n[0], Seconds: n[1]}
	}
	if !valid {
		writeError(w, http.StatusBadRequest, "These numbers are not possible.")
		return
	}
	zone, err := clientLocation(st.ClientTimeZone)
	if err != nil {
		s.fail(w, err)
		return
	}
	day := time.Now().Add(-time.Duration(in.Ago) * time.Second).In(zone).Format(time.DateOnly)
	if err := s.store.AddShown(r.Context(), st.ID, st.GroupID, day, shown); err != nil {
		s.fail(w, err)
		return
	}
	// the report also renews the TV's hold on the screen, for a TV whose event stream does not stay open. The numbers count
	// either way: they are from before.
	if _, err := s.holdTV(r, st); err != nil {
		s.log.Error("could not check the TV of a screen", "screen", st.ID, "error", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// zoneOf finds the signed-in client's time zone. It writes the error answer when it cannot.
func (s *Server) zoneOf(w http.ResponseWriter, r *http.Request) (*time.Location, bool) {
	c, err := s.store.GetClient(r.Context(), clientID(r))
	if s.lookupFailed(w, err, "Client not found.") {
		return nil, false
	}
	zone, err := clientLocation(c.TimeZone)
	if err != nil {
		s.fail(w, err)
		return nil, false
	}
	return zone, true
}

// groupShown sends one month of a group (?month=2026-12; this month when it is left out).
func (s *Server) groupShown(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := s.store.GetGroup(r.Context(), clientID(r), id); s.lookupFailed(w, err, "Group not found.") {
		return
	}
	zone, ok := s.zoneOf(w, r)
	if !ok {
		return
	}
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().In(zone).Format("2006-01")
	}
	first, err := time.ParseInLocation("2006-01", month, zone)
	if err != nil {
		writeError(w, http.StatusBadRequest, "The month must look like 2026-12.")
		return
	}
	out, err := s.store.GroupShown(r.Context(), id, first)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// screenOnline sends when one screen was connected in the last 14 days.
func (s *Server) screenOnline(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := s.store.GetScreen(r.Context(), clientID(r), id); s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	zone, ok := s.zoneOf(w, r)
	if !ok {
		return
	}
	out, err := s.store.ScreenOnline(r.Context(), id, screenOnlineDays, zone, time.Now())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
