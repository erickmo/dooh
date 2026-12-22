package server

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"promodisplay/internal/auth"
	"promodisplay/internal/store"
)

// Developer console API: create clients, switch them on or off, and set their sign-in.

type clientDTO struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Active      bool      `json:"active"`
	GroupCount  int       `json:"group_count"`
	ScreenCount int       `json:"screen_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	TimeZone    string    `json:"time_zone"`
}

func toClientDTO(c store.Client) clientDTO {
	return clientDTO{
		ID: c.ID, Name: c.Name, Email: c.Email, Active: c.Active,
		GroupCount: c.GroupCount, ScreenCount: c.ScreenCount,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt, TimeZone: c.TimeZone,
	}
}

// checkName returns a message when the client name is not usable, or "".
func checkName(name string) string {
	if name == "" || len(name) > 100 {
		return "Give the client a name (up to 100 characters)."
	}
	return ""
}

// checkEmail checks a cleaned email. It returns a message for the problem, or "".
func checkEmail(email string) string {
	if len(email) < 3 || len(email) > 190 || !strings.Contains(email, "@") {
		return "Enter a valid email address."
	}
	return ""
}

// checkSignIn tidies the email and checks it with the password. It returns a message for the first problem, or "".
func checkSignIn(email *string, password string) string {
	*email = cleanEmail(*email)
	if msg := checkEmail(*email); msg != "" {
		return msg
	}
	if len(password) < 8 || len(password) > 200 {
		return "The password must be 8 to 200 characters."
	}
	return ""
}

func (s *Server) listClients(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListClients(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]clientDTO, 0, len(list))
	for _, c := range list {
		out = append(out, toClientDTO(c))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createClient(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if msg := checkName(in.Name); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	if msg := checkSignIn(&in.Email, in.Password); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		s.fail(w, err)
		return
	}
	id, err := s.store.CreateClient(r.Context(), in.Name, in.Email, hash)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, "That email is already used by another sign-in.")
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	s.reloadClient(w, r, id, http.StatusCreated)
}

func (s *Server) getClient(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.reloadClient(w, r, id, http.StatusOK)
}

// updateClient changes the name, the on or off switch, the time zone and the sign-in email. A field left out keeps its
// value, so a request with only the switch changes only the switch. Off takes effect on the next request.
// The email changes only when the client already has a sign-in; the password is set by reset-password.
// A field is written only when the request sends a value different from the one read here. A field nobody changed is
// never written back, so an older value cannot overwrite a newer one that another save made.
func (s *Server) updateClient(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	c, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	var in struct {
		Name     *string `json:"name"`
		Active   *bool   `json:"active"`
		TimeZone *string `json:"time_zone"`
		Email    *string `json:"email"`
	}
	if !decode(w, r, &in) {
		return
	}
	var name, zone, email *string
	var active *bool
	if in.Name != nil && strings.TrimSpace(*in.Name) != c.Name {
		v := strings.TrimSpace(*in.Name)
		if msg := checkName(v); msg != "" {
			writeError(w, http.StatusUnprocessableEntity, msg)
			return
		}
		name = &v
	}
	if in.Active != nil && *in.Active != c.Active {
		v := *in.Active
		active = &v
	}
	if in.TimeZone != nil && *in.TimeZone != c.TimeZone {
		if !validTimeZone(*in.TimeZone) {
			writeError(w, http.StatusUnprocessableEntity, "Pick a time zone from the list.")
			return
		}
		v := *in.TimeZone
		zone = &v
	}
	if in.Email != nil && cleanEmail(*in.Email) != c.Email {
		v := cleanEmail(*in.Email)
		if msg := checkEmail(v); msg != "" {
			writeError(w, http.StatusUnprocessableEntity, msg)
			return
		}
		email = &v
	}
	err = s.store.SaveClient(r.Context(), c.ID, name, active, zone, email)
	switch {
	case errors.Is(err, store.ErrEmailTaken):
		writeError(w, http.StatusConflict, "That email is already used by another sign-in.")
		return
	case errors.Is(err, store.ErrNoSignIn):
		writeError(w, http.StatusUnprocessableEntity, "This client has no sign-in yet. Use Change sign-in to create one.")
		return
	case err != nil:
		s.fail(w, err)
		return
	}
	s.reloadClient(w, r, id, http.StatusOK)
}

// setClientLogin sets the client's sign-in email and a new password. It also creates the sign-in when there is none.
func (s *Server) setClientLogin(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if msg := checkSignIn(&in.Email, in.Password); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		s.fail(w, err)
		return
	}
	err = s.store.SetClientLogin(r.Context(), id, in.Email, hash)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, "That email is already used by another sign-in.")
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	s.reloadClient(w, r, id, http.StatusOK)
}

func (s *Server) reloadClient(w http.ResponseWriter, r *http.Request, id int64, status int) {
	c, err := s.store.GetClient(r.Context(), id)
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	writeJSON(w, status, toClientDTO(c))
}
