package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/descope/virtualwebauthn"

	"promodisplay/internal/auth"
	"promodisplay/internal/store"
)

// fingerDevice is a pretend phone: it holds one key and signs what a browser would sign on the given address.
type fingerDevice struct {
	t    *testing.T
	env  *testServer
	auth virtualwebauthn.Authenticator
	cred virtualwebauthn.Credential
	// synced is a key kept in the cloud (Apple, Google): it does not count its uses
	synced bool
}

func newFingerDevice(t *testing.T, env *testServer) *fingerDevice {
	return &fingerDevice{t: t, env: env, auth: virtualwebauthn.NewAuthenticator(), cred: virtualwebauthn.NewCredential(virtualwebauthn.KeyTypeEC2)}
}

// on sends a request as if the browser had opened https://host. The body is decoded into a map; a list goes in "list".
func (d *fingerDevice) on(host, method, path, token string, body any) (int, map[string]any) {
	d.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, d.env.ts.URL+path, bytes.NewReader(b))
	req.Host = host
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		d.t.Fatal(err)
	}
	defer res.Body.Close()
	var out any
	json.NewDecoder(res.Body).Decode(&out)
	if list, ok := out.([]any); ok {
		return res.StatusCode, map[string]any{"list": list}
	}
	m, _ := out.(map[string]any)
	return res.StatusCode, m
}

func party(host string) virtualwebauthn.RelyingParty {
	return virtualwebauthn.RelyingParty{ID: host, Name: "TAMPILNO", Origin: "https://" + host}
}

// add puts the device on the sign-in and returns the status of the last step that ran.
func (d *fingerDevice) add(host, base, token, password string) int {
	d.t.Helper()
	code, out := d.on(host, "POST", base+"/passkeys/start", token, map[string]string{"password": password})
	if code != 200 {
		return code
	}
	opts, _ := json.Marshal(map[string]any{"publicKey": out["options"]})
	parsed, err := virtualwebauthn.ParseAttestationOptions(string(opts))
	if err != nil {
		d.t.Fatal(err)
	}
	d.auth.Options.UserHandle = []byte(parsed.UserID)
	answer := virtualwebauthn.CreateAttestationResponse(party(host), d.auth, d.cred, *parsed)
	code, _ = d.on(host, "POST", base+"/passkeys/finish", token, map[string]any{"ticket": out["ticket"], "name": "Test phone", "credential": json.RawMessage(answer)})
	if code == 204 {
		d.auth.AddCredential(d.cred)
	}
	return code
}

// answer asks for a challenge on host and signs it for signedFor, the address the browser really had open.
func (d *fingerDevice) answer(host, signedFor string) map[string]any {
	d.t.Helper()
	code, out := d.on(host, "POST", "/api/passkey/login/start", "", nil)
	if code != 200 {
		d.t.Fatalf("login start: status %d", code)
	}
	opts, _ := json.Marshal(map[string]any{"publicKey": out["options"]})
	parsed, err := virtualwebauthn.ParseAssertionOptions(string(opts))
	if err != nil {
		d.t.Fatal(err)
	}
	if !d.synced {
		d.cred.Counter++
	}
	return map[string]any{"ticket": out["ticket"], "credential": json.RawMessage(virtualwebauthn.CreateAssertionResponse(party(signedFor), d.auth, d.cred, *parsed))}
}

func (d *fingerDevice) login(host string) (int, map[string]any) {
	d.t.Helper()
	return d.on(host, "POST", "/api/passkey/login/finish", "", d.answer(host, host))
}

