// Package server holds the HTTP routes: sign-in, client API, developer console API, screen API and the web apps.
package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"promodisplay/internal/auth"
	"promodisplay/internal/promocache"
	"promodisplay/internal/secret"
	"promodisplay/internal/source"
	"promodisplay/internal/store"
	"promodisplay/web"
)

type Options struct {
	Store       *store.Store
	Box         *secret.Box
	Tokens      *auth.Tokens
	CacheTTL    time.Duration
	ConsoleHost string // web address that opens the developer console; other addresses open the client dashboard
	TrustProxy  bool   // read the visitor's address from X-Forwarded-For (set by a proxy in front of the server)
	Log         *slog.Logger
}

type Server struct {
	store       *store.Store
	box         *secret.Box
	tokens      *auth.Tokens
	limiter     *auth.Limiter
	consoleHost string
	trustProxy  bool
	dummyHash   string // checked when an email has no account, so the wait is the same either way
	cache       *promocache.Cache
	log         *slog.Logger
	player      []byte
}

func New(o Options) (*Server, error) {
	page, err := fs.ReadFile(web.PlayerFS(), "index.html")
	if err != nil {
		return nil, err
	}
	dummy, err := auth.HashPassword("no-such-account")
	if err != nil {
		return nil, err
	}
	return &Server{
		store:       o.Store,
		box:         o.Box,
		tokens:      o.Tokens,
		limiter:     auth.NewLimiter(10, 10*time.Minute),
		consoleHost: strings.ToLower(o.ConsoleHost),
		trustProxy:  o.TrustProxy,
		dummyHash:   dummy,
		cache:       promocache.New(o.CacheTTL),
		log:         o.Log,
		player:      page,
	}, nil
}

// Designs the server accepts. Adding one also needs a matching design in player/app.js.
type design struct {
	ID   string
	Name string
}

var designs = []design{{"classic", "Classic"}, {"bold", "Bold"}, {"grid", "Grid"}}

// Promos per page for the grid design. Each number splits into rows and columns cleanly.
var gridSizes = []int{1, 2, 3, 4, 6, 8, 9, 12}

func validGridSize(n int) bool {
	for _, g := range gridSizes {
		if g == n {
			return true
		}
	}
	return false
}

func validDesign(id string) bool {
	for _, d := range designs {
		if d.ID == id {
			return true
		}
	}
	return false
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/account/password", s.client(s.changePassword))

	// client dashboard API: each client sees only its own connections and screens
	mux.HandleFunc("GET /api/admin/designs", s.client(s.listDesigns))
	mux.HandleFunc("GET /api/admin/connections", s.client(s.listConnections))
	mux.HandleFunc("POST /api/admin/connections", s.client(s.createConnection))
	mux.HandleFunc("GET /api/admin/connections/{id}", s.client(s.getConnection))
	mux.HandleFunc("PUT /api/admin/connections/{id}", s.client(s.updateConnection))
	mux.HandleFunc("DELETE /api/admin/connections/{id}", s.client(s.deleteConnection))
	mux.HandleFunc("POST /api/admin/connections/{id}/test", s.client(s.testConnection))
	mux.HandleFunc("GET /api/admin/stations", s.client(s.listStations))
	mux.HandleFunc("POST /api/admin/stations", s.client(s.createStation))
	mux.HandleFunc("GET /api/admin/stations/{id}", s.client(s.getStation))
	mux.HandleFunc("PUT /api/admin/stations/{id}", s.client(s.updateStation))
	mux.HandleFunc("DELETE /api/admin/stations/{id}", s.client(s.deleteStation))
	mux.HandleFunc("POST /api/admin/stations/{id}/new-key", s.client(s.newStationKey))

	// developer console API: manage clients
	mux.HandleFunc("GET /api/console/clients", s.developer(s.listClients))
	mux.HandleFunc("POST /api/console/clients", s.developer(s.createClient))
	mux.HandleFunc("GET /api/console/clients/{id}", s.developer(s.getClient))
	mux.HandleFunc("PUT /api/console/clients/{id}", s.developer(s.updateClient))
	mux.HandleFunc("POST /api/console/clients/{id}/reset-password", s.developer(s.setClientLogin))

	// screens: no sign-in, the key in the address is the only access
	mux.HandleFunc("GET /station/{key}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/station/"+r.PathValue("key")+"/", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /station/{key}/{$}", s.screenPage)
	mux.HandleFunc("GET /station/{key}/config", s.stationConfig)
	mux.HandleFunc("GET /station/{key}/promos", s.stationPromos)
	mux.HandleFunc("GET /station/{key}/picture/{pid}", s.stationPicture)

	mux.Handle("GET /player/", http.StripPrefix("/player/", http.FileServerFS(web.PlayerFS())))
	// older links used /admin/; send them to the home page
	mux.HandleFunc("GET /admin/{rest...}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/"+r.PathValue("rest"), http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /", s.app)
	return nosniff(mux)
}

func nosniff(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		h.ServeHTTP(w, r)
	})
}

