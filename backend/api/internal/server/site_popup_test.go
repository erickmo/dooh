package server

import "testing"

// The popup is on until the developer turns it off. The website sees the choice, and the free screens stay as they are.
func TestSitePopupIsTurnedOffAndOn(t *testing.T) {
	env, _ := signUpEnv(t)
	dev := consoleDeveloper(t, env)
	client, _ := clientToken(t, env, "Popup client", uniqEmail("popup"))
	check := func(want bool) {
		t.Helper()
		if code, out := call(t, env.ts, "GET", "/api/register/status", "", nil); code != 200 || out["popup"] != want || out["free_screens"] != float64(1) {
			t.Fatalf("website: status %d, %v; want popup %v and 1 free screen", code, out, want)
		}
		if code, out := call(t, env.ts, "GET", "/api/console/site-popup", dev, nil); code != 200 || out["on"] != want {
			t.Fatalf("console: status %d, %v; want %v", code, out, want)
		}
	}
	check(true)
	for _, on := range []bool{false, true} {
		if code, out := call(t, env.ts, "PUT", "/api/console/site-popup", dev, map[string]bool{"on": on}); code != 200 {
			t.Fatalf("save %v: status %d, %v", on, code, out)
		}
		check(on)
	}
	if code, _ := call(t, env.ts, "PUT", "/api/console/site-popup", dev, map[string]string{}); code != 422 {
		t.Fatalf("nothing sent: status %d, want 422", code)
	}
	if code, _ := call(t, env.ts, "PUT", "/api/console/site-popup", client, map[string]bool{"on": false}); code < 401 || code > 404 {
		t.Fatalf("a client: status %d, want refused", code)
	}
}
