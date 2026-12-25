// Package server holds the HTTP routes: sign-in, the client dashboard API, the client content API, the developer console API, screen API and the web apps.
package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"promodisplay/internal/auth"
	"promodisplay/internal/mail"
	"promodisplay/internal/midtrans"
	"promodisplay/internal/secret"
	"promodisplay/internal/storage"
	"promodisplay/internal/store"
	"promodisplay/web"
)

type Options struct {
	Store       *store.Store
	Tokens      *auth.Tokens
	ConsoleHost string      // web address that opens the developer console; other addresses open the client dashboard
	SiteHost    string      // web address (and its www. address) that opens the public website; empty: only /site/ shows it
	TrustProxy  bool        // read the visitor's address from X-Forwarded-For (set by a proxy in front of the server)
	Secrets     *secret.Box // encrypts the Space secret key in the database
	Log         *slog.Logger
	// RegisterLogLinks is development only: with no mail server saved, sign-up confirm links go to the log.
	RegisterLogLinks bool
	// Midtrans takes online QR payments with the key from the environment. Nil when none is set there. A setup saved in
	// the console wins over it. MidtransSandbox says the environment key is for the test site.
	Midtrans        *midtrans.Client
	MidtransSandbox bool
}

type Server struct {
	store       *store.Store
	tokens      *auth.Tokens
	limiter     *auth.Limiter
	consoleHost string
	siteHost    string
	trustProxy  bool
	dummyHash   string // checked when an email has no account, so the wait is the same either way
	log         *slog.Logger
	player      []byte
	box         *secret.Box
	// newStorage builds the Space client from saved settings. The tests replace it with a fake.
	newStorage                        func(storage.Settings) (storage.Objects, error)
	storageMu                         sync.Mutex
	storageAt                         time.Time        // the saved settings time that storageObj was built from
	storageObj                        storage.Objects  // cached client, rebuilt when the settings are saved again
	screens                           screenHub        // the open screens, woken after each save
	mailOverride                      mail.Sender      // tests only: sends sign-up mail instead of the saved mail server
	logLinks                          bool             // development only: confirm links go to the log when no mail server is saved
	pay                               *midtrans.Client // the environment's Midtrans key, used until a setup is saved in the console; nil when none
	paySandbox                        bool             // the environment key is for the test site
	paySandboxBase, payProductionBase string           // Midtrans addresses; the tests replace them
	orderLimiter                      *auth.Limiter    // counts QR order attempts per client
	payPollGap                        time.Duration    // least time between two status checks of one order with Midtrans
	signUpLimiter                     *auth.Limiter    // counts sign-up and resend attempts per visitor address
	recipientLimiter                  *auth.Limiter    // counts confirm emails per address, from any path
	verifyLimiter                     *auth.Limiter    // counts confirm attempts per visitor address
	tvCodeLimiter                     *auth.Limiter    // counts TV code tries per visitor address
	resetLimiter                      *auth.Limiter    // counts "forgot password" requests per visitor address
	resetMailLimiter                  *auth.Limiter    // counts reset emails per email address
	resetTryLimiter                   *auth.Limiter    // counts new-password tries per visitor address
	usedChallenges                    usedChallenges   // fingerprint challenges that already gave a sign-in
	jobs                              jobOrder         // sign-up jobs still running, in order per address
	mailWG                            sync.WaitGroup   // background sign-up jobs still running; tests wait on it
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
		store:          o.Store,
		tokens:         o.Tokens,
		limiter:        auth.NewLimiter(10, 10*time.Minute),
		consoleHost:    strings.ToLower(o.ConsoleHost),
		siteHost:       strings.ToLower(o.SiteHost),
		trustProxy:     o.TrustProxy,
		dummyHash:      dummy,
		log:            o.Log,
		player:         page,
		box:            o.Secrets,
		newStorage:     storage.New,
		logLinks:       o.RegisterLogLinks,
		pay:            o.Midtrans,
		paySandbox:     o.MidtransSandbox,
		paySandboxBase: midtrans.Sandbox, payProductionBase: midtrans.Production,
		orderLimiter:     auth.NewLimiter(ordersPerHour, time.Hour),
		payPollGap:       10 * time.Second,
		usedChallenges:   usedChallenges{seen: map[string]time.Time{}},
		jobs:             jobOrder{last: map[string]chan struct{}{}},
		signUpLimiter:    auth.NewLimiter(signUpAttemptsPerHour, time.Hour),
		recipientLimiter: auth.NewLimiter(mailsPerRecipientPerHour, time.Hour),
		verifyLimiter:    auth.NewLimiter(verifyTriesPerHour, time.Hour),
		tvCodeLimiter:    auth.NewLimiter(tvCodeTriesPerHour, time.Hour),
		resetLimiter:     auth.NewLimiter(resetRequestsPerHour, time.Hour),
		resetMailLimiter: auth.NewLimiter(resetMailsPerHour, time.Hour),
		resetTryLimiter:  auth.NewLimiter(resetTriesPerHour, time.Hour),
	}, nil
}

// Templates the server accepts. Adding one also needs a matching template in the player.
type template struct {
	ID       string
	Name     string
	Sections int // sections of the group the look shows, one grid each; 1 for a look that shows one
}

var templates = []template{
	{"classic", "Classic", 1}, {"bold", "Bold", 1}, {"grid", "Grid", 1}, {"hero", "Hero", 1}, {"sale", "Sale", 1}, {"banner", "Banner", 1},
	{"spotlight", "Spotlight", 1}, {"ticket", "Coupon Ticket", 1}, {"hang-tag", "Swing Tag", 1},
	{"pinboard", "Pinboard", 1}, {"ribbon", "Ribbon", 1}, {"neon", "Neon Sign", 1},
	{"doorway", "Doors Open", 1}, {"caution-tape", "Caution Tape", 1}, {"travel-poster", "Travel Poster", 1},
	{"glass", "Glass", 1}, {"bento", "Bento", 1},
	{"neo-brutal", "Neo Brutal", 1}, {"minimal", "Minimal", 1}, {"gradient-photo", "Gradient Photo", 1}, {"tilt", "Tilt Card", 1},
	{"stripe-split", "Stripe Split", 1},
	{"prime-time", "Prime Time", 1}, {"seoul", "Seoul Clean", 1}, {"tokyo", "Tokyo Block", 1}, {"shibuya", "Shibuya Cut", 1},
	{"mega-sale", "Mega Sale", 1}, {"gold-reserve", "Gold Reserve", 1}, {"fresh-table", "Fresh Table", 1}, {"idol-stage", "Idol Stage", 1},
	{"lookbook", "Lookbook", 1}, {"nusantara", "Nusantara", 1}, {"keynote", "Keynote", 1}, {"led-corner", "City Corner", 1},
	{"split", "Two grids", 2},
	{"two-side", "Side by side", 2}, {"two-side-left", "Side by side, left big", 2}, {"two-side-right", "Side by side, right big", 2},
	{"two-stack", "Top and bottom", 2}, {"two-stack-top", "Top and bottom, top big", 2}, {"two-stack-bottom", "Top and bottom, bottom big", 2},
	{"menu-board", "Menu Board", 2}, {"notebook", "Notebook", 2},
	{"three-columns", "Three columns", 3}, {"three-rows", "Three rows", 3}, {"three-big-left", "Big left", 3},
	{"three-big-right", "Big right", 3}, {"three-big-top", "Big top", 3}, {"three-big-bottom", "Big bottom", 3},
}

// Promos per page for the grid template. Each number splits into rows and columns cleanly.
var gridSizes = []int{1, 2, 3, 4, 6, 8, 9, 12}

// hexColor is a color as the group pickers send it: #rrggbb in lower case.
var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// newsLimit is the most characters the footer news can hold.
const newsLimit = 1000

func validGridSize(n int) bool {
	for _, g := range gridSizes {
		if g == n {
			return true
		}
	}
	return false
}

func validTemplate(id string) bool {
	for _, t := range templates {
		if t.ID == id {
			return true
		}
	}
	return false
}

// sectionCount is how many sections of its group a look shows, one grid each. 1 for the looks that show one section.
func sectionCount(id string) int {
	for _, t := range templates {
		if t.ID == id {
			return t.Sections
		}
	}
	return 1
}

// sectionPicks gives the group's picked sections for a look, in grid order.
func sectionPicks(id string, left, right, third int64) []int64 {
	return []int64{left, right, third}[:sectionCount(id)]
}

// Picture limits for content uploads. The real type is sniffed from the bytes; the sent type is not trusted.
const maxPicture = 5 << 20

// maxVideo is the largest video a promo may hold. Cloudflare refuses request bodies over 100 MB on its Free and Pro
// plans, and uploads come through Cloudflare, so a video stays under that with room for the form. The whole file is held
// in memory while it is saved (ponytail: streaming straight to the Space would need a presigned upload).
const maxVideo = 90 << 20

// pictureTypes maps each accepted picture type to its file extension in storage.
var pictureTypes = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}

