package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAPIDocsArePublicAndHaveNoScripts: the guide opens without a sign-in, is HTML, names the content endpoint,
// and its policy blocks scripts and framing.
func TestAPIDocsArePublicAndHaveNoScripts(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodGet, "/docs/api", nil)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /docs/api = %d, want 200 with no sign-in", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("content type = %q, want text/html", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "/api/v1/stations/{station_id}/contents") {
		t.Fatal("guide does not name the content endpoint")
	}
	if strings.Contains(strings.ToLower(body), "<script") {
		t.Fatal("guide contains a script tag")
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("content security policy = %q, want default-src 'none' and frame-ancestors 'none'", csp)
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("X-Frame-Options is not DENY")
	}
}
