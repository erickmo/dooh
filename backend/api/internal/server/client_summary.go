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

// jakarta is WIB, UTC+7. Indonesia's western zone does not use daylight time, so a fixed offset is exact.
var jakarta = time.FixedZone("WIB", 7*60*60)

// todayJakarta returns the calendar day of now in Jakarta time, at midnight. Promo dates are days in that zone.
func todayJakarta(now time.Time) time.Time {
	n := now.In(jakarta)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, jakarta)
}

// promoSummary counts a client's promo slides by their dates, on Jakarta's day.
func (s *Server) promoSummary(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	sum, err := s.store.PromoSummary(r.Context(), id, todayJakarta(time.Now()))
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

// clientGroups lists a client's station groups with how many screens each has.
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
