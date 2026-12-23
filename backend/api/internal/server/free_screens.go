package server

// Developer console API for the default free screens, the ones every client gets before any bonus. Free screens are
// the client's oldest screens and are never charged; other screens are paid by the month.

import (
	"net/http"
)

type freeScreensDTO struct {
	FreeScreens int `json:"free_screens"`
}

func (s *Server) getFreeScreens(w http.ResponseWriter, r *http.Request) {
	n, err := s.store.GetFreeScreens(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, freeScreensDTO{FreeScreens: n})
}

func (s *Server) saveFreeScreens(w http.ResponseWriter, r *http.Request) {
	var in freeScreensDTO
	if !decode(w, r, &in) {
		return
	}
	if in.FreeScreens < 1 || in.FreeScreens > 1000 {
		writeError(w, http.StatusUnprocessableEntity, "Enter a number of screens from 1 to 1000.")
		return
	}
	if err := s.store.SaveFreeScreens(r.Context(), in.FreeScreens); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}
