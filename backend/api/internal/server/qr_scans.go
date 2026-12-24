package server

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"time"

	"promodisplay/internal/store"
)

// The QR code on a screen opens /q/<code> here. The scan is counted and the phone goes on to the group's own link.

// four full weeks, so every day of the week is in it the same number of times
const qrScanDays = 28

// qrCodeLetters has 32 letters and digits, without the ones that look alike (i, l, o, 0, 1 and so on).
const qrCodeLetters = "abcdefghjkmnpqrstuvwxyz234567892"

// newQRCode makes a random code of 8 letters and digits.
func newQRCode() string {
	b := make([]byte, 8)
	rand.Read(b) // never fails: the program stops when the system has no random numbers
	for i := range b {
		b[i] = qrCodeLetters[b[i]&31]
	}
	return string(b)
}

// qrLink is the link in the screen's QR code. It is on the public website's address, the shortest one, or else on the
// address the screen itself uses. When the code cannot be read or made, the QR code holds the group's own link: it then
// works, but its scans are not counted.
func (s *Server) qrLink(r *http.Request, st store.Screen) string {
	code := st.QRCode
	if code == "" {
		var err error
		if code, err = s.store.SetQRCode(r.Context(), st.ID, newQRCode()); err != nil || code == "" {
			s.log.Error("no QR code for the screen", "screen", st.ID, "error", err)
			return st.QRURL
		}
	}
	host, scheme := r.Host, "http"
	if s.siteHost != "" {
		host = s.siteHost
	}
	if r.TLS != nil || s.trustProxy || s.siteHost != "" { // behind the proxy every address is https
		scheme = "https"
	}
	return scheme + "://" + host + "/q/" + code
}

// openQR counts a scan and sends the phone on. A scan that cannot be counted still opens the link.
func (s *Server) openQR(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	t, err := s.store.QRTargetOf(r.Context(), r.PathValue("code"))
	if errors.Is(err, store.ErrNotFound) {
		http.Error(w, "Kode QR ini tidak berlaku lagi. / This QR code no longer works.", http.StatusNotFound)
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	if phone, person := phoneOf(r); person {
		if err := s.store.CountScan(r.Context(), t, phone, time.Now()); err != nil {
			s.log.Error("a QR scan was not counted", "screen", t.ScreenID, "error", err)
		}
	}
	w.Header().Set("X-Robots-Tag", "noindex")
	http.Redirect(w, r, t.URL, http.StatusFound) // not a permanent move: the client may change the link, and each scan must come here
}

// notPeople are words in the names of programs that open links by themselves, such as the link preview of a chat app.
var notPeople = []string{"bot", "crawl", "spider", "preview", "facebookexternalhit", "whatsapp/", "curl/", "wget/"}

// phoneOf tells the kind of phone, and whether a person opened the link. Nothing else about the visitor is read or kept.
func phoneOf(r *http.Request) (string, bool) {
	name := strings.ToLower(r.UserAgent())
	if r.Method != http.MethodGet || name == "" || strings.Contains(r.Header.Get("Sec-Purpose")+r.Header.Get("Purpose"), "prefetch") {
		return "", false
	}
	for _, w := range notPeople {
		if strings.Contains(name, w) {
			return "", false
		}
	}
	switch {
	case strings.Contains(name, "android"):
		return "android", true
	case strings.Contains(name, "iphone"), strings.Contains(name, "ipad"):
		return "iphone", true
	}
	return "other", true
}

// groupScans sends the QR scans of one group for the last 28 days.
func (s *Server) groupScans(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := s.store.GetGroup(r.Context(), clientID(r), id); s.lookupFailed(w, err, "Group not found.") {
		return
	}
	c, err := s.store.GetClient(r.Context(), clientID(r))
	if s.lookupFailed(w, err, "Client not found.") {
		return
	}
	zone, err := clientLocation(c.TimeZone)
	if err != nil {
		s.fail(w, err)
		return
	}
	scans, err := s.store.GroupScans(r.Context(), id, qrScanDays, zone, time.Now())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, scans)
}
