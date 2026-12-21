package server

import (
	"strings"
	"testing"
)

// The developer saves, reads and clears the client dashboard address. Bad addresses are refused and nothing is saved.
func TestDashboardAddressSaveAndCheck(t *testing.T) {
	env := newTestServer(t, false)
	dev := developerToken(t, env, uniqEmail("dev"))

	code, out := call(t, env.ts, "GET", "/api/console/dashboard-address", dev, nil)
	if code != 200 || out["address"] != "" {
		t.Fatalf("GET before a save: status %d, body %v", code, out)
	}

	for _, addr := range []string{
		"tampilno-dashboard.vernon.id",
		"javascript:alert(1)",
		"ftp://tampilno-dashboard.vernon.id",
		"https://",
		"https://:443",
		"https://user:pass@tampilno-dashboard.vernon.id",
		"https://dooh dashboard.vernon.id",
		"https://" + strings.Repeat("a", 200) + ".example.com",
	} {
		if code, out := call(t, env.ts, "PUT", "/api/console/dashboard-address", dev, map[string]string{"address": addr}); code != 422 {
			t.Errorf("PUT %q: status %d, body %v; want 422", addr, code, out)
		}
	}
	code, out = call(t, env.ts, "GET", "/api/console/dashboard-address", dev, nil)
	if code != 200 || out["address"] != "" {
		t.Fatalf("refused saves stored an address: status %d, body %v", code, out)
	}

	// a valid address is trimmed, saved and read back
	code, out = call(t, env.ts, "PUT", "/api/console/dashboard-address", dev, map[string]string{"address": "  https://tampilno-dashboard.vernon.id  "})
	if code != 200 || out["address"] != "https://tampilno-dashboard.vernon.id" {
		t.Fatalf("save: status %d, body %v", code, out)
	}
	code, out = call(t, env.ts, "GET", "/api/console/dashboard-address", dev, nil)
	if code != 200 || out["address"] != "https://tampilno-dashboard.vernon.id" {
		t.Fatalf("GET after a save: status %d, body %v", code, out)
	}

	// an empty address clears it
	code, out = call(t, env.ts, "PUT", "/api/console/dashboard-address", dev, map[string]string{"address": ""})
	if code != 200 || out["address"] != "" {
		t.Fatalf("clear: status %d, body %v", code, out)
	}
	code, out = call(t, env.ts, "GET", "/api/console/dashboard-address", dev, nil)
	if code != 200 || out["address"] != "" {
		t.Fatalf("GET after a clear: status %d, body %v", code, out)
	}
}

// A client sign-in cannot read or change the developer's dashboard address.
func TestDashboardAddressClientCannotReach(t *testing.T) {
	env := newTestServer(t, false)
	tok, _ := clientToken(t, env, "Client A", uniqEmail("a"))
	if code, out := call(t, env.ts, "GET", "/api/console/dashboard-address", tok, nil); code != 403 {
		t.Errorf("client GET: status %d, body %v; want 403", code, out)
	}
	if code, out := call(t, env.ts, "PUT", "/api/console/dashboard-address", tok, map[string]string{"address": "https://x.example.com"}); code != 403 {
		t.Errorf("client PUT: status %d, body %v; want 403", code, out)
	}
}
