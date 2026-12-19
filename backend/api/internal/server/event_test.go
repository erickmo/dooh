package server

import (
	"fmt"
	"strings"
	"testing"
)

// A group's special event is checked on save and reaches the screen's settings; a save that does not send it keeps it.
func TestGroupEventSavesAndReachesTheScreen(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Event client", uniqEmail("event"))
	sid, key := makeScreen(t, env.ts, tok, "Event screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	group := fmt.Sprintf("/api/admin/groups/%d", gid)

	if code, out := call(t, env.ts, "PUT", group, tok, map[string]any{"event": "pumpkins"}); code != 422 {
		t.Fatalf("unknown event: status %d, body %v; want 422", code, out)
	}
	if code, out := call(t, env.ts, "PUT", group, tok, map[string]any{"event": "christmas"}); code != 200 || out["event"] != "christmas" {
		t.Fatalf("christmas: status %d, body %v", code, out)
	}
	_, _, cfg := getRaw(t, env.ts, "/station/"+key+"/config")
	if !strings.Contains(string(cfg), `"event":"christmas"`) {
		t.Fatalf("config %s has no event", cfg)
	}
	if code, out := call(t, env.ts, "PUT", group, tok, map[string]any{"name": "Renamed group"}); code != 200 || out["event"] != "christmas" {
		t.Fatalf("a save without the event keeps it: status %d, body %v", code, out)
	}
}