// videoTypes maps each accepted promo video type to its file extension in storage. Only a promo may hold a video.
var videoTypes = map[string]string{"video/mp4": "mp4", "video/webm": "webm"}

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/passkey/login/start", s.passkeyLoginStart)
	mux.HandleFunc("POST /api/passkey/login/finish", s.passkeyLoginFinish)
	mux.HandleFunc("GET /api/register/status", s.signUpStatus)
	mux.HandleFunc("POST /api/register", s.register)
	mux.HandleFunc("POST /api/register/resend", s.resendSignUp)
	mux.HandleFunc("POST /api/register/verify", s.verifySignUp)
	mux.HandleFunc("POST /api/password/forgot", s.forgotPassword)
	mux.HandleFunc("POST /api/password/reset", s.resetPassword)
	mux.HandleFunc("POST /api/account/password", s.client(s.changePassword))
	mux.HandleFunc("POST /api/console/account/password", s.developer(s.changePassword))
	for base, only := range map[string]func(http.HandlerFunc) http.HandlerFunc{"/api/account": s.client, "/api/console/account": s.developer} {
		mux.HandleFunc("GET "+base+"/passkeys", only(s.listPasskeys))
		mux.HandleFunc("POST "+base+"/passkeys/start", only(s.addPasskeyStart))
		mux.HandleFunc("POST "+base+"/passkeys/finish", only(s.addPasskeyFinish))
		mux.HandleFunc("DELETE "+base+"/passkeys/{id}", only(s.deletePasskey))
	}

	// public API guide: no data, no secrets
	mux.HandleFunc("GET /docs/api", s.apiDocs)

	// client dashboard API: each client sees only its own groups, screens and API tokens
	mux.HandleFunc("GET /api/admin/time-zone", s.client(s.getTimeZone))
	mux.HandleFunc("PUT /api/admin/time-zone", s.clientOwner(s.saveTimeZone))
	mux.HandleFunc("GET /api/admin/templates", s.client(s.listTemplates))
	mux.HandleFunc("GET /api/admin/groups", s.client(s.listGroups))
	mux.HandleFunc("POST /api/admin/groups", s.clientEditor(s.createGroup))
	mux.HandleFunc("GET /api/admin/groups/{id}", s.client(s.getGroup))
	mux.HandleFunc("PUT /api/admin/groups/{id}", s.clientEditor(s.updateGroup))
	mux.HandleFunc("DELETE /api/admin/groups/{id}", s.clientEditor(s.deleteGroup))
	mux.HandleFunc("PUT /api/admin/groups/{id}/logo", s.clientEditor(s.saveGroupLogo))
	mux.HandleFunc("DELETE /api/admin/groups/{id}/logo", s.clientEditor(s.deleteGroupLogo))
	mux.HandleFunc("GET /api/admin/screens", s.client(s.listScreens))
	mux.HandleFunc("POST /api/admin/screens", s.clientEditor(s.createScreen))
	mux.HandleFunc("GET /api/admin/screens/{id}", s.client(s.getScreen))
	mux.HandleFunc("PUT /api/admin/screens/{id}", s.clientEditor(s.updateScreen))
	mux.HandleFunc("DELETE /api/admin/screens/{id}", s.clientEditor(s.deleteScreen))
	mux.HandleFunc("POST /api/admin/screens/{id}/new-key", s.clientEditor(s.newScreenKey))
	mux.HandleFunc("POST /api/admin/screens/{id}/tv-code", s.clientEditor(s.newTVCode))
	mux.HandleFunc("GET /api/admin/groups/{id}/qr-scans", s.client(s.groupScans))
	mux.HandleFunc("GET /api/admin/groups/{id}/shown", s.client(s.groupShown))
	mux.HandleFunc("GET /api/admin/screens/{id}/online", s.client(s.screenOnline))
	mux.HandleFunc("GET /api/admin/groups/{id}/sections", s.client(s.listSections))
	mux.HandleFunc("POST /api/admin/groups/{id}/sections", s.clientEditor(s.createSection))
	mux.HandleFunc("PUT /api/admin/sections/{id}", s.clientEditor(s.updateSection))
	mux.HandleFunc("DELETE /api/admin/sections/{id}", s.clientEditor(s.deleteSection))
	mux.HandleFunc("PUT /api/admin/screens/{id}/shown-section", s.clientEditor(s.setShownSection))
	mux.HandleFunc("GET /api/admin/groups/{id}/contents", s.client(s.listGroupContents))
	mux.HandleFunc("POST /api/admin/groups/{id}/contents", s.clientEditor(s.createContent))
	mux.HandleFunc("PUT /api/admin/contents/{id}", s.clientEditor(s.updateContent))
	mux.HandleFunc("DELETE /api/admin/contents/{id}", s.clientEditor(s.deleteContent))
	mux.HandleFunc("GET /api/admin/api-tokens", s.client(s.listAPITokens))
	mux.HandleFunc("POST /api/admin/api-tokens", s.clientOwner(s.createAPIToken))
	mux.HandleFunc("DELETE /api/admin/api-tokens/{id}", s.clientOwner(s.deleteAPIToken))
	// the team: every role may see the list; only an owner changes it
	mux.HandleFunc("GET /api/admin/team", s.client(s.listTeam))
	mux.HandleFunc("POST /api/admin/team", s.clientOwner(s.addMember))
	mux.HandleFunc("PUT /api/admin/team/{id}", s.clientOwner(s.changeMemberRole))
	mux.HandleFunc("DELETE /api/admin/team/{id}", s.clientOwner(s.removeMember))
	mux.HandleFunc("POST /api/admin/team/{id}/password", s.clientOwner(s.resetMemberPassword))
	mux.HandleFunc("GET /api/admin/billing", s.client(s.clientBilling))
	mux.HandleFunc("POST /api/admin/billing/buy", s.clientOwner(s.buyMonths))
	mux.HandleFunc("DELETE /api/admin/billing/unused-screens", s.clientOwner(s.dropUnusedQuota))
	mux.HandleFunc("POST /api/admin/payments/quote", s.clientOwner(s.quotePayment))
	mux.HandleFunc("POST /api/admin/payments", s.clientOwner(s.createPayment))
	// owner only: this check can settle the payment (see getPayment), and the reply carries the QR to pay
	mux.HandleFunc("GET /api/admin/payments/{id}", s.clientOwner(s.getPayment))
	// Midtrans' payment notification. Not signed in: the signature in the body is the check (see midtransNotify).
	mux.HandleFunc("POST /api/payments/midtrans", s.midtransNotify)
	mux.HandleFunc("POST /api/admin/storage-quota/buy", s.clientOwner(s.buyStorageQuota))

	// content API: a client's own system adds and changes promo slides, with a client API token
	mux.HandleFunc("GET /api/v1/groups/{id}/sections", s.apiClient(s.listSections))
	mux.HandleFunc("GET /api/v1/groups/{id}/contents", s.apiClient(s.listGroupContents))
	mux.HandleFunc("POST /api/v1/groups/{id}/contents", s.apiClient(s.createContent))
	mux.HandleFunc("PUT /api/v1/contents/{id}", s.apiClient(s.updateContent))
	mux.HandleFunc("DELETE /api/v1/contents/{id}", s.apiClient(s.deleteContent))

	// developer console API: manage clients
	mux.HandleFunc("GET /api/console/clients", s.developer(s.listClients))
	mux.HandleFunc("POST /api/console/clients", s.developer(s.createClient))
	mux.HandleFunc("GET /api/console/clients/{id}", s.developer(s.getClient))
	mux.HandleFunc("GET /api/console/clients/{id}/promo-summary", s.developer(s.promoSummary))
	mux.HandleFunc("GET /api/console/clients/{id}/groups", s.developer(s.clientGroups))
	mux.HandleFunc("GET /api/console/clients/{id}/api-tokens", s.developer(s.clientAPITokens))
	mux.HandleFunc("PUT /api/console/clients/{id}", s.developer(s.updateClient))
	mux.HandleFunc("POST /api/console/clients/{id}/reset-password", s.developer(s.setClientLogin))
	mux.HandleFunc("GET /api/console/storage", s.developer(s.getStorage))
	mux.HandleFunc("PUT /api/console/storage", s.developer(s.saveStorage))
	mux.HandleFunc("POST /api/console/storage/test", s.developer(s.testStorage))
	mux.HandleFunc("GET /api/console/dashboard-address", s.developer(s.getDashboardAddress))
	mux.HandleFunc("GET /api/console/pricing", s.developer(s.getPricing))
	mux.HandleFunc("PUT /api/console/pricing", s.developer(s.savePricing))
	mux.HandleFunc("GET /api/console/clients/{id}/billing", s.developer(s.consoleBilling))
	mux.HandleFunc("PUT /api/console/clients/{id}/billing", s.developer(s.setClientBilling))
	mux.HandleFunc("PUT /api/console/clients/{id}/free", s.developer(s.setClientFree))
	mux.HandleFunc("POST /api/console/clients/{id}/credit", s.developer(s.addCredit))
	mux.HandleFunc("PUT /api/console/dashboard-address", s.developer(s.saveDashboardAddress))
	mux.HandleFunc("GET /api/console/free-screens", s.developer(s.getFreeScreens))
	mux.HandleFunc("PUT /api/console/free-screens", s.developer(s.saveFreeScreens))
	mux.HandleFunc("GET /api/console/site-popup", s.developer(s.getSitePopup))
	mux.HandleFunc("PUT /api/console/site-popup", s.developer(s.saveSitePopup))
	mux.HandleFunc("GET /api/console/storage-settings", s.developer(s.getStorageSettings))
	mux.HandleFunc("PUT /api/console/storage-settings", s.developer(s.saveStorageSettings))
	mux.HandleFunc("GET /api/console/mail", s.developer(s.getMail))
	mux.HandleFunc("PUT /api/console/mail", s.developer(s.saveMail))
	mux.HandleFunc("POST /api/console/mail/test", s.developer(s.testMail))
	mux.HandleFunc("GET /api/console/payment-settings", s.developer(s.getPaymentSettings))
	mux.HandleFunc("PUT /api/console/payment-settings", s.developer(s.savePaymentSettings))
	mux.HandleFunc("POST /api/console/payment-settings/test", s.developer(s.testPaymentSettings))
	mux.HandleFunc("GET /api/console/reports/{name}", s.developer(s.report))
	mux.HandleFunc("POST /api/console/follow-ups", s.developer(s.addFollowUp))

	// screens: no sign-in, the key in the address is the only access. Screens in the field still use the old
	// /station/ links, so both prefixes are served.
	for _, p := range []string{"/screen/", "/station/"} {
		mux.HandleFunc("GET "+p+"{key}", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/screen/"+r.PathValue("key")+"/", http.StatusMovedPermanently)
		})
		mux.HandleFunc("GET "+p+"{key}/{$}", s.screenPage)
		mux.HandleFunc("GET "+p+"{key}/config", s.screenConfig)
		mux.HandleFunc("GET "+p+"{key}/promos", s.screenPromos)
		mux.HandleFunc("GET "+p+"{key}/picture/{id}", s.screenPicture)
		mux.HandleFunc("GET "+p+"{key}/logo", s.screenLogo)
		mux.HandleFunc("GET "+p+"{key}/events", s.screenEvents)
		mux.HandleFunc("POST "+p+"{key}/shown", s.screenShown)
		mux.HandleFunc("GET "+p+"{key}/more", s.moreScreens)
	}

	// a TV types a short code here instead of the long screen link (see tv_code.go)
	mux.HandleFunc("GET /tv", s.tvCodePage)
	// the QR code on a screen opens this short link (see qr_scans.go)
	mux.HandleFunc("GET /q/{code}", s.openQR)
	mux.HandleFunc("POST /api/tv-code", s.useTVCode)

	mux.Handle("GET /player/", http.StripPrefix("/player/", http.FileServerFS(web.PlayerFS())))
	// older links used /admin/; send them to the home page
	mux.HandleFunc("GET /admin/{rest...}", func(w http.ResponseWriter, r *http.Request) {
		// drop leading slashes, so an encoded "/" cannot turn the target into another site
		http.Redirect(w, r, "/"+strings.TrimLeft(r.PathValue("rest"), "/\\"), http.StatusMovedPermanently)
	})
	mux.Handle("GET /site/", http.StripPrefix("/site/", http.FileServerFS(web.SiteFS())))
	mux.HandleFunc("GET /", s.app)
	return nosniff(s.announce(mux))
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
	if s.siteHost != "" && strings.TrimPrefix(strings.ToLower(hostName(r.Host)), "www.") == s.siteHost {
		s.site(w, r)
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

// site serves the public website on its own address. Any other page (sign-up, sign-in) opens on the client dashboard address.
func (s *Server) site(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/")
	if rel != "" {
		if info, err := fs.Stat(web.SiteFS(), rel); err != nil || info.IsDir() {
			addr, err := s.store.GetDashboardAddress(r.Context())
			if err != nil && !errors.Is(err, store.ErrNotFound) {
				s.fail(w, err)
				return
			}
			if addr == "" {
				http.NotFound(w, r)
				return
			}
			http.Redirect(w, r, strings.TrimRight(addr, "/")+r.URL.RequestURI(), http.StatusFound)
			return
		}
	}
	if rel == "" {
		rel = "index.html"
	}
	http.ServeFileFS(w, r, web.SiteFS(), rel)
}

// hostName drops the port from a web address host, for example "console.example.com:8080".
func hostName(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return host
}

// principal is the signed-in user, or the client of an API token, for one request.
type principal struct {
	userID     int64
	clientID   int64
	clientRole string // the role of a client sign-in (store.RoleOwner and the rest); an API token acts as an owner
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
		// A token issued before the last password change stops working, so a changed password signs out old sessions.
		if issued, ok := s.tokens.IssuedAt(token); !ok || (u.PasswordChangedAt != nil && issued.Before(*u.PasswordChangedAt)) {
			writeError(w, http.StatusUnauthorized, "Please sign in again.")
			return
		}
		if !u.ClientActive {
			writeError(w, http.StatusForbidden, "This client is turned off. Ask your developer.")
			return
		}
		p := principal{userID: u.ID, clientID: u.ClientID, clientRole: u.ClientRole}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, p)))
	}
}