func TestFingerprintSignIn(t *testing.T) {
	env := newTestServer(t, false)
	client, clientID := clientToken(t, env, "Finger client", uniqEmail("finger"))
	d := newFingerDevice(t, env)
	const host, base = "app.test", "/api/account"

	if code := d.add(host, base, "", "correct-horse"); code != 401 {
		t.Errorf("add without a sign-in: status %d, want 401", code)
	}
	if code := d.add(host, base, client, "wrong-one"); code != 422 {
		t.Errorf("add with a wrong password: status %d, want 422", code)
	}
	if code, _ := d.login(host); code != 401 {
		t.Errorf("a device that was never added: status %d, want 401", code)
	}
	if code := d.add(host, base, client, "correct-horse"); code != 204 {
		t.Fatalf("add: status %d, want 204", code)
	}
	code, out := d.login(host)
	token, _ := out["token"].(string)
	if code != 200 || token == "" || out["role"] != "client" || out["client_role"] != store.RoleOwner {
		t.Fatalf("sign in: status %d, body %v", code, out)
	}
	if code, _ := d.on(host, "GET", "/api/admin/time-zone", token, nil); code != 200 {
		t.Errorf("the new session: status %d, want 200", code)
	}
	if _, out := d.on(host, "GET", base+"/passkeys", token, nil); len(out["list"].([]any)) != 1 || out["list"].([]any)[0].(map[string]any)["last_used_at"] == nil {
		t.Errorf("the device list: %v", out)
	}

	// one answer works once
	again := d.answer(host, host)
	if code, _ := d.on(host, "POST", "/api/passkey/login/finish", "", again); code != 200 {
		t.Fatalf("second sign-in: status %d", code)
	}
	if code, _ := d.on(host, "POST", "/api/passkey/login/finish", "", again); code != 401 {
		t.Errorf("the same answer again: status %d, want 401", code)
	}
	// an answer the person gave on a copy of the site
	if code, _ := d.on(host, "POST", "/api/passkey/login/finish", "", d.answer(host, "evil.test")); code != 401 {
		t.Errorf("signed on another address: status %d, want 401", code)
	}
	// the ticket of "add" is not a sign-in ticket
	bad := d.answer(host, host)
	_, start := d.on(host, "POST", base+"/passkeys/start", token, map[string]string{"password": "correct-horse"})
	bad["ticket"] = start["ticket"]
	if code, _ := d.on(host, "POST", "/api/passkey/login/finish", "", bad); code != 401 {
		t.Errorf("a ticket for another purpose: status %d, want 401", code)
	}
	// a wrong finger or no check at all: the device says the person was not verified
	d.auth.Options.UserNotVerified = true
	if code, _ := d.login(host); code != 401 {
		t.Errorf("not verified by the device: status %d, want 401", code)
	}
	d.auth.Options.UserNotVerified = false

	// a client that is turned off stays out
	if err := env.st.UpdateClient(context.Background(), clientID, "Finger client", false); err != nil {
		t.Fatal(err)
	}
	if code, out := d.login(host); code != 403 || !strings.Contains(out["error"].(string), "turned off") {
		t.Errorf("a turned-off client: status %d, %v", code, out)
	}
}

// A synced key has no use counter, so only the server's own list of used challenges stops the same answer twice.
func TestSyncedFingerprintAnswerWorksOnce(t *testing.T) {
	env := newTestServer(t, false)
	client, _ := clientToken(t, env, "Synced client", uniqEmail("synced"))
	d := newFingerDevice(t, env)
	d.synced = true
	if code := d.add("app.test", "/api/account", client, "correct-horse"); code != 204 {
		t.Fatalf("add: status %d", code)
	}
	answer := d.answer("app.test", "app.test")
	for i, want := range []int{200, 401} {
		if code, _ := d.on("app.test", "POST", "/api/passkey/login/finish", "", answer); code != want {
			t.Errorf("try %d with the same answer: status %d, want %d", i+1, code, want)
		}
	}
}

func TestFingerprintRolesAndRemoval(t *testing.T) {
	env := newTestServer(t, false)
	ctx := context.Background()
	devEmail := uniqEmail("devfinger")
	dev := developerToken(t, env, devEmail)
	client, _ := clientToken(t, env, "Finger client", uniqEmail("finger"))
	d, other := newFingerDevice(t, env), newFingerDevice(t, env)

	if code := d.add("console.test", "/api/console/account", client, "correct-horse"); code != 403 {
		t.Errorf("a client on the console route: status %d, want 403", code)
	}
	if code := d.add("console.test", "/api/console/account", dev, "correct-horse"); code != 204 {
		t.Fatalf("developer adds a device: status %d", code)
	}
	if code, out := d.login("console.test"); code != 200 || out["role"] != "developer" {
		t.Errorf("developer signs in: status %d, %v", code, out)
	}
	if code, _ := d.login("app.test"); code != 401 {
		t.Errorf("the console device on the dashboard address: status %d, want 401", code)
	}
	if code := other.add("app.test", "/api/account", client, "correct-horse"); code != 204 {
		t.Fatalf("client adds a device: status %d", code)
	}

	// nobody removes a device of someone else
	_, out := other.on("app.test", "GET", "/api/account/passkeys", client, nil)
	id := jsonID(out["list"].([]any)[0])
	if code, _ := d.on("console.test", "DELETE", "/api/console/account/passkeys/"+id, dev, nil); code != 404 {
		t.Errorf("remove another person's device: status %d, want 404", code)
	}
	if code, _ := other.login("app.test"); code != 200 {
		t.Errorf("client signs in: status %d", code)
	}
	if code, _ := other.on("app.test", "DELETE", "/api/account/passkeys/"+id, client, nil); code != 204 {
		t.Errorf("remove own device: status %d, want 204", code)
	}
	if code, _ := other.login("app.test"); code != 401 {
		t.Errorf("a removed device: status %d, want 401", code)
	}

	// a new password removes the devices
	u, err := env.st.UserByEmail(ctx, devEmail)
	if err != nil {
		t.Fatal(err)
	}
	hash, _ := auth.HashPassword("new-password-1")
	if err := env.st.SetPassword(ctx, u.ID, hash); err != nil {
		t.Fatal(err)
	}
	if code, _ := d.login("console.test"); code != 401 {
		t.Errorf("a device after a password change: status %d, want 401", code)
	}
}

func jsonID(row any) string {
	b, _ := json.Marshal(row.(map[string]any)["id"])
	return string(b)
}
