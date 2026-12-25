package server

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// screenHub wakes the open screens. Each screen has a channel with room for one wake-up. A wake-up that finds the
// channel full is skipped, because the screen already has one waiting: a burst of saves wakes each screen once.
// shortcut: the open screens are kept in this server's memory, so only one server process can run; upgrade to a shared message bus before running two.
// shortcut: every save wakes every open screen, not only the screens of the changed group; upgrade when many screens are open.
type screenHub struct {
	mu   sync.Mutex
	subs map[chan struct{}]struct{}
}

func (h *screenHub) subscribe() chan struct{} {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs == nil {
		h.subs = map[chan struct{}]struct{}{}
	}
	h.subs[ch] = struct{}{}
	return ch
}

func (h *screenHub) unsubscribe(ch chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subs, ch)
}

func (h *screenHub) notify() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// announce wakes the open screens after each save that worked: any request that is not a read and got an answer below 400.
// A screen's own report of what it showed changes nothing on the screens, so it wakes none.
func (s *Server) announce(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || strings.HasSuffix(r.URL.Path, "/shown") {
			next.ServeHTTP(w, r)
			return
		}
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if rec.status < http.StatusBadRequest {
			s.screens.notify()
		}
	})
}

// statusRecorder remembers the answer code that a handler wrote.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// screenEvents keeps one screen's connection open. After each save the server writes "changed", and the screen then
// reads its settings and promos again. A comment line every 25 seconds keeps proxies from closing the idle connection.
func (s *Server) screenEvents(w http.ResponseWriter, r *http.Request) {
	st, ok := s.screenByKey(w, r)
	if !ok {
		return
	}
	if !s.tvAllowed(w, r, st) {
		return
	}
	noStore(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	rc := http.NewResponseController(w)
	ch := s.screens.subscribe()
	defer s.screens.unsubscribe(ch)
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	// the open stream is the screen's connection: it is recorded now and at each ping, so the dashboard shows it online
	s.markSeen(r, st)
	if err := rc.Flush(); err != nil {
		return
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			fmt.Fprint(w, "event: changed\ndata: 1\n\n")
		case <-ping.C:
			// each ping keeps the screen for this TV; when another page has it now, this one is told and closed
			if reason, err := s.holdTV(r, st); err != nil {
				s.log.Error("could not check the TV of a screen", "screen", st.ID, "error", err)
			} else if reason != "" {
				fmt.Fprintf(w, "event: taken\ndata: %s\n\n", reason)
				rc.Flush()
				return
			}
			s.markSeen(r, st)
			fmt.Fprint(w, ": ping\n\n")
		}
		if err := rc.Flush(); err != nil {
			return
		}
	}
}
