package server

import (
	"net/http"
	"strings"
	"time"

	"promodisplay/internal/store"
)

// Developer console API for the business reports. Every report is read-only and made from the data as it is now.
// What each number means is written in store/reports.go.

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var out any
	var err error
	switch r.PathValue("name") {
	case "summary":
		out, err = s.store.ReportSummary(ctx, time.Now())
	case "calls":
		out, err = s.store.CallList(ctx)
	case "steps":
		out, err = s.store.SignUpSteps(ctx)
	case "clients":
		out, _, err = s.store.ClientReports(ctx)
	case "money":
		out, err = s.store.MoneyByMonth(ctx)
	case "payments":
		out, err = s.store.PaymentsReport(ctx)
	default:
		writeError(w, http.StatusNotFound, "There is no such report.")
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// addFollowUp marks one line of the call list as done, with an optional note of what the client said.
func (s *Server) addFollowUp(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ClientID int64  `json:"client_id"`
		Reason   string `json:"reason"`
		Note     string `json:"note"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if !store.KnownCall(in.Reason) {
		writeError(w, http.StatusUnprocessableEntity, "There is no such reason on the call list.")
		return
	}
	if len([]rune(in.Note)) > 500 {
		writeError(w, http.StatusUnprocessableEntity, "The note can be at most 500 characters.")
		return
	}
	_, err := s.store.GetClient(r.Context(), in.ClientID)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	if err := s.store.AddFollowUp(r.Context(), in.ClientID, in.Reason, in.Note); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