// app serves a built web app. The console address gets the developer console; every other address gets the dashboard.
// Unknown paths get index.html so the in-app router works.
func (s *Server) app(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "Not found.")
		return
	}
	appFS := web.AdminFS()
	if s.consoleHost != "" && strings.EqualFold(hostName(r.Host), s.consoleHost) {
		appFS = web.ConsoleFS()
	}
	if rel := strings.TrimPrefix(r.URL.Path, "/"); rel != "" {
		if info, err := fs.Stat(appFS, rel); err == nil && !info.IsDir() {
			http.ServeFileFS(w, r, appFS, rel)
			return
		}
	}
	http.ServeFileFS(w, r, appFS, "index.html")
}

// hostName drops the port from a web address host, for example "console.example.com:8080".
func hostName(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return host
}

// principal is the signed-in user for one request.
type principal struct {
	userID   int64
	clientID int64
}

type ctxKey struct{}

// signedIn checks the sign-in token and that the user has the given role. A turned-off client is refused.
// The user is looked up on every request, so a change (turn off, new password) applies at once.
func (s *Server) signedIn(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		uid, ok := s.tokens.Check(token)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Please sign in again.")
			return
		}
		u, err := s.store.UserByID(r.Context(), uid)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "Please sign in again.")
			return
		}
		if err != nil {
			s.fail(w, err)
			return
		}
		if u.Role != role {
			writeError(w, http.StatusForbidden, "This page is not for your sign-in.")
			return
		}
		if !u.ClientActive {
			writeError(w, http.StatusForbidden, "This client is turned off. Ask your developer.")
			return
		}
		p := principal{userID: u.ID, clientID: u.ClientID}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, p)))
	}
}

// client lets through a signed-in client user.
func (s *Server) client(next http.HandlerFunc) http.HandlerFunc { return s.signedIn("client", next) }

// developer lets through a signed-in developer.
func (s *Server) developer(next http.HandlerFunc) http.HandlerFunc {
	return s.signedIn("developer", next)
}

// principalOf returns the signed-in user of the request. Only handlers behind signedIn use it.
func principalOf(r *http.Request) principal {
	p, _ := r.Context().Value(ctxKey{}).(principal)
	return p
}

// clientID returns the client of the signed-in client user.
func clientID(r *http.Request) int64 {
	return principalOf(r).clientID
}

// wrongAddress says where a sign-in belongs when it came from the wrong address, or "" when it is right here.
// With no console address set, both apps share one address, so nothing is refused.
func (s *Server) wrongAddress(r *http.Request, role string) string {
	if s.consoleHost == "" {
		return ""
	}
	onConsole := strings.EqualFold(hostName(r.Host), s.consoleHost)
	switch {
	case onConsole && role != "developer":
		return "This sign-in is for clients. Use the client dashboard address instead."
	case !onConsole && role == "developer":
		return "This sign-in is for the developer console. Use the console address instead."
	}
	return ""
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if s.limiter.Blocked(ip) {
		writeError(w, http.StatusTooManyRequests, "Too many wrong tries. Wait 10 minutes and try again.")
		return
	}
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	u, err := s.store.UserByEmail(r.Context(), cleanEmail(in.Email))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, err)
		return
	}
	// An unknown email still takes the time of a password check, so the wait does not show whether the account exists.
	hash := s.dummyHash
	if err == nil {
		hash = u.PasswordHash
	}
	if !auth.CheckPassword(in.Password, hash) || err != nil {
		s.limiter.Failed(ip)
		writeError(w, http.StatusUnauthorized, "Wrong email or password.")
		return
	}
	s.limiter.Reset(ip)
	if u.Role == "client" && !u.ClientActive {
		writeError(w, http.StatusForbidden, "This client is turned off. Ask your developer.")
		return
	}
	if msg := s.wrongAddress(r, u.Role); msg != "" {
		writeError(w, http.StatusForbidden, msg)
		return
	}
	token, exp := s.tokens.Issue(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "expires_at": exp, "role": u.Role})
}

