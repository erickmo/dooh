package server

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"promodisplay/internal/store"
)

// dashboardAddressDTO is the client dashboard web address. An empty address means none is saved.
type dashboardAddressDTO struct {
	Address string `json:"address"`
}

// getDashboardAddress returns the saved client dashboard address, or "" when none is saved.
func (s *Server) getDashboardAddress(w http.ResponseWriter, r *http.Request) {
	v, err := s.store.GetDashboardAddress(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, dashboardAddressDTO{})
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dashboardAddressDTO{Address: v})
}

// saveDashboardAddress saves the client dashboard address. An empty address clears it.
func (s *Server) saveDashboardAddress(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Address string `json:"address"`
	}
	if !decode(w, r, &in) {
		return
	}
	addr := strings.TrimSpace(in.Address)
	if msg := checkDashboardAddress(addr); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	if err := s.store.SaveDashboardAddress(r.Context(), addr); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dashboardAddressDTO{Address: addr})
}

// checkDashboardAddress says what is wrong with the client dashboard address, or "" when it is fine.
// Only http and https addresses with a host name are allowed. That stops a javascript: link.
func checkDashboardAddress(addr string) string {
	if addr == "" {
		return ""
	}
	if len(addr) > 200 {
		return "The dashboard address must be 200 characters or fewer."
	}
	u, err := url.Parse(addr)
	switch {
	case err != nil, u.Scheme != "http" && u.Scheme != "https", u.Hostname() == "":
		return "The dashboard address must start with http:// or https:// and have a host name, for example https://tampilno-dashboard.example.com."
	case u.User != nil:
		return "The dashboard address must not have a user name or password in it."
	}
	return ""
}
