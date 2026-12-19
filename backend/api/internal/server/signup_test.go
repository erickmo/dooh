package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestSignUpMakesAClientAndSignsIn(t *testing.T) {
	ts, _, _ := setup(t)
	email := uniqEmail("signup")
	code, out := call(t, ts, "POST", "/api/signup", "", map[string]string{"name": "Kopi Kita", "email": email, "password": "correct-horse"})
	tok, _ := out["token"].(string)
	if code != 201 || tok == "" || out["role"] != "client" {
		t.Fatalf("sign up: status %d, body %v; want 201 with a token for a client", code, out)
	}
	if code, _ := call(t, ts, "GET", "/api/admin/groups", tok, nil); code != 200 {
		t.Fatalf("new client's token on its own groups: status %d, want 200", code)
	}
	if code, out := call(t, ts, "POST", "/api/login", "", map[string]string{"email": email, "password": "correct-horse"}); code != 200 || out["role"] != "client" {
		t.Fatalf("sign in after sign up: status %d, body %v", code, out)
	}
}

func TestSignUpRefusesBadInputAndTakenEmails(t *testing.T) {
	ts, _, _ := setup(t)
	taken := uniqEmail("taken")
	if code, _ := call(t, ts, "POST", "/api/signup", "", map[string]string{"name": "Dua", "email": taken, "password": "correct-horse"}); code != 201 {
		t.Fatalf("first sign up: status %d, want 201", code)
	}
	cases := []struct {
		name string
		body map[string]string
		want int
	}{
		{"taken email", map[string]string{"name": "Dua", "email": taken, "password": "correct-horse"}, 409},
		{"short password", map[string]string{"name": "Tiga", "email": uniqEmail("short"), "password": "short"}, 422},
		{"bad email", map[string]string{"name": "Empat", "email": "not-an-email", "password": "correct-horse"}, 422},
		{"empty name", map[string]string{"name": "  ", "email": uniqEmail("noname"), "password": "correct-horse"}, 422},
	}
	for _, c := range cases {
		if code, out := call(t, ts, "POST", "/api/signup", "", c.body); code != c.want {
			t.Fatalf("%s: status %d, body %v; want %d", c.name, code, out, c.want)
		}
	}
}

func TestSignUpIsRefusedOnTheConsoleAddress(t *testing.T) {
	ts, _, _ := setup(t)
	b, _ := json.Marshal(map[string]string{"name": "Console", "email": uniqEmail("console"), "password": "correct-horse"})
	req, _ := http.NewRequest("POST", ts.URL+"/api/signup", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Host = "console.test"
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("sign up on console address: status %d, want 403", res.StatusCode)
	}
}

func TestSignUpTriesAreLimitedPerAddress(t *testing.T) {
	ts, _, _ := setup(t)
	for i := 0; i < 5; i++ {
		if code, _ := call(t, ts, "POST", "/api/signup", "", map[string]string{"name": "Bad", "email": "x", "password": "x"}); code != 422 {
			t.Fatalf("try %d: status %d, want 422", i+1, code)
		}
	}
	code, out := call(t, ts, "POST", "/api/signup", "", map[string]string{"name": "Valid", "email": uniqEmail("late"), "password": "correct-horse"})
	if code != 429 {
		t.Fatalf("sixth try with good data: status %d, body %v; want 429", code, out)
	}
}