// changePassword lets a signed-in client set a new password. The current password must be right first.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current  string `json:"current"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	u, err := s.store.UserByID(r.Context(), principalOf(r).userID)
	if err != nil {
		s.fail(w, err)
		return
	}
	if !auth.CheckPassword(in.Current, u.PasswordHash) {
		writeError(w, http.StatusUnprocessableEntity, "Your current password is not right.")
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
	if err := s.store.SetPassword(r.Context(), u.ID, hash); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listDesigns(w http.ResponseWriter, r *http.Request) {
	counts, err := s.store.CountStationsByDesign(r.Context(), clientID(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	type row struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		StationCount int    `json:"station_count"`
	}
	out := make([]row, 0, len(designs))
	for _, d := range designs {
		out = append(out, row{d.ID, d.Name, counts[d.ID]})
	}
	writeJSON(w, http.StatusOK, out)
}

// ---- connections ----

type connDTO struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	BaseURL   string    `json:"base_url"`
	PriceList string    `json:"price_list"`
	Company   string    `json:"company"`
	HasKey    bool      `json:"has_key"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toConnDTO(c store.Connection) connDTO {
	return connDTO{
		ID: c.ID, Name: c.Name, Type: c.Type, BaseURL: c.BaseURL,
		PriceList: c.PriceList, Company: c.Company,
		HasKey:    c.KeyEnc != "" && c.SecretEnc != "",
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

type connInput struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	BaseURL   string `json:"base_url"`
	APIKey    string `json:"api_key"`
	APISecret string `json:"api_secret"`
	PriceList string `json:"price_list"`
	Company   string `json:"company"`
}

// check tidies the input and returns a message for the first problem, or "".
func (in *connInput) check() string {
	in.Name = strings.TrimSpace(in.Name)
	in.BaseURL = strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	in.PriceList = strings.TrimSpace(in.PriceList)
	in.Company = strings.TrimSpace(in.Company)
	if in.PriceList == "" {
		in.PriceList = "Standard Selling"
	}
	u, err := url.Parse(in.BaseURL)
	switch {
	case in.Name == "" || len(in.Name) > 100:
		return "Give the connection a name (up to 100 characters)."
	case in.Type != "erpnext":
		return "Pick a connection type. Only ERPNext works for now."
	case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
		return "The address must start with http:// or https://."
	case len(in.APIKey) > 200 || len(in.APISecret) > 200:
		return "The key and secret must be 200 characters or less."
	case len(in.PriceList) > 140 || len(in.Company) > 140:
		return "Price list and company must be 140 characters or less."
	}
	return ""
}

func (s *Server) listConnections(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListConnections(r.Context(), clientID(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]connDTO, 0, len(list))
	for _, c := range list {
		out = append(out, toConnDTO(c))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createConnection(w http.ResponseWriter, r *http.Request) {
	var in connInput
	if !decode(w, r, &in) {
		return
	}
	if msg := in.check(); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	keyEnc, err := s.box.Seal(in.APIKey)
	if err != nil {
		s.fail(w, err)
		return
	}
	secEnc, err := s.box.Seal(in.APISecret)
	if err != nil {
		s.fail(w, err)
		return
	}
	c := store.Connection{ClientID: clientID(r), Name: in.Name, Type: in.Type, BaseURL: in.BaseURL, KeyEnc: keyEnc, SecretEnc: secEnc, PriceList: in.PriceList, Company: in.Company}
	if err := s.store.SaveConnection(r.Context(), &c); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadConnection(w, r, c.ID, http.StatusCreated)
}

func (s *Server) getConnection(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.reloadConnection(w, r, id, http.StatusOK)
}

func (s *Server) updateConnection(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	c, err := s.store.GetConnection(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Connection not found.") {
		return
	}
	var in connInput
	if !decode(w, r, &in) {
		return
	}
	if msg := in.check(); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	c.Name, c.Type, c.BaseURL, c.PriceList, c.Company = in.Name, in.Type, in.BaseURL, in.PriceList, in.Company
	// An empty key or secret keeps the saved one.
	if in.APIKey != "" {
		if c.KeyEnc, err = s.box.Seal(in.APIKey); err != nil {
			s.fail(w, err)
			return
		}
	}
	if in.APISecret != "" {
		if c.SecretEnc, err = s.box.Seal(in.APISecret); err != nil {
			s.fail(w, err)
			return
		}
	}
	if err := s.store.SaveConnection(r.Context(), &c); err != nil {
		s.fail(w, err)
		return
	}
	s.cache.Forget(id)
	s.reloadConnection(w, r, id, http.StatusOK)
}

func (s *Server) deleteConnection(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetConnection(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Connection not found.") {
		return
	}
	n, err := s.store.CountStationsOn(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	if n > 0 {
		writeError(w, http.StatusConflict, "A screen uses this connection. Change or delete that screen first.")
		return
	}
	if err := s.store.DeleteConnection(r.Context(), clientID(r), id); err != nil {
		s.fail(w, err)
		return
	}
	s.cache.Forget(id)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) testConnection(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	c, err := s.store.GetConnection(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Connection not found.") {
		return
	}
	src, err := s.connectorFor(c)
	if err != nil {
		s.fail(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	promos, err := src.Promos(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Could not reach the data source: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "promo_count": len(promos)})
}

func (s *Server) reloadConnection(w http.ResponseWriter, r *http.Request, id int64, status int) {
	c, err := s.store.GetConnection(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Connection not found.") {
		return
	}
	writeJSON(w, status, toConnDTO(c))
}

// connectorFor decrypts the saved keys and builds the connector for a connection.
func (s *Server) connectorFor(c store.Connection) (source.Connector, error) {
	key, err := s.box.Open(c.KeyEnc)
	if err != nil {
		return nil, err
	}
	secretVal, err := s.box.Open(c.SecretEnc)
	if err != nil {
		return nil, err
	}
	return source.New(c.Type, source.Config{BaseURL: c.BaseURL, APIKey: key, APISecret: secretVal, PriceList: c.PriceList, Company: c.Company})
}

// ---- screens (client dashboard) ----

type stationDTO struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Design         string    `json:"design"`
	Width          int       `json:"width"`
	Height         int       `json:"height"`
	ConnectionID   int64     `json:"connection_id"`
	ConnectionName string    `json:"connection_name"`
	SlideSeconds   int       `json:"slide_seconds"`
	RefreshSeconds int       `json:"refresh_seconds"`
	ItemsPerPage   int       `json:"items_per_page"`
	StationKey     string    `json:"station_key"`
	ScreenPath     string    `json:"screen_path"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func toStationDTO(st store.Station) stationDTO {
	return stationDTO{
		ID: st.ID, Name: st.Name, Design: st.Design, Width: st.Width, Height: st.Height,
		ConnectionID: st.ConnectionID, ConnectionName: st.ConnectionName,
		SlideSeconds: st.SlideSeconds, RefreshSeconds: st.RefreshSeconds, ItemsPerPage: st.ItemsPerPage,
		StationKey: st.Key, ScreenPath: "/station/" + st.Key + "/",
		CreatedAt: st.CreatedAt, UpdatedAt: st.UpdatedAt,
	}
}

type stationInput struct {
	Name           string `json:"name"`
	Design         string `json:"design"`
	Width          int    `json:"width"`
	Height         int    `json:"height"`
	ConnectionID   int64  `json:"connection_id"`
	SlideSeconds   int    `json:"slide_seconds"`
	RefreshSeconds int    `json:"refresh_seconds"`
	ItemsPerPage   int    `json:"items_per_page"`
}

// checkStation returns a message for the first problem, or "". The error is for database failures.
// The connection must belong to the same client, so a client cannot use another client's connection.
func (s *Server) checkStation(r *http.Request, in *stationInput) (string, error) {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "" || len(in.Name) > 100:
		return "Give the screen a name (up to 100 characters).", nil
	case !validDesign(in.Design):
		return "Pick a design.", nil
	case in.Width < 320 || in.Width > 7680 || in.Height < 320 || in.Height > 4320:
		return "Screen size must be 320 to 7680 wide and 320 to 4320 high.", nil
	case in.SlideSeconds < 2 || in.SlideSeconds > 120:
		return "Slide time must be 2 to 120 seconds.", nil
	case in.RefreshSeconds < 30 || in.RefreshSeconds > 3600:
		return "Refresh time must be 30 to 3600 seconds.", nil
	case !validGridSize(in.ItemsPerPage):
		return "Pick how many items per page: 1, 2, 3, 4, 6, 8, 9 or 12.", nil
	}
	_, err := s.store.GetConnection(r.Context(), clientID(r), in.ConnectionID)
	if errors.Is(err, store.ErrNotFound) {
		return "Pick a data connection.", nil
	}
	return "", err
}

func (s *Server) listStations(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListStations(r.Context(), clientID(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]stationDTO, 0, len(list))
	for _, st := range list {
		out = append(out, toStationDTO(st))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createStation(w http.ResponseWriter, r *http.Request) {
	var in stationInput
	if !decode(w, r, &in) {
		return
	}
	msg, err := s.checkStation(r, &in)
	if err != nil {
		s.fail(w, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	key, err := newKey()
	if err != nil {
		s.fail(w, err)
		return
	}
	st := store.Station{
		ClientID: clientID(r), Name: in.Name, Design: in.Design, Width: in.Width, Height: in.Height,
		ConnectionID: in.ConnectionID, SlideSeconds: in.SlideSeconds, RefreshSeconds: in.RefreshSeconds, ItemsPerPage: in.ItemsPerPage, Key: key,
	}
	if err := s.store.SaveStation(r.Context(), &st); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadStation(w, r, st.ID, http.StatusCreated)
}

func (s *Server) getStation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.reloadStation(w, r, id, http.StatusOK)
}

func (s *Server) updateStation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	st, err := s.store.GetStation(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	var in stationInput
	if !decode(w, r, &in) {
		return
	}
	msg, err := s.checkStation(r, &in)
	if err != nil {
		s.fail(w, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	st.Name, st.Design, st.Width, st.Height = in.Name, in.Design, in.Width, in.Height
	st.ConnectionID, st.SlideSeconds, st.RefreshSeconds = in.ConnectionID, in.SlideSeconds, in.RefreshSeconds
	st.ItemsPerPage = in.ItemsPerPage
	if err := s.store.SaveStation(r.Context(), &st); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadStation(w, r, id, http.StatusOK)
}

func (s *Server) deleteStation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetStation(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	if err := s.store.DeleteStation(r.Context(), clientID(r), id); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// newStationKey gives the screen a new key. The old screen link stops working.
func (s *Server) newStationKey(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetStation(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	key, err := newKey()
	if err != nil {
		s.fail(w, err)
		return
	}
	if err := s.store.SetStationKey(r.Context(), clientID(r), id, key); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadStation(w, r, id, http.StatusOK)
}

func (s *Server) reloadStation(w http.ResponseWriter, r *http.Request, id int64, status int) {
	st, err := s.store.GetStation(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	writeJSON(w, status, toStationDTO(st))
}

// ---- screen API (no login, the key in the address is the only access) ----

func (s *Server) stationByKey(w http.ResponseWriter, r *http.Request) (store.Station, bool) {
	st, err := s.store.GetStationByKey(r.Context(), r.PathValue("key"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Not found.")
		return st, false
	}
	if err != nil {
		s.fail(w, err)
		return st, false
	}
	return st, true
}

// sourceFor returns the screen's saved connection and a connector ready to use.
func (s *Server) sourceFor(ctx context.Context, st store.Station) (store.Connection, source.Connector, error) {
	conn, err := s.store.GetConnection(ctx, st.ClientID, st.ConnectionID)
	if err != nil {
		return conn, nil, err
	}
	src, err := s.connectorFor(conn)
	return conn, src, err
}

// turnedOff answers a screen request for a client that is switched off. The screen shows its waiting message.
func turnedOff(w http.ResponseWriter) {
	noStore(w)
	writeError(w, http.StatusForbidden, "This client is turned off.")
}

func (s *Server) screenPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.stationByKey(w, r); !ok {
		return
	}
	noStore(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(s.player)
}

func (s *Server) stationConfig(w http.ResponseWriter, r *http.Request) {
	st, ok := s.stationByKey(w, r)
	if !ok {
		return
	}
	noStore(w)
	writeJSON(w, http.StatusOK, map[string]any{
		"name": st.Name, "design": st.Design, "width": st.Width, "height": st.Height,
		"slide_seconds": st.SlideSeconds, "refresh_seconds": st.RefreshSeconds, "items_per_page": st.ItemsPerPage,
	})
}

func (s *Server) stationPromos(w http.ResponseWriter, r *http.Request) {
	st, ok := s.stationByKey(w, r)
	if !ok {
		return
	}
	if !st.ClientActive {
		turnedOff(w)
		return
	}
	conn, src, err := s.sourceFor(r.Context(), st)
	if err != nil {
		s.log.Error("screen source", "error", err)
		writeError(w, http.StatusBadGateway, "The data source is not answering right now.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	promos, at, err := s.cache.Get(ctx, conn.ID, src.Promos)
	if err != nil {
		s.log.Warn("promo load failed", "connection", conn.ID, "error", err)
		writeError(w, http.StatusBadGateway, "The data source is not answering right now.")
		return
	}
	out := make([]source.Promo, len(promos))
	for i, p := range promos {
		p.Picture = "/station/" + st.Key + "/picture/" + p.ID
		out[i] = p
	}
	noStore(w)
	writeJSON(w, http.StatusOK, map[string]any{"updated_at": at, "promos": out})
}

func (s *Server) stationPicture(w http.ResponseWriter, r *http.Request) {
	st, ok := s.stationByKey(w, r)
	if !ok {
		return
	}
	if !st.ClientActive {
		turnedOff(w)
		return
	}
	conn, src, err := s.sourceFor(r.Context(), st)
	if err != nil {
		s.log.Error("screen source", "error", err)
		writeError(w, http.StatusBadGateway, "The data source is not answering right now.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	promos, _, err := s.cache.Get(ctx, conn.ID, src.Promos)
	if err != nil {
		writeError(w, http.StatusBadGateway, "The data source is not answering right now.")
		return
	}
	pid := r.PathValue("pid")
	var found *source.Promo
	for i := range promos {
		if promos[i].ID == pid {
			found = &promos[i]
			break
		}
	}
	if found == nil || found.SourceImage == "" {
		writeError(w, http.StatusNotFound, "Not found.")
		return
	}
	body, ctype, err := src.Picture(ctx, found.SourceImage)
	if err != nil {
		s.log.Warn("picture load failed", "error", err)
		writeError(w, http.StatusBadGateway, "The picture is not available.")
		return
	}
	defer body.Close()
	// only pictures go out; anything else from the source is refused
	if !strings.HasPrefix(ctype, "image/") {
		s.log.Warn("picture has a non-image type", "type", ctype)
		writeError(w, http.StatusBadGateway, "The picture is not available.")
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "private, max-age=300")
	io.Copy(w, io.LimitReader(body, 10<<20))
}

// ---- helpers ----

func (s *Server) fail(w http.ResponseWriter, err error) {
	s.log.Error("request failed", "error", err)
	writeError(w, http.StatusInternalServerError, "Something went wrong. Check the server log.")
}

// lookupFailed writes the right error when a lookup failed. It returns true when the caller must stop.
func (s *Server) lookupFailed(w http.ResponseWriter, err error, notFoundMsg string) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, notFoundMsg)
	default:
		s.fail(w, err)
	}
	return true
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "The form could not be read. Refresh the page and try again.")
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "Not found.")
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func noStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
}

// clientIP is the visitor's address, used for the sign-in limit. Behind a proxy (TRUST_PROXY=true) it is the
// last address in X-Forwarded-For: the one the proxy itself saw. Earlier entries come from the visitor and can be faked.
func (s *Server) clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); s.trustProxy && xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// cleanEmail makes an email comparable: no spaces, lower case.
func cleanEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// newKey makes a 32-character random key. Guessing it is not practical.
func newKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
