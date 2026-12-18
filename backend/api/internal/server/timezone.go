package server

import (
	"net/http"
	"time"
)

// defaultTimeZone is used when a client has no zone saved. Go reads "" as UTC without an error,
// which would quietly count days in the wrong zone.
const defaultTimeZone = "Asia/Jakarta"

// A client picks the zone its own times and "today" use. Any IANA name is allowed, except "Local",
// which would mean the server's own zone.
func validTimeZone(name string) bool {
	if name == "" || len(name) > 64 || name == "Local" {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}

// clientLocation returns the zone a client's days are counted in. An empty name means defaultTimeZone.
func clientLocation(name string) (*time.Location, error) {
	if name == "" {
		name = defaultTimeZone
	}
	return time.LoadLocation(name)
}

type timeZoneDTO struct {
	TimeZone string `json:"time_zone"`
}

// getTimeZone sends the signed-in client's zone.
func (s *Server) getTimeZone(w http.ResponseWriter, r *http.Request) {
	c, err := s.store.GetClient(r.Context(), clientID(r))
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	writeJSON(w, http.StatusOK, timeZoneDTO{TimeZone: c.TimeZone})
}

// saveTimeZone changes the signed-in client's zone.
func (s *Server) saveTimeZone(w http.ResponseWriter, r *http.Request) {
	var in timeZoneDTO
	if !decode(w, r, &in) {
		return
	}
	if !validTimeZone(in.TimeZone) {
		writeError(w, http.StatusUnprocessableEntity, "Pick a time zone from the list.")
		return
	}
	if err := s.store.SetClientTimeZone(r.Context(), clientID(r), in.TimeZone); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, timeZoneDTO{TimeZone: in.TimeZone})
}
