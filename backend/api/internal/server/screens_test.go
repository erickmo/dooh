package server

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// TestOpenScreenHearsAboutASave: a screen that is open gets "changed" right after a save in its group, so it can show it at once.
func TestOpenScreenHearsAboutASave(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Live client", uniqEmail("live"))
	sid, key := makeScreen(t, env.ts, tok, "Live screen")
	gid := groupOfScreen(t, env.ts, tok, sid)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, env.ts.URL+"/station/"+key+"/events", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("events: status %d", res.StatusCode)
	}
	heard := make(chan struct{}, 1)
	go func() {
		sc := bufio.NewScanner(res.Body)
		for sc.Scan() {
			if sc.Text() == "event: changed" {
				heard <- struct{}{}
				return
			}
		}
	}()

	if code, out := call(t, env.ts, "PUT", fmt.Sprintf("/api/admin/groups/%d", gid), tok, map[string]any{"slide_seconds": 12}); code != http.StatusOK {
		t.Fatalf("save: status %d, body %v", code, out)
	}
	select {
	case <-heard:
	case <-time.After(3 * time.Second):
		t.Fatal("the open screen did not hear about the save")
	}
}
