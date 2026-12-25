package server

import "net/http"

// The window on the public website that offers the free screens for signing up. The developer turns it on or off in the
// console; the website reads the choice in signUpStatus.

type sitePopupDTO struct {
	On *bool `json:"on"`
}

func (s *Server) getSitePopup(w http.ResponseWriter, r *http.Request) {
	on, err := s.store.SitePopup(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sitePopupDTO{On: &on})
}

func (s *Server) saveSitePopup(w http.ResponseWriter, r *http.Request) {
	var in sitePopupDTO
	if !decode(w, r, &in) {
		return
	}
	if in.On == nil {
		writeError(w, http.StatusUnprocessableEntity, "Say on or off.")
		return
	}
	if err := s.store.SaveSitePopup(r.Context(), *in.On); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}
