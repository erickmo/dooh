package server

// Developer console API for the free screens a self-signed client may have, and the message a client sees when it
// has no more. A client that the developer made is not limited.

import (
	"fmt"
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

// screenLimitMessage is what a self-signed client sees when it tries to add a screen past its free limit.
func screenLimitMessage(limit int) string {
	if limit == 1 {
		return "Your free plan allows 1 screen. Ask for more screens."
	}
	return fmt.Sprintf("Your free plan allows %d screens. Ask for more screens.", limit)
}
