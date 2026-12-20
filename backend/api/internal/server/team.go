package server

import (
	"errors"
	"net/http"
	"time"

	"promodisplay/internal/auth"
	"promodisplay/internal/store"
)

// memberDTO is one sign-in of the client's team. You is true for the sign-in that asks, so the dashboard can leave
// its own row alone.
type memberDTO struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	You       bool      `json:"you"`
	CreatedAt time.Time `json:"created_at"`
}

// validRole says whether a team role is one of owner, editor and viewer.
func validRole(role string) bool {
	return role == store.RoleOwner || role == store.RoleEditor || role == store.RoleViewer
}

// listTeam lists the client's sign-ins, owners first. Every role may see it.
func (s *Server) listTeam(w http.ResponseWriter, r *http.Request) {
	members, err := s.store.ClientMembers(r.Context(), clientID(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	me := principalOf(r).userID
	out := make([]memberDTO, 0, len(members))
	for _, m := range members {
		out = append(out, memberDTO{ID: m.ID, Email: m.Email, Role: m.Role, You: m.ID == me, CreatedAt: m.CreatedAt})
	}
	writeJSON(w, http.StatusOK, out)
}

// addMember adds a sign-in to the team with a first password. The owner gives the email and password to the person.
func (s *Server) addMember(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if !decode(w, r, &in) {
		return
	}
	if msg := checkSignIn(&in.Email, in.Password); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	if !validRole(in.Role) {
		writeError(w, http.StatusUnprocessableEntity, "The role must be owner, editor or viewer.")
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		s.fail(w, err)
		return
	}
	id, err := s.store.AddMember(r.Context(), clientID(r), in.Email, hash, in.Role)
	switch {
	case errors.Is(err, store.ErrEmailTaken):
		writeError(w, http.StatusConflict, "That email is already used by another sign-in.")
		return
	case errors.Is(err, store.ErrTeamFull):
		writeError(w, http.StatusUnprocessableEntity, "A client can have up to 50 sign-ins.")
		return
	case err != nil:
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "email": in.Email, "role": in.Role})
}

// changeMemberRole sets the role of a sign-in in the team.
func (s *Server) changeMemberRole(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Role string `json:"role"`
	}
	if !decode(w, r, &in) {
		return
	}
	if !validRole(in.Role) {
		writeError(w, http.StatusUnprocessableEntity, "The role must be owner, editor or viewer.")
		return
	}
	if s.memberFailed(w, s.store.SetMemberRole(r.Context(), clientID(r), principalOf(r).userID, id, in.Role)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// removeMember deletes a sign-in from the team. The person can no longer sign in, and their open sign-in tokens stop.
func (s *Server) removeMember(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if s.memberFailed(w, s.store.RemoveMember(r.Context(), clientID(r), principalOf(r).userID, id)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// resetMemberPassword sets a new password for a sign-in in the team. The sign-in's old tokens stop working.
func (s *Server) resetMemberPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if len(in.Password) < 8 || len(in.Password) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "The new password must be 8 to 200 characters.")
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		s.fail(w, err)
		return
	}
	if s.memberFailed(w, s.store.ResetMemberPassword(r.Context(), clientID(r), principalOf(r).userID, id, hash)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// memberFailed answers the team errors. It reports whether it wrote an answer: false only when err is nil.
func (s *Server) memberFailed(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, store.ErrOwnSignIn):
		writeError(w, http.StatusUnprocessableEntity, "You cannot change your own sign-in here. Another owner has to.")
	case errors.Is(err, store.ErrLastOwner):
		writeError(w, http.StatusUnprocessableEntity, "The client needs at least one owner. Make someone else an owner first.")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "Sign-in not found in this team.")
	default:
		s.fail(w, err)
	}
	return true
}
