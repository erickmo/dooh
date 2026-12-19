package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"promodisplay/internal/auth"
)

// screenBody is a screen to add in group gid.
func screenBody(name string, gid int64) map[string]any {
	return map[string]any{
		"name": name, "template": "classic", "width": 1920, "height": 1080, "group_id": gid,
		"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6,
	}
}

// signedUpClient signs up, confirms and signs in a new self-signed client. It returns the session token.
func signedUpClient(t *testing.T, env *testServer, mailer *fakeMail, email string) string {
	t.Helper()
	if code, _ := postAt(t, env.ts, "/api/register", "", signUp("Plan Store", email)); code != http.StatusAccepted {
		t.Fatalf("sign-up: status %d, want 202", code)
	}
	if code := confirm(t, env.ts, mailer.lastToken(t), "long-enough-1"); code != http.StatusOK {
		t.Fatalf("confirm: status %d, want 200", code)
	}
	code, out := call(t, env.ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "long-enough-1"})
	if code != http.StatusOK {
		t.Fatalf("sign-in: status %d, %v", code, out)
	}
	return out["token"].(string)
}

// A self-signed client gets one free screen. A second one is refused with the plan message.
func TestSelfSignedClientGetsOneFreeScreen(t *testing.T) {
	env, mailer := signUpEnv(t)
	// production default: new clients are billed. The test setup turns that off, so turn it back on here.
	if err := env.st.SetNewClientsBilled(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	tok := signedUpClient(t, env, mailer, uniqEmail("free"))
	id, key := makeScreen(t, env.ts, tok, "Front")
	// the free screen must count as paid, or the player hides it (billing made clients billed by default)
	st, err := env.st.GetScreenByKey(context.Background(), key)
	if err != nil || !st.Paid {
		t.Fatalf("free screen paid = %v, err = %v; want the free screen to show", st.Paid, err)
	}
	gid := groupOfScreen(t, env.ts, tok, id)
	code, out := call(t, env.ts, "POST", "/api/admin/screens", tok, screenBody("Back", gid))
	if code != http.StatusUnprocessableEntity || !strings.Contains(fmt.Sprint(out["error"]), "1 screen") {
		t.Fatalf("second screen: status %d %v, want 422 with the plan message", code, out)
	}
}

// The developer sets the free number. The client gets exactly that many, and zero is refused.
func TestFreeScreensSettingSetsTheLimit(t *testing.T) {
	env, mailer := signUpEnv(t)
	dev := consoleDeveloper(t, env)
	if code, _ := call(t, env.ts, "PUT", "/api/console/free-screens", dev, map[string]int{"free_screens": 0}); code != http.StatusUnprocessableEntity {
		t.Fatalf("free screens 0: status %d, want 422", code)
	}
	if code, out := call(t, env.ts, "PUT", "/api/console/free-screens", dev, map[string]int{"free_screens": 2}); code != http.StatusOK {
		t.Fatalf("save free screens: status %d, %v", code, out)
	}
	if code, out := call(t, env.ts, "GET", "/api/console/free-screens", dev, nil); code != http.StatusOK || out["free_screens"] != float64(2) {
		t.Fatalf("read free screens: status %d, %v", code, out)
	}
	tok := signedUpClient(t, env, mailer, uniqEmail("two"))
	id, _ := makeScreen(t, env.ts, tok, "A")
	gid := groupOfScreen(t, env.ts, tok, id)
	if code, out := call(t, env.ts, "POST", "/api/admin/screens", tok, screenBody("B", gid)); code != http.StatusCreated {
		t.Fatalf("second screen with limit 2: status %d, %v", code, out)
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/screens", tok, screenBody("C", gid)); code != http.StatusUnprocessableEntity {
		t.Fatalf("third screen with limit 2: status %d, %v, want 422", code, out)
	}
}

// Every client is capped, the developer's own too. The developer can raise a client's cap by hand.
func TestDeveloperClientIsCappedToo(t *testing.T) {
	env := newTestServer(t, true)
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("plain")
	ctx := context.Background()
	cid, err := env.st.CreateClient(ctx, "Plain Client", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, env.st, env.tk, email)
	id, _ := makeScreen(t, env.ts, tok, "One")
	gid := groupOfScreen(t, env.ts, tok, id)
	if code, out := call(t, env.ts, "POST", "/api/admin/screens", tok, screenBody("Two", gid)); code != http.StatusUnprocessableEntity {
		t.Fatalf("second screen: status %d, %v, want 422", code, out)
	}
	if err := env.st.SetScreenQuota(ctx, cid, 1, 1); err != nil {
		t.Fatal(err)
	}
	if code, out := call(t, env.ts, "POST", "/api/admin/screens", tok, screenBody("Two", gid)); code != http.StatusCreated {
		t.Fatalf("second screen after quota: status %d, %v, want 201", code, out)
	}
}