// client lets through a signed-in client user, whatever the role. Use it for reads and for the own-password change.
func (s *Server) client(next http.HandlerFunc) http.HandlerFunc { return s.signedIn("client", next) }

// clientEditor lets through a client user who may change groups, screens and promos: an owner or an editor.
func (s *Server) clientEditor(next http.HandlerFunc) http.HandlerFunc {
	return s.client(needRole(next, store.RoleOwner, store.RoleEditor))
}

// clientOwner lets through a client user who is an owner: the team, API tokens, billing and purchases.
func (s *Server) clientOwner(next http.HandlerFunc) http.HandlerFunc {
	return s.client(needRole(next, store.RoleOwner))
}

// needRole lets the request through only when the signed-in client role is one of roles. Otherwise it answers 403.
func needRole(next http.HandlerFunc, roles ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(roles, principalOf(r).clientRole) {
			writeError(w, http.StatusForbidden, "Your sign-in is not allowed to change this. Ask the owner of this client.")
			return
		}
		next(w, r)
	}
}

// developer lets through a signed-in developer.
func (s *Server) developer(next http.HandlerFunc) http.HandlerFunc {
	return s.signedIn("developer", next)
}

// apiClient lets through a request that carries a client API token. The token must be known, and its client switched on.
// A used token gets its last_used_at set.
func (s *Server) apiClient(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		a, err := s.store.ClientByAPIToken(r.Context(), token)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "The API token is missing or not valid.")
			return
		}
		if err != nil {
			s.fail(w, err)
			return
		}
		if !a.ClientActive {
			writeError(w, http.StatusForbidden, "This client is turned off.")
			return
		}
		if err := s.store.TouchAPIToken(r.Context(), a.TokenID); err != nil {
			s.fail(w, err)
			return
		}
		// only an owner can create an API token, so a token has owner rights in the client
		p := principal{clientID: a.ClientID, clientRole: store.RoleOwner}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, p)))
	}
}

// principalOf returns the signed-in user of the request. Only handlers behind signedIn or apiClient use it.
func principalOf(r *http.Request) principal {
	p, _ := r.Context().Value(ctxKey{}).(principal)
	return p
}

// clientID returns the client of the signed-in client user, or of the API token.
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

// tooManyWrongTries is the reply to an address that is blocked after too many wrong passwords. Sign-in and the
// email confirm (which also gives a session) both use it.
const tooManyWrongTries = "Too many wrong tries. Wait 10 minutes and try again."

// wrongLoginMessage is the reply for every failed sign-in, so the reply does not show which accounts exist or are confirmed.
const wrongLoginMessage = "Wrong email or password. If you just signed up, open the link in your email first."

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if s.limiter.Blocked(ip) {
		writeError(w, http.StatusTooManyRequests, tooManyWrongTries)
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
	// An account that has not confirmed its email gets the same reply as a wrong password. Otherwise the
	// reply would show who has a confirmed account. The text also helps someone who just signed up.
	if !auth.CheckPassword(in.Password, hash) || err != nil || !u.Verified {
		s.limiter.Failed(ip)
		writeError(w, http.StatusUnauthorized, wrongLoginMessage)
		return
	}
	s.limiter.Reset(ip)
	s.finishLogin(w, r, u)
}

// finishLogin answers a sign-in whose password or fingerprint was right: the last checks, then the token.
func (s *Server) finishLogin(w http.ResponseWriter, r *http.Request, u store.User) {
	if u.Role == "client" && !u.ClientActive {
		writeError(w, http.StatusForbidden, "This client is turned off. Ask your developer.")
		return
	}
	if msg := s.wrongAddress(r, u.Role); msg != "" {
		writeError(w, http.StatusForbidden, msg)
		return
	}
	if err := s.store.TouchLogin(r.Context(), u.ID); err != nil {
		s.log.Error("last sign-in time was not saved", "error", err) // the sign-in still goes through
	}
	token, exp := s.tokens.Issue(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "expires_at": exp, "role": u.Role, "client_role": u.ClientRole})
}

// changePassword lets a signed-in user, client or developer, set a new password. The current password must be right first.
// Every older sign-in stops working; the answer carries a new token, so only this device stays signed in.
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
	token, exp := s.tokens.Issue(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "expires_at": exp})
}

