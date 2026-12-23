package server

import (
	"net/http"
	"strings"
	"testing"
)

// The public website opens on its own address and under /site/. Other pages on that address go to the client dashboard.
func TestPublicSite(t *testing.T) {
	env := newTestServer(t, false)
	dev := developerToken(t, env, uniqEmail("dev"))
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(host, path string) (int, string, string) {
		t.Helper()
		req, err := http.NewRequest("GET", env.ts.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if host != "" {
			req.Host = host
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b := make([]byte, 4096)
		n, _ := res.Body.Read(b)
		return res.StatusCode, res.Header.Get("Location"), string(b[:n])
	}
	const mark = "Ganti promo di semua layar"

	for _, c := range []struct{ host, path string }{{"site.test", "/"}, {"www.Site.test:8080", "/"}, {"", "/site/"}} {
		if code, _, body := get(c.host, c.path); code != 200 || !strings.Contains(body, mark) {
			t.Errorf("%s%s: status %d, want the website", c.host, c.path, code)
		}
	}
	if code, _, body := get("site.test", "/site.css"); code != 200 || !strings.Contains(body, "public website") {
		t.Errorf("site.css: status %d", code)
	}
	if _, _, body := get("", "/"); strings.Contains(body, mark) {
		t.Error("the dashboard address shows the website")
	}
	if _, _, body := get("console.test", "/"); strings.Contains(body, mark) {
		t.Error("the console address shows the website")
	}

	// no dashboard address saved: nowhere to send the visitor
	if code, _, _ := get("site.test", "/register"); code != 404 {
		t.Errorf("/register without a dashboard address: status %d, want 404", code)
	}
	if code, out := call(t, env.ts, "PUT", "/api/console/dashboard-address", dev, map[string]string{"address": "https://app.example.com"}); code != 200 {
		t.Fatalf("save the address: %d %v", code, out)
	}
	if code, to, _ := get("site.test", "/register?ref=web"); code != 302 || to != "https://app.example.com/register?ref=web" {
		t.Errorf("/register: status %d to %q", code, to)
	}
	if _, to, _ := get("site.test", "//evil.example/x"); to != "" && strings.Contains(to, "//evil") && !strings.HasPrefix(to, "https://app.example.com/") {
		t.Errorf("a double slash leaves the dashboard: %q", to)
	}
}
