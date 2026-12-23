package server

import (
	"net/http"
	"time"
)

// Read-only figures for the developer console's client page. Nothing here changes data.

type promoSummaryDTO struct {
	Total        int        `json:"total"`
	Running      int        `json:"running"`
	Ended        int        `json:"ended"`
	StartingSoon int        `json:"starting_soon"`
	NewestAt     *time.Time `json:"newest_at"`
}

// promoSummary counts a client's promo slides by their dates and times, on the client's own clock.
func (s *Server) promoSummary(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	c, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	zone, err := clientLocation(c.TimeZone)
	if err != nil {
		s.fail(w, err)
		return
	}
	sum, err := s.store.PromoSummary(r.Context(), id, time.Now().In(zone))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, promoSummaryDTO{
		Total:        sum.Total,
		Running:      sum.Running,
		Ended:        sum.Ended,
		StartingSoon: sum.StartingSoon,
		NewestAt:     sum.NewestAt,
	})
}

type clientGroupDTO struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	ScreenCount int    `json:"screen_count"`
}

// clientGroups lists a client's screen groups with how many screens each has.
func (s *Server) clientGroups(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	groups, err := s.store.ListGroups(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	counts, err := s.store.ScreenCounts(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]clientGroupDTO, 0, len(groups))
	for _, g := range groups {
		out = append(out, clientGroupDTO{ID: g.ID, Name: g.Name, ScreenCount: counts[g.ID]})
	}
	writeJSON(w, http.StatusOK, out)
}

// clientAPITokens lists a client's API tokens. The token values are never sent, only names and dates.
func (s *Server) clientAPITokens(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	list, err := s.store.ListAPITokens(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]apiTokenDTO, 0, len(list))
	for _, t := range list {
		out = append(out, toAPITokenDTO(t))
	}
	writeJSON(w, http.StatusOK, out)
}