func (s *Server) listTemplates(w http.ResponseWriter, r *http.Request) {
	counts, err := s.store.CountScreensByTemplate(r.Context(), clientID(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	type row struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		ScreenCount int    `json:"screen_count"`
		Sections    int    `json:"sections"`
	}
	out := make([]row, 0, len(templates))
	for _, t := range templates {
		out = append(out, row{t.ID, t.Name, counts[t.ID], t.Sections})
	}
	writeJSON(w, http.StatusOK, out)
}

// ---- screen groups (client dashboard) ----

type groupDTO struct {
	ID              int64     `json:"id"`
	Name            string    `json:"name"`
	Template        string    `json:"template"`
	SlideSeconds    int       `json:"slide_seconds"`
	RefreshSeconds  int       `json:"refresh_seconds"`
	ItemsPerPage    int       `json:"items_per_page"`
	News            string    `json:"news"`
	Color           string    `json:"color"`
	BackgroundColor string    `json:"background_color"`
	FooterTextColor string    `json:"footer_text_color"`
	LogoSide        string    `json:"logo_side"`
	Logo            bool      `json:"logo"` // true when the group has a logo
	SplitLeft       int64     `json:"split_left"`
	SplitRight      int64     `json:"split_right"`
	SplitThird      int64     `json:"split_third"`
	QREnabled       bool      `json:"qr_enabled"`
	QRURL           string    `json:"qr_url"` // the link the QR code opens, "" when none
	Event           string    `json:"event"`
	YouTubeSound    bool      `json:"youtube_sound"` // promos' YouTube videos play with sound on every screen
	ScreenCount     int       `json:"screen_count"`
	ContentCount    int       `json:"content_count"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func toGroupDTO(g store.Group) groupDTO {
	return groupDTO{
		ID: g.ID, Name: g.Name, Template: g.Template, SlideSeconds: g.SlideSeconds, RefreshSeconds: g.RefreshSeconds,
		ItemsPerPage: g.ItemsPerPage, News: g.News, Color: g.Color, Logo: g.LogoKey != "",
		BackgroundColor: g.BackgroundColor, FooterTextColor: g.FooterTextColor, LogoSide: g.LogoSide,
		SplitLeft: g.SplitLeft, SplitRight: g.SplitRight, SplitThird: g.SplitThird, QREnabled: g.QREnabled, QRURL: g.QRURL, Event: g.Event, YouTubeSound: g.YouTubeSound,
		ScreenCount: g.ScreenCount, ContentCount: g.ContentCount,
		CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt,
	}
}

// groupInput is the group form: a name, plus the layout, timing and branding that screens inherit.
type groupInput struct {
	Name            string `json:"name"`
	Template        string `json:"template"`
	SlideSeconds    int    `json:"slide_seconds"`
	RefreshSeconds  int    `json:"refresh_seconds"`
	ItemsPerPage    int    `json:"items_per_page"`
	News            string `json:"news"`
	Color           string `json:"color"`
	BackgroundColor string `json:"background_color"`
	FooterTextColor string `json:"footer_text_color"`
	LogoSide        string `json:"logo_side"`
	SplitLeft       int64  `json:"split_left"`
	SplitRight      int64  `json:"split_right"`
	SplitThird      int64  `json:"split_third"`
	QREnabled       bool   `json:"qr_enabled"`
	QRURL           string `json:"qr_url"`
	Event           string `json:"event"`
	YouTubeSound    bool   `json:"youtube_sound"`
}

// checkGroup tidies the group form and returns a message for the first problem, or "".
// The special events a group can show; "" is none. The player styles each one (the .ev- rules in app.css).
var specialEvents = map[string]bool{"": true, "christmas": true, "new-year": true, "eid": true, "ramadan": true,
	"valentine": true, "independence": true, "double-date": true, "chinese-new-year": true}

func checkGroup(in *groupInput) string {
	if msg := checkGroupName(&in.Name); msg != "" {
		return msg
	}
	if utf8.RuneCountInString(in.News) > newsLimit {
		return "The news can be up to 1000 characters."
	}
	for _, c := range []*string{&in.Color, &in.BackgroundColor, &in.FooterTextColor} {
		*c = strings.ToLower(*c)
		if *c != "" && !hexColor.MatchString(*c) {
			return "Pick each color from its picker."
		}
	}
	if in.LogoSide == "" {
		in.LogoSide = "left"
	}
	if in.LogoSide != "left" && in.LogoSide != "right" {
		return "The logo side is left or right."
	}
	if !specialEvents[in.Event] {
		return "Pick a special event from the list, or none."
	}
	if msg := checkQR(in.QREnabled, &in.QRURL); msg != "" {
		return msg
	}
	return checkTiming(in.Template, in.SlideSeconds, in.RefreshSeconds, in.ItemsPerPage)
}

// validGroup checks a whole group form, including the sections a look shows. It writes the answer
// and returns false on a problem. groupID is 0 for a new group, which has no sections yet.
func (s *Server) validGroup(w http.ResponseWriter, r *http.Request, groupID int64, in *groupInput) bool {
	msg := checkGroup(in)
	if msg == "" && sectionCount(in.Template) > 1 {
		var err error
		if msg, err = s.splitMsg(r, groupID, in); err != nil {
			s.fail(w, err)
			return false
		}
	}
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return false
	}
	return true
}

// splitMsg checks that a look with sections has a different section of this group for each grid. It returns a
// message for the first problem, or "".
func (s *Server) splitMsg(r *http.Request, groupID int64, in *groupInput) (string, error) {
	picks := sectionPicks(in.Template, in.SplitLeft, in.SplitRight, in.SplitThird)
	for i, id := range picks {
		if id == 0 || slices.Index(picks, id) != i {
			return "Pick a different section for each grid.", nil
		}
	}
	for _, id := range picks {
		sec, err := s.store.GetSection(r.Context(), clientID(r), id)
		if errors.Is(err, store.ErrNotFound) || (err == nil && sec.GroupID != groupID) {
			return "Pick sections of this group.", nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", nil
}

// checkTiming returns a message for the first bad layout or timing value, or "".
func checkTiming(template string, slide, refresh, items int) string {
	switch {
	case !validTemplate(template):
		return "Pick a template."
	case slide < 2 || slide > 120:
		return "Slide time must be 2 to 120 seconds."
	case refresh < 30 || refresh > 3600:
		return "Refresh time must be 30 to 3600 seconds."
	case !validGridSize(items):
		return "Pick how many items per page: 1, 2, 3, 4, 6, 8, 9 or 12."
	}
	return ""
}

// checkGroupName tidies the group name and returns a message when it is not usable, or "".
func checkGroupName(name *string) string {
	*name = strings.TrimSpace(*name)
	if n := utf8.RuneCountInString(*name); n < 1 || n > 100 {
		return "Give the group a name (up to 100 characters)."
	}
	return ""
}

func (s *Server) listGroups(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListGroups(r.Context(), clientID(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]groupDTO, 0, len(list))
	for _, g := range list {
		out = append(out, toGroupDTO(g))
	}
	writeJSON(w, http.StatusOK, out)
}

// createGroup makes a group. A field that is not sent gets the default: classic, 10 s a slide, 300 s refresh, 6 items.
func (s *Server) createGroup(w http.ResponseWriter, r *http.Request) {
	in := groupInput{Template: "classic", SlideSeconds: 10, RefreshSeconds: 300, ItemsPerPage: 6}
	if !decode(w, r, &in) {
		return
	}
	if !s.validGroup(w, r, 0, &in) {
		return
	}
	g := store.Group{
		ClientID: clientID(r), Name: in.Name, Template: in.Template,
		SlideSeconds: in.SlideSeconds, RefreshSeconds: in.RefreshSeconds, ItemsPerPage: in.ItemsPerPage,
		News: in.News, Color: in.Color, BackgroundColor: in.BackgroundColor, FooterTextColor: in.FooterTextColor, LogoSide: in.LogoSide, SplitLeft: in.SplitLeft, SplitRight: in.SplitRight, SplitThird: in.SplitThird,
		QREnabled: in.QREnabled, QRURL: in.QRURL, Event: in.Event, YouTubeSound: in.YouTubeSound,
	}
	if err := s.store.SaveGroup(r.Context(), &g); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadGroup(w, r, g.ID, http.StatusCreated)
}

func (s *Server) getGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.reloadGroup(w, r, id, http.StatusOK)
}

func (s *Server) updateGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	g, err := s.store.GetGroup(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Group not found.") {
		return
	}
	// a field that is not sent keeps its saved value
	in := groupInput{
		Name: g.Name, Template: g.Template, SlideSeconds: g.SlideSeconds, RefreshSeconds: g.RefreshSeconds, ItemsPerPage: g.ItemsPerPage,
		News: g.News, Color: g.Color, BackgroundColor: g.BackgroundColor, FooterTextColor: g.FooterTextColor, LogoSide: g.LogoSide, SplitLeft: g.SplitLeft, SplitRight: g.SplitRight, SplitThird: g.SplitThird,
		QREnabled: g.QREnabled, QRURL: g.QRURL, Event: g.Event, YouTubeSound: g.YouTubeSound,
	}
	if !decode(w, r, &in) {
		return
	}
	if !s.validGroup(w, r, id, &in) {
		return
	}
	g.Name, g.Template = in.Name, in.Template
	g.SlideSeconds, g.RefreshSeconds, g.ItemsPerPage = in.SlideSeconds, in.RefreshSeconds, in.ItemsPerPage
	g.News, g.Color, g.SplitLeft, g.SplitRight, g.SplitThird = in.News, in.Color, in.SplitLeft, in.SplitRight, in.SplitThird
	g.BackgroundColor, g.FooterTextColor, g.LogoSide = in.BackgroundColor, in.FooterTextColor, in.LogoSide
	g.QREnabled, g.QRURL, g.Event = in.QREnabled, in.QRURL, in.Event
	g.YouTubeSound = in.YouTubeSound
	if err := s.store.SaveGroup(r.Context(), &g); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadGroup(w, r, id, http.StatusOK)
}

func (s *Server) deleteGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	keys, err := s.store.DeleteGroup(r.Context(), clientID(r), id)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "Group not found.")
	case errors.Is(err, store.ErrInUse):
		writeError(w, http.StatusConflict, "This group still has screens. Move or delete them first.")
	case err != nil:
		s.fail(w, err)
	default:
		for _, key := range keys {
			s.dropPicture(r.Context(), key)
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// saveGroupLogo sets a group's logo. Send the image in the picture field. A new logo replaces the old one.
func (s *Server) saveGroupLogo(w http.ResponseWriter, r *http.Request) {
	g, ok := s.ownGroup(w, r)
	if !ok {
		return
	}
	if !readUpload(w, r, maxPicture) {
		return
	}
	data, ctype, msg := readPicture(r)
	if msg == "" && data == nil {
		msg = "logo is required. Send the image in the picture field."
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	pic, err := s.putPicture(r.Context(), clientID(r), g.ID, ctype, data, g.LogoKey)
	if err != nil {
		s.pictureError(w, err)
		return
	}
	old, err := s.store.SetGroupLogo(r.Context(), clientID(r), g.ID, pic.Key)
	if err != nil {
		s.dropPicture(r.Context(), pic.Key) // the new object is not used, so it goes
		s.pictureError(w, err)
		return
	}
	s.dropPicture(r.Context(), old)
	s.reloadGroup(w, r, g.ID, http.StatusOK)
}

// deleteGroupLogo removes a group's logo. Its screens then show none.
func (s *Server) deleteGroupLogo(w http.ResponseWriter, r *http.Request) {
	g, ok := s.ownGroup(w, r)
	if !ok {
		return
	}
	old, err := s.store.SetGroupLogo(r.Context(), clientID(r), g.ID, "")
	if s.lookupFailed(w, err, "Group not found.") {
		return
	}
	s.dropPicture(r.Context(), old)
	s.reloadGroup(w, r, g.ID, http.StatusOK)
}

func (s *Server) reloadGroup(w http.ResponseWriter, r *http.Request, id int64, status int) {
	g, err := s.store.GetGroup(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Group not found.") {
		return
	}
	writeJSON(w, status, toGroupDTO(g))
}

// ---- sections (client dashboard and content API) ----

// sectionDTO is one part of a screen group. content_count counts the promos in it.
type sectionDTO struct {
	ID           int64     `json:"id"`
	GroupID      int64     `json:"group_id"`
	Name         string    `json:"name"`
	ContentCount int       `json:"content_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func toSectionDTO(sec store.Section) sectionDTO {
	return sectionDTO{ID: sec.ID, GroupID: sec.GroupID, Name: sec.Name, ContentCount: sec.ContentCount, CreatedAt: sec.CreatedAt, UpdatedAt: sec.UpdatedAt}
}

type sectionInput struct {
	Name string `json:"name"`
}

// checkSectionName tidies the section name and returns a message when it is not usable, or "".
func checkSectionName(name *string) string {
	*name = strings.TrimSpace(*name)
	if n := utf8.RuneCountInString(*name); n < 1 || n > 100 {
		return "Give the section a name (1 to 100 characters)."
	}
	return ""
}

// sectionFits writes the error and returns false when a section is not one of the group's sections. 0 means no section.
func (s *Server) sectionFits(w http.ResponseWriter, r *http.Request, groupID, sectionID int64) bool {
	if sectionID == 0 {
		return true
	}
	sec, err := s.store.GetSection(r.Context(), clientID(r), sectionID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && sec.GroupID != groupID) {
		writeError(w, http.StatusBadRequest, "Pick a section of this group.")
		return false
	}
	if err != nil {
		s.fail(w, err)
		return false
	}
	return true
}

func (s *Server) listSections(w http.ResponseWriter, r *http.Request) {
	g, ok := s.ownGroup(w, r)
	if !ok {
		return
	}
	list, err := s.store.ListSections(r.Context(), g.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]sectionDTO, 0, len(list))
	for _, sec := range list {
		out = append(out, toSectionDTO(sec))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createSection(w http.ResponseWriter, r *http.Request) {
	g, ok := s.ownGroup(w, r)
	if !ok {
		return
	}
	var in sectionInput
	if !decode(w, r, &in) {
		return
	}
	if msg := checkSectionName(&in.Name); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	sec := store.Section{GroupID: g.ID, Name: in.Name}
	if err := s.store.SaveSection(r.Context(), &sec); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadSection(w, r, sec.ID, http.StatusCreated)
}

func (s *Server) updateSection(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	sec, err := s.store.GetSection(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Section not found.") {
		return
	}
	var in sectionInput
	if !decode(w, r, &in) {
		return
	}
	if msg := checkSectionName(&in.Name); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	sec.Name = in.Name
	if err := s.store.SaveSection(r.Context(), &sec); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadSection(w, r, id, http.StatusOK)
}

func (s *Server) deleteSection(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := s.store.DeleteSection(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Section not found.") {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) reloadSection(w http.ResponseWriter, r *http.Request, id int64, status int) {
	sec, err := s.store.GetSection(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Section not found.") {
		return
	}
	writeJSON(w, status, toSectionDTO(sec))
}

// shownSectionInput is the screen's choice: one section of its group, or 0 for every section.
type shownSectionInput struct {
	SectionID int64 `json:"section_id"`
}

func (s *Server) setShownSection(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	st, err := s.store.GetScreen(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	var in shownSectionInput
	if !decode(w, r, &in) {
		return
	}
	if !s.sectionFits(w, r, st.GroupID, in.SectionID) {
		return
	}
	if err := s.store.SetShownSection(r.Context(), clientID(r), id, in.SectionID); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadScreen(w, r, id, http.StatusOK)
}

// ---- screens (client dashboard) ----

// ownSettingsDTO is the screen's own layout and timing. They are kept while the screen uses group settings.
type ownSettingsDTO struct {
	Template       string `json:"template"`
	SlideSeconds   int    `json:"slide_seconds"`
	RefreshSeconds int    `json:"refresh_seconds"`
	ItemsPerPage   int    `json:"items_per_page"`
}

type screenDTO struct {
	ID               int64          `json:"id"`
	Name             string         `json:"name"`
	UseGroupSettings bool           `json:"use_group_settings"`
	OwnSettings      ownSettingsDTO `json:"own_settings"`
	// the template and timing the screen shows: the group's when it uses group settings, else its own
	Template       string `json:"template"`
	Width          int    `json:"width"`
	Height         int    `json:"height"`
	GroupID        int64  `json:"group_id"`
	GroupName      string `json:"group_name"`
	ShownSectionID int64  `json:"shown_section_id"` // 0 when the screen shows every section
	SlideSeconds   int    `json:"slide_seconds"`
	RefreshSeconds int    `json:"refresh_seconds"`
	ItemsPerPage   int    `json:"items_per_page"`
	ScreenKey      string `json:"screen_key"`
	ScreenPath     string `json:"screen_path"`
	ContentCount   int    `json:"content_count"`
	// "online", "offline", "never" (no connection yet) or "off" (turned off); last_seen_at is null before the first connection
	Connection string     `json:"connection"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func toScreenDTO(st store.Screen) screenDTO {
	now := time.Now()
	var seen *time.Time
	if st.LastSeenAt.Valid {
		t := st.LastSeenAt.Time
		seen = &t
	}
	return screenDTO{
		Connection: screenConnection(st, now), LastSeenAt: seen,
		ID: st.ID, Name: st.Name, UseGroupSettings: st.UseGroupSettings,
		OwnSettings: ownSettingsDTO{Template: st.OwnTemplate, SlideSeconds: st.OwnSlideSeconds, RefreshSeconds: st.OwnRefreshSeconds, ItemsPerPage: st.OwnItemsPerPage},
		Template:    st.Template, Width: st.Width, Height: st.Height,
		GroupID: st.GroupID, GroupName: st.GroupName, ShownSectionID: st.ShownSectionID,
		SlideSeconds: st.SlideSeconds, RefreshSeconds: st.RefreshSeconds, ItemsPerPage: st.ItemsPerPage,
		ScreenKey: st.Key, ScreenPath: "/screen/" + st.Key + "/", ContentCount: st.ContentCount,
		CreatedAt: st.CreatedAt, UpdatedAt: st.UpdatedAt,
	}
}

type screenInput struct {
	Name             string `json:"name"`
	UseGroupSettings bool   `json:"use_group_settings"`
	Template         string `json:"template"`
	Width            int    `json:"width"`
	Height           int    `json:"height"`
	GroupID          int64  `json:"group_id"`
	SlideSeconds     int    `json:"slide_seconds"`
	RefreshSeconds   int    `json:"refresh_seconds"`
	ItemsPerPage     int    `json:"items_per_page"`
}

// checkScreen returns a message for the first problem, or "". The error is for database failures.
// The group must belong to the same client, so a client cannot use another client's group.
func (s *Server) checkScreen(r *http.Request, in *screenInput) (string, error) {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "" || len(in.Name) > 100:
		return "Give the screen a name (up to 100 characters).", nil
	case in.Width < 320 || in.Width > 7680 || in.Height < 320 || in.Height > 4320:
		return "Screen size must be 320 to 7680 wide and 320 to 4320 high.", nil
	}
	if msg := checkTiming(in.Template, in.SlideSeconds, in.RefreshSeconds, in.ItemsPerPage); msg != "" {
		return msg, nil
	}
	_, err := s.store.GetGroup(r.Context(), clientID(r), in.GroupID)
	if errors.Is(err, store.ErrNotFound) {
		return "Pick a screen group.", nil
	}
	return "", err
}

func (s *Server) listScreens(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListScreens(r.Context(), clientID(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]screenDTO, 0, len(list))
	for _, st := range list {
		out = append(out, toScreenDTO(st))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createScreen(w http.ResponseWriter, r *http.Request) {
	var in screenInput
	if !decode(w, r, &in) {
		return
	}
	msg, err := s.checkScreen(r, &in)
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
	st := store.Screen{
		ClientID: clientID(r), Name: in.Name, Template: in.Template, Width: in.Width, Height: in.Height,
		GroupID: in.GroupID, SlideSeconds: in.SlideSeconds, RefreshSeconds: in.RefreshSeconds, ItemsPerPage: in.ItemsPerPage,
		UseGroupSettings: in.UseGroupSettings, Key: key,
	}
	if err := s.store.AddScreen(r.Context(), &st); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadScreen(w, r, st.ID, http.StatusCreated)
}

func (s *Server) getScreen(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.reloadScreen(w, r, id, http.StatusOK)
}

func (s *Server) updateScreen(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	st, err := s.store.GetScreen(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	var in screenInput
	if !decode(w, r, &in) {
		return
	}
	msg, err := s.checkScreen(r, &in)
	if err != nil {
		s.fail(w, err)
		return
	}
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	st.Name, st.Template, st.Width, st.Height = in.Name, in.Template, in.Width, in.Height
	if st.GroupID != in.GroupID {
		st.ShownSectionID = 0 // sections belong to one group: a moved screen shows every section of its new group
	}
	st.GroupID, st.SlideSeconds, st.RefreshSeconds = in.GroupID, in.SlideSeconds, in.RefreshSeconds
	st.ItemsPerPage = in.ItemsPerPage
	st.UseGroupSettings = in.UseGroupSettings
	if err := s.store.SaveScreen(r.Context(), &st); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadScreen(w, r, id, http.StatusOK)
}

func (s *Server) deleteScreen(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetScreen(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	if err := s.store.DeleteScreen(r.Context(), clientID(r), id); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// newScreenKey gives the screen a new key. The old screen link stops working.
func (s *Server) newScreenKey(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := s.store.GetScreen(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	key, err := newKey()
	if err != nil {
		s.fail(w, err)
		return
	}
	if err := s.store.SetScreenKey(r.Context(), clientID(r), id, key); err != nil {
		s.fail(w, err)
		return
	}
	s.reloadScreen(w, r, id, http.StatusOK)
}

func (s *Server) reloadScreen(w http.ResponseWriter, r *http.Request, id int64, status int) {
	st, err := s.store.GetScreen(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Screen not found.") {
		return
	}
	writeJSON(w, status, toScreenDTO(st))
}

// ---- client API tokens (client dashboard) ----

type apiTokenDTO struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

func toAPITokenDTO(t store.APIToken) apiTokenDTO {
	dto := apiTokenDTO{ID: t.ID, Name: t.Name, CreatedAt: t.CreatedAt}
	if t.LastUsedAt.Valid {
		dto.LastUsedAt = &t.LastUsedAt.Time
	}
	return dto
}

func (s *Server) listAPITokens(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListAPITokens(r.Context(), clientID(r))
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

// createAPIToken makes a new token. The token value is in this response only; it is not stored.
func (s *Server) createAPIToken(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(in.Name); n < 1 || n > 100 {
		writeError(w, http.StatusUnprocessableEntity, "Give the token a name (up to 100 characters).")
		return
	}
	token, err := randomHex(32)
	if err != nil {
		s.fail(w, err)
		return
	}
	t, err := s.store.CreateAPIToken(r.Context(), clientID(r), in.Name, token)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": t.ID, "name": t.Name, "token": token, "created_at": t.CreatedAt})
}

func (s *Server) deleteAPIToken(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := s.store.DeleteAPIToken(r.Context(), clientID(r), id)
	if s.lookupFailed(w, err, "Token not found.") {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- content API (client API token) ----

type contentDTO struct {
	ID              int64     `json:"id"`
	GroupID         int64     `json:"group_id"`
	SectionID       int64     `json:"section_id"` // 0 when the promo is in no section
	Kind            string    `json:"kind"`       // "promo" or "banner"
	Name            string    `json:"name"`       // a promo's product name, or a banner's label
	PromoTitle      string    `json:"promo_title"`
	Caption         string    `json:"caption"` // banner only
	Price           float64   `json:"price"`
	OldPrice        float64   `json:"old_price"`
	Currency        string    `json:"currency"`
	PromoStart      *string   `json:"promo_start"`
	PromoEnd        *string   `json:"promo_end"`
	ShowTime        bool      `json:"show_time"`
	TimeZone        string    `json:"time_zone"`
	DiscountPercent float64   `json:"discount_percent"`
	BannerFormat    string    `json:"banner_format"`     // banner only: full, half or strip
	BannerPosition  string    `json:"banner_position"`   // banner only: top, bottom, left, right or center
	ShowDays        string    `json:"show_days"`         // "all", or days from mon, tue, wed, thu, fri, sat, sun
	ShowFrom        string    `json:"show_from"`         // HH:MM in the client's zone
	ShowUntil       string    `json:"show_until"`        // HH:MM in the client's zone; 24:00 is the end of the day
	Picture         string    `json:"picture,omitempty"` // only in a screen's promo list: the picture path on that screen's address, or YouTube's still picture when only a YouTube link is saved
	HasPicture      bool      `json:"has_picture"`       // a picture or video is saved; a banner may have none
	Video           bool      `json:"video"`             // the picture is a video (MP4 or WebM), not an image
	YouTubeID       string    `json:"youtube_id"`        // the video ID of the YouTube link, "" for none; it plays in place of the picture
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func toContentDTO(c store.Content) contentDTO {
	return contentDTO{
		ID: c.ID, GroupID: c.GroupID, SectionID: c.SectionID, Kind: c.Kind, Name: c.Name, PromoTitle: c.PromoTitle, Caption: c.Caption,
		Price: c.Price, OldPrice: c.OldPrice, Currency: c.Currency,
		PromoStart: dateTimeText(c.PromoStart), PromoEnd: dateTimeText(c.PromoEnd), ShowTime: c.ShowTime, TimeZone: c.TimeZone,
		DiscountPercent: c.DiscountPercent, BannerFormat: c.BannerFormat, BannerPosition: c.BannerPosition,
		ShowDays: daysText(c.ShowDays), ShowFrom: clockText(c.ShowFrom), ShowUntil: clockText(c.ShowUntil),
		HasPicture: c.PictureKey != "",
		Video:      c.PictureIsVideo,
		YouTubeID:  c.YouTubeID,
		CreatedAt:  c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

// toPromoDTOs gives a screen its group's promos. Each picture path is on the screen's own address.
func toPromoDTOs(list []store.Content, screenKey string) []contentDTO {
	out := make([]contentDTO, 0, len(list))
	for _, c := range list {
		dto := toContentDTO(c)
		// the time in the address changes with each save, so a new picture is fetched and not the old one from the cache
		if c.PictureKey == "" && c.YouTubeID != "" {
			dto.Picture = "https://i.ytimg.com/vi/" + c.YouTubeID + "/hqdefault.jpg" // YouTube's own still, for when the video cannot play
		} else if c.Kind == "promo" || c.PictureKey != "" {
			dto.Picture = "/screen/" + screenKey + "/picture/" + strconv.FormatInt(c.ID, 10) + "?v=" + strconv.FormatInt(c.UpdatedAt.Unix(), 10)
		}
		out = append(out, dto)
	}
	return out
}

// toContentDTOs makes the list for JSON: an empty list is [], not null.
func toContentDTOs(list []store.Content) []contentDTO {
	out := make([]contentDTO, 0, len(list))
	for _, c := range list {
		out = append(out, toContentDTO(c))
	}
	return out
}

// dateTimeText writes a date and time as YYYY-MM-DDTHH:MM, or null when it is not set.
func dateTimeText(d sql.NullTime) *string {
	if !d.Valid {
		return nil
	}
	text := d.Time.Format("2006-01-02T15:04")
	return &text
}

// ownGroup finds a group of the request's client by the {id} path value. Another client's group is "Not found".
func (s *Server) ownGroup(w http.ResponseWriter, r *http.Request) (store.Group, bool) {
	g, err := s.store.GetGroup(r.Context(), clientID(r), idFrom(r))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Not found")
		return g, false
	}
	if err != nil {
		s.fail(w, err)
		return g, false
	}
	return g, true
}

// idFrom reads the {id} path value. A value that is not a number gives 0, which no row has, so it is "Not found".
func idFrom(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

// listGroupContents returns a group's contents, oldest first. The dashboard and the API both use it.
func (s *Server) listGroupContents(w http.ResponseWriter, r *http.Request) {
	g, ok := s.ownGroup(w, r)
	if !ok {
		return
	}
	list, err := s.store.ListContents(r.Context(), g.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toContentDTOs(list))
}

// createContent adds a promo slide to a group, from the dashboard or the API. It needs a picture or a YouTube link (see nothingToShow).
func (s *Server) createContent(w http.ResponseWriter, r *http.Request) {
	g, ok := s.ownGroup(w, r)
	if !ok {
		return
	}
	if !readUpload(w, r, maxVideo) {
		return
	}
	c := store.Content{GroupID: g.ID, Currency: "IDR"}
	if msg := readContentForm(&c, r.MultipartForm.Value, true); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if !s.sectionFits(w, r, g.ID, c.SectionID) {
		return
	}
	videoLimit, err := s.contentVideoLimit(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	data, ctype, msg := readMedia(r, videoLimit)
	if msg == "" && data == nil {
		msg = nothingToShow(c)
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if _, err := s.saveContent(r.Context(), &c, clientID(r), ctype, data); err != nil {
		s.pictureError(w, err)
		return
	}
	s.reloadContent(w, r, c.ID, http.StatusCreated)
}

// updateContent changes the fields that are sent. A picture that is sent replaces the saved one.
func (s *Server) updateContent(w http.ResponseWriter, r *http.Request) {
	c, err := s.store.GetContent(r.Context(), clientID(r), idFrom(r))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Not found")
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	if !readUpload(w, r, maxVideo) {
		return
	}
	if msg := readContentForm(&c, r.MultipartForm.Value, false); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if !s.sectionFits(w, r, c.GroupID, c.SectionID) {
		return
	}
	videoLimit, err := s.contentVideoLimit(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	data, ctype, msg := readMedia(r, videoLimit)
	// a banner may go back to text only; a promo keeps its picture
	removePicture := data == nil && c.Kind == "banner" && r.FormValue("remove_picture") == "true"
	if removePicture {
		c.PictureKey = ""
	}
	if msg == "" && data == nil {
		msg = nothingToShow(c)
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if removePicture {
		// nothing to upload: the empty picture clears the saved one
		oldKey, err := s.store.SaveContent(r.Context(), &c, &store.Picture{})
		if err != nil {
			s.pictureError(w, err)
			return
		}
		s.dropPicture(r.Context(), oldKey)
		s.reloadContent(w, r, c.ID, http.StatusOK)
		return
	}
	oldKey, err := s.saveContent(r.Context(), &c, clientID(r), ctype, data)
	if err != nil {
		s.pictureError(w, err)
		return
	}
	// the old object goes only if no content uses it any more; a text-only update keeps its key in use
	s.dropPicture(r.Context(), oldKey)
	s.reloadContent(w, r, c.ID, http.StatusOK)
}

func (s *Server) deleteContent(w http.ResponseWriter, r *http.Request) {
	key, err := s.store.DeleteContent(r.Context(), clientID(r), idFrom(r))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Not found")
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	s.dropPicture(r.Context(), key)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) reloadContent(w http.ResponseWriter, r *http.Request, id int64, status int) {
	c, err := s.store.GetContent(r.Context(), clientID(r), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Not found")
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, status, toContentDTO(c))
}

// readUpload reads a multipart form. The body limit leaves room for the text fields around a picture of 5 MB.
// readUpload reads a multipart form whose body may be up to limit bytes (plus the form's own fields).
func readUpload(w http.ResponseWriter, r *http.Request, limit int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit+1<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		msg := "The form could not be read. Send multipart form data with a picture of 5 MB or less."
		if limit > maxPicture {
			msg = fmt.Sprintf("The form could not be read. Send multipart form data with a picture of 5 MB or less, or a promo video of %d MB or less.", maxVideo>>20)
		}
		writeError(w, http.StatusBadRequest, msg)
		return false
	}
	return true
}

// readPicture reads the picture of a group logo: a JPEG, PNG or WebP image of 5 MB or less.
func readPicture(r *http.Request) ([]byte, string, string) {
	return readMedia(r, 0)
}

// readMedia reads the picture file of an upload. Its data is nil when no file was sent. It returns the real type,
// sniffed from the bytes (the sent type is not trusted), and a message for the first problem, or "".
// An image is JPEG, PNG or WebP, 5 MB or less. With videoLimit above 0 a video is accepted too: MP4 or WebM, up to videoLimit bytes.
func readMedia(r *http.Request, videoLimit int64) ([]byte, string, string) {
	f, _, err := r.FormFile("picture")
	if errors.Is(err, http.ErrMissingFile) {
		return nil, "", ""
	}
	if err != nil {
		return nil, "", "picture could not be read."
	}
	defer f.Close()
	limit := int64(maxPicture)
	if videoLimit > limit {
		limit = videoLimit
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, "", "picture could not be read."
	}
	ctype := http.DetectContentType(data)
	if videoLimit > 0 && videoTypes[ctype] != "" {
		if int64(len(data)) > videoLimit {
			return nil, "", fmt.Sprintf("video must be %d MB or less.", videoLimit>>20)
		}
		return data, ctype, ""
	}
	if len(data) > maxPicture {
		return nil, "", "picture must be 5 MB or less."
	}
	if pictureTypes[ctype] == "" {
		if videoLimit > 0 {
			return nil, "", "picture must be a JPEG, PNG or WebP image, or an MP4 or WebM video."
		}
		return nil, "", "picture must be a JPEG, PNG or WebP image."
	}
	return data, ctype, ""
}

// nothingToShow refuses a promo with no picture, video or YouTube link, and a banner that has no label either.
func nothingToShow(c store.Content) string {
	if c.Kind == "promo" && c.PictureKey == "" && c.YouTubeID == "" {
		return "picture is required. Send the file in the picture field, or a YouTube link in youtube_url."
	}
	if c.Kind == "banner" && c.Name == "" && c.PictureKey == "" && c.YouTubeID == "" {
		return "A banner needs a label, a picture, a video or a YouTube link."
	}
	return ""
}

// contentVideoLimit is the largest video a slide may hold, in bytes: the video cap the developer set, never more than maxVideo.
func (s *Server) contentVideoLimit(ctx context.Context) (int64, error) {
	_, videoMB, err := s.store.GetStorageAllowance(ctx)
	if err != nil {
		return 0, err
	}
	limit := int64(videoMB) << 20
	if limit > maxVideo {
		limit = maxVideo
	}
	return limit, nil
}

// readContentForm applies the text fields of a content form to c. On create every field is read, and a missing
// price is an error. On update only the fields that were sent change. It returns a message for the first problem, or "".
func readContentForm(c *store.Content, form url.Values, create bool) string {
	sent := func(key string) (string, bool) {
		vs := form[key]
		if len(vs) == 0 {
			return "", false
		}
		return strings.TrimSpace(vs[0]), true
	}
	// the kind is set once, on create: a promo stays a promo and a banner stays a banner
	if create {
		c.Kind = "promo"
		if v, ok := sent("kind"); ok && v != "" {
			c.Kind = v
		}
		if c.Kind != "promo" && c.Kind != "banner" {
			return "kind must be promo or banner."
		}
	}
	if v, ok := sent("name"); ok {
		c.Name = v
	}
	// a banner with a picture or a video may go without a label (see nothingToShow)
	if n := utf8.RuneCountInString(c.Name); (n < 1 && c.Kind != "banner") || n > 100 {
		return "name must be 1 to 100 characters."
	}
	if v, ok := sent("promo_title"); ok {
		c.PromoTitle = v
	}
	if utf8.RuneCountInString(c.PromoTitle) > 200 {
		return "promo_title must be up to 200 characters."
	}
	if v, ok := sent("caption"); ok {
		c.Caption = v
	}
	if utf8.RuneCountInString(c.Caption) > 200 {
		return "caption must be up to 200 characters."
	}
	if c.Kind == "banner" {
		if v, ok := sent("banner_format"); ok || create {
			if v == "" {
				v = "half"
			}
			if !slices.Contains(bannerFormats, v) {
				return "banner_format must be full, half or strip."
			}
			c.BannerFormat = v
		}
		if v, ok := sent("banner_position"); ok || create {
			if v == "" {
				v = "top"
			}
			if !slices.Contains(bannerPositions, v) {
				return "banner_position must be top, bottom, left, right or center."
			}
			c.BannerPosition = v
		}
	}
	// a banner has no price, so it is not asked for one on create
	if v, ok := sent("price"); ok || (create && c.Kind == "promo") {
		p, good := amount(v, 999999999.99)
		if !good {
			return "price must be a number from 0 to 999999999.99."
		}
		c.Price = p
	}
	if v, ok := sent("old_price"); ok {
		p, good := amount(zeroIfEmpty(v), 999999999.99)
		if !good {
			return "old_price must be a number from 0 to 999999999.99."
		}
		c.OldPrice = p
	}
	if v, ok := sent("currency"); ok {
		if v == "" {
			v = "IDR"
		}
		if !currencyCode.MatchString(v) {
			return "currency must be 3 capital letters, for example IDR."
		}
		c.Currency = v
	}
	if v, ok := sent("promo_start"); ok {
		d, good := dateTime(v)
		if !good {
			return "promo_start must be a date and time like 2026-12-31T10:00, or a date like 2026-12-31."
		}
		c.PromoStart = d
	}
	if v, ok := sent("promo_end"); ok {
		d, good := dateTime(v)
		if !good {
			return "promo_end must be a date and time like 2026-12-31T18:00, or a date like 2026-12-31."
		}
		c.PromoEnd = d
	}
	if c.PromoStart.Valid && c.PromoEnd.Valid && !store.EndsAt(c.PromoEnd).Time.After(c.PromoStart.Time) {
		return "promo_end must be after promo_start."
	}
	if v, ok := sent("section_id"); ok || create {
		n, err := strconv.ParseInt(zeroIfEmpty(v), 10, 64)
		if err != nil || n < 0 {
			return "section_id must be a section number, or 0 for no section."
		}
		c.SectionID = n
	}
	if v, ok := sent("discount_percent"); ok {
		p, good := amount(zeroIfEmpty(v), 100)
		if !good {
			return "discount_percent must be a number from 0 to 100."
		}
		c.DiscountPercent = p
	}
	// a YouTube link plays in place of the picture. The link is checked and only its video ID is kept.
	if v, ok := sent("youtube_url"); ok {
		id, msg := youtubeID(v)
		if msg != "" {
			return msg
		}
		c.YouTubeID = id
	}
	if v, ok := sent("show_time"); ok {
		switch v {
		case "true", "1":
			c.ShowTime = true
		case "false", "0", "":
			c.ShowTime = false
		default:
			return "show_time must be true or false."
		}
	}
	if v, ok := sent("time_zone"); ok || create {
		if v == "" {
			v = "Asia/Jakarta"
		}
		if !slices.Contains(timeZones, v) {
			return "time_zone must be Asia/Jakarta, Asia/Makassar or Asia/Jayapura."
		}
		c.TimeZone = v
	}
	// the schedule: the content shows on these days and between these times, in the client's zone (see store.ShowsAt)
	if create {
		c.ShowDays, c.ShowUntil = store.AllDays, store.DayMinutes
	}
	if v, ok := sent("show_days"); ok {
		mask, good := daysFrom(v)
		if !good {
			return "show_days must be all, or days from mon, tue, wed, thu, fri, sat and sun."
		}
		c.ShowDays = mask
	}
	if v, ok := sent("show_from"); ok {
		m, good := clockMinutes(v, false)
		if !good {
			return "show_from must be a time like 09:00."
		}
		c.ShowFrom = m
	}
	if v, ok := sent("show_until"); ok {
		m, good := clockMinutes(v, true)
		if !good {
			return "show_until must be a time like 17:00 or 24:00."
		}
		c.ShowUntil = m
	}
	if c.ShowFrom == c.ShowUntil { // an end before the start is on the next day
		return "show_until must not be the same as show_from."
	}
	return ""
}

// The choices for a banner's size and position, and for the time zone of a promo's dates.
var (
	bannerFormats   = []string{"full", "half", "strip"}
	bannerPositions = []string{"top", "bottom", "left", "right", "center"}
	timeZones       = []string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"}
)

// amount reads a plain number from 0 up to limit. NaN and infinity fail the check.
func amount(v string, limit float64) (float64, bool) {
	n, err := strconv.ParseFloat(v, 64)
	return n, err == nil && n >= 0 && n <= limit
}

func zeroIfEmpty(v string) string {
	if v == "" {
		return "0"
	}
	return v
}

// dateTime reads YYYY-MM-DDTHH:MM (or with seconds), or a plain YYYY-MM-DD date, which means midnight.
// Empty text means no date. The time is kept as written (no time zone), like the admin form shows it.
func dateTime(v string) (sql.NullTime, bool) {
	if v == "" {
		return sql.NullTime{}, true
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, v); err == nil {
			return sql.NullTime{Time: t, Valid: true}, true
		}
	}
	return sql.NullTime{}, false
}

// ---- screen API (no login, the key in the address is the only access) ----

func (s *Server) screenByKey(w http.ResponseWriter, r *http.Request) (store.Screen, bool) {
	st, err := s.store.GetScreenByKey(r.Context(), r.PathValue("key"))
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

// turnedOff answers a screen request for a client that is switched off. The screen shows its waiting message.
// turnedOff answers the player when the screen may not show: its client is off, or its paid month has run out.
func turnedOff(w http.ResponseWriter, st store.Screen) {
	noStore(w)
	msg := "This client is turned off."
	if st.ClientActive {
		msg = "This screen's paid month has ended. Add credit to the wallet to turn it back on."
	}
	writeError(w, http.StatusForbidden, msg)
}

func (s *Server) screenPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.screenByKey(w, r); !ok {
		return
	}
	noStore(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(s.player)
}

func (s *Server) screenConfig(w http.ResponseWriter, r *http.Request) {
	st, ok := s.screenByKey(w, r)
	if !ok {
		return
	}
	if !st.ClientActive || !st.Paid {
		turnedOff(w, st)
		return
	}
	if !s.tvAllowed(w, r, st) {
		return
	}
	s.markSeen(r, st)
	logo := ""
	if st.LogoKey != "" {
		// the key in the address changes when the logo does, so the screen sees a new logo and shows it
		logo = "/screen/" + st.Key + "/logo?v=" + url.QueryEscape(st.LogoKey)
	}
	noStore(w)
	// the QR code is a picture the screen shows as it is; "" when the group has none
	qr := ""
	if st.QREnabled {
		qr = qrImage(s.qrLink(r, st))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name": st.Name, "template": st.Template, "width": st.Width, "height": st.Height,
		"slide_seconds": st.SlideSeconds, "refresh_seconds": st.RefreshSeconds, "items_per_page": st.ItemsPerPage,
		"logo": logo, "news": newsLines(st.News), "accent": st.Color, "background": st.BackgroundColor, "footer_text": st.FooterTextColor, "logo_side": st.LogoSide, "split": sectionPicks(st.Template, st.SplitLeft, st.SplitRight, st.SplitThird),
		"qr": qr, "event": st.Event, "youtube_sound": st.YouTubeSound,
	})
}

// newsLines splits the footer news into its items: one per line, blank lines left out. Never nil, so JSON gets [].
func newsLines(text string) []string {
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// screenLogo sends the player to a short signed link to the group's logo. A group with no logo gives 404.
func (s *Server) screenLogo(w http.ResponseWriter, r *http.Request) {
	st, ok := s.screenByKey(w, r)
	if !ok {
		return
	}
	if !st.ClientActive || !st.Paid {
		turnedOff(w, st)
		return
	}
	if st.LogoKey == "" {
		writeError(w, http.StatusNotFound, "Not found.")
		return
	}
	s.redirectToPicture(w, r, st.LogoKey)
}

func (s *Server) screenPromos(w http.ResponseWriter, r *http.Request) {
	st, ok := s.screenByKey(w, r)
	if !ok {
		return
	}
	if !st.ClientActive || !st.Paid {
		turnedOff(w, st)
		return
	}
	if !s.tvAllowed(w, r, st) {
		return
	}
	s.markSeen(r, st)
	list, err := s.store.ListContents(r.Context(), st.GroupID)
	if err != nil {
		s.fail(w, err)
		return
	}
	zone, err := clientLocation(st.ClientTimeZone)
	if err != nil {
		s.fail(w, err)
		return
	}
	now := time.Now()
	// a look with sections shows its picked sections; other looks show the screen's one section, or all
	var kept []store.Content
	picks := sectionPicks(st.Template, st.SplitLeft, st.SplitRight, st.SplitThird)
	for _, c := range list {
		// to the minute, on the client's own clock: its first and last date and time, its days and its hours
		if !store.ShowsAt(c, zone, now) {
			continue
		}
		switch {
		case c.Kind == "banner": // banners sit over the slides on every screen of the group
			kept = append(kept, c)
		case sectionCount(st.Template) > 1:
			if slices.Contains(picks, c.SectionID) {
				kept = append(kept, c)
			}
		case st.ShownSectionID == 0 || c.SectionID == st.ShownSectionID:
			kept = append(kept, c)
		}
	}
	// the player reads again at the next start or end, so a slide does not wait for the refresh time
	wait := int(math.Ceil(store.NextChange(list, zone, now).Sub(now).Seconds()))
	noStore(w)
	writeJSON(w, http.StatusOK, map[string]any{"updated_at": time.Now().UTC(), "next_change_in": wait, "promos": toPromoDTOs(kept, st.Key)})
}

// screenPicture sends the player to a short signed link to the picture in the Space. The link is never cached.
func (s *Server) screenPicture(w http.ResponseWriter, r *http.Request) {
	st, ok := s.screenByKey(w, r)
	if !ok {
		return
	}
	if !st.ClientActive || !st.Paid {
		turnedOff(w, st)
		return
	}
	pic, err := s.store.ContentPicture(r.Context(), st.GroupID, idFrom(r))
	if errors.Is(err, store.ErrNotFound) || (err == nil && pic.Key == "") {
		writeError(w, http.StatusNotFound, "Not found.")
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	s.redirectToPicture(w, r, pic.Key)
}

// redirectToPicture sends the player to a short signed link to an object in the Space. The link is never cached.
func (s *Server) redirectToPicture(w http.ResponseWriter, r *http.Request, key string) {
	obj, err := s.objects(r.Context())
	if err != nil {
		// not set, or the saved key cannot be opened: no picture for now
		s.log.Error("picture storage unavailable", "error", err)
		writeError(w, http.StatusServiceUnavailable, storageNotSet)
		return
	}
	link, err := obj.SignedURL(r.Context(), key)
	if err != nil {
		s.log.Error("picture link failed", "key", key, "error", err)
		writeError(w, http.StatusServiceUnavailable, "The picture could not be loaded. Try again.")
		return
	}
	noStore(w)
	w.Header().Set("Location", link)
	w.WriteHeader(http.StatusFound)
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

// newKey makes a 32-character random screen key. Guessing it is not practical.
func newKey() (string, error) {
	return randomHex(16)
}

// randomHex makes n random bytes, written as hex text.
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
