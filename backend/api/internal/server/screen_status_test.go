package server

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"promodisplay/internal/auth"
	"promodisplay/internal/store"
)

func TestScreenConnectionRule(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	seen := func(ago time.Duration) sql.NullTime { return sql.NullTime{Time: now.Add(-ago), Valid: true} }
	cases := []struct {
		name string
		st   store.Screen
		want string
	}{
		{"client turned off", store.Screen{ClientActive: false, Paid: true, LastSeenAt: seen(0)}, "off"},
		{"paid month ran out", store.Screen{ClientActive: true, Paid: false, LastSeenAt: seen(0)}, "off"},
		{"no connection yet", store.Screen{ClientActive: true, Paid: true}, "never"},
		{"connected just now", store.Screen{ClientActive: true, Paid: true, LastSeenAt: seen(0)}, "online"},
		{"connected 3 minutes ago", store.Screen{ClientActive: true, Paid: true, LastSeenAt: seen(3 * time.Minute)}, "online"},
		{"connected 4 minutes ago", store.Screen{ClientActive: true, Paid: true, LastSeenAt: seen(4 * time.Minute)}, "offline"},
	}
	for _, tc := range cases {
		if got := screenConnection(tc.st, now); got != tc.want {
			t.Errorf("%s: screenConnection = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestScreenConnectionOnTheDashboard: a screen with no connection is "never"; a recent connection (its config read)
// makes it "online"; an old one makes it "offline". The dashboard list shows the same values.
func TestScreenConnectionOnTheDashboard(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("online")
	clientID, err := st.CreateClient(ctx, "Online client", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetScreenQuota(ctx, clientID, 5, 1); err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)

	code, out := call(t, ts, "POST", "/api/admin/groups", tok, map[string]any{"name": "Hall"})
	if code != 201 {
		t.Fatalf("create group: status %d, body %v", code, out)
	}
	gid := int64(out["id"].(float64))
	code, out = call(t, ts, "POST", "/api/admin/screens", tok, map[string]any{
		"name": "Entrance", "template": "classic", "width": 1920, "height": 1080, "group_id": gid,
		"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6})
	if code != 201 {
		t.Fatalf("create screen: status %d, body %v", code, out)
	}
	id := int64(out["id"].(float64))
	key := out["screen_key"].(string)

	connection := func() (string, any) {
		t.Helper()
		_, list := rawList(t, ts, "/api/admin/screens", tok)
		for _, s := range list {
			if int64(s["id"].(float64)) == id {
				return s["connection"].(string), s["last_seen_at"]
			}
		}
		t.Fatal("the screen is not in the dashboard list")
		return "", nil
	}

	if c, seen := connection(); c != "never" || seen != nil {
		t.Fatalf("new screen: connection %q, last seen %v; want never and null", c, seen)
	}
	// A preview opened from the dashboard is not a TV: its reads do not count as a connection.
	for _, path := range []string{"/config?preview=1", "/promos?preview=1"} {
		if code, _, _ := getRaw(t, ts, "/screen/"+key+path); code != 200 {
			t.Fatalf("preview read %s: status %d, want 200", path, code)
		}
	}
	if c, seen := connection(); c != "never" || seen != nil {
		t.Fatalf("after a preview: connection %q, last seen %v; want never and null", c, seen)
	}
	if err := st.TouchScreen(ctx, id, time.Now().Add(-10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if c, _ := connection(); c != "offline" {
		t.Fatalf("connection ten minutes old: %q, want offline", c)
	}
	if code, _, _ := getRaw(t, ts, "/screen/"+key+"/config"); code != 200 {
		t.Fatalf("screen config: status %d", code)
	}
	if c, seen := connection(); c != "online" || seen == nil {
		t.Fatalf("after the screen read its config: connection %q, last seen %v; want online with a time", c, seen)
	}
}
