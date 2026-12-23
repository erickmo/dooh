package server

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"promodisplay/internal/auth"
	"promodisplay/internal/store"
)

// TestScheduledPromoShowsOnlyInItsTimes: a promo the schedule hides today does not reach the screen. A promo that
// shows all day and a promo whose window holds the current minute do reach it. Times are the client's zone (Jakarta).
func TestScheduledPromoShowsOnlyInItsTimes(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("schedule")
	_, err = st.CreateClient(ctx, "Schedule client", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)
	api := makeToken(t, ts, tok)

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
	key := out["screen_key"].(string)

	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(jakarta)
	today := (int(now.Weekday()) + 6) % 7 // 0 is Monday, as in the day list
	var otherDays []string
	for k, name := range []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"} {
		if k != today {
			otherDays = append(otherDays, name)
		}
	}
	minute := now.Hour()*60 + now.Minute()
	until := min(minute+10, store.DayMinutes) // a window that holds the current minute for the next ten minutes
	clock := func(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

	makePromo := func(name string, fields map[string]string) {
		t.Helper()
		fields["name"] = name
		fields["price"] = "1000"
		code, out := upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api, fields, testPNG)
		if code != 201 {
			t.Fatalf("create promo %q: status %d, body %v", name, code, out)
		}
	}
	makePromo("Always", map[string]string{})
	makePromo("Off today", map[string]string{"show_days": strings.Join(otherDays, ",")})
	makePromo("Now", map[string]string{"show_from": clock(minute), "show_until": clock(until)})

	// to the minute: one that started a minute ago, one that ended this minute, one that starts later
	day := func(m time.Time) string { return m.Format("2006-01-02T15:04") }
	makePromo("Just started", map[string]string{"promo_start": day(now.Add(-time.Minute))})
	makePromo("Just ended", map[string]string{"promo_start": "2026-01-01", "promo_end": endText(now)})
	makePromo("Later", map[string]string{"promo_start": day(now.Add(30 * time.Minute))})
	// a banner follows the same schedule
	if code, out := upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api,
		map[string]string{"kind": "banner", "name": "Banner off today", "show_days": strings.Join(otherDays, ",")}, nil); code != 201 {
		t.Fatalf("create banner: status %d, body %v", code, out)
	}
	if code, out := upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api,
		map[string]string{"name": "x", "price": "1", "promo_start": "2026-12-01T10:00", "promo_end": "2026-12-01T10:00"}, testPNG); code != 400 {
		t.Fatalf("an end equal to the start: status %d, body %v; want 400", code, out)
	}

	_, promos := getRawJSON(t, ts, "/screen/"+key+"/promos")
	list, _ := promos["promos"].([]any)
	var names []string
	for _, p := range list {
		names = append(names, fmt.Sprint(p.(map[string]any)["name"]))
	}
	if strings.Join(names, ",") != "Always,Now,Just started" {
		t.Fatalf("screen shows %v; want Always, Now and Just started", names)
	}
	// the wait for the next start or end is at most the 30 minutes until "Later" starts
	if wait, _ := promos["next_change_in"].(float64); wait <= 0 || wait > 30*60 {
		t.Fatalf("next_change_in = %v, want 1 to 1800", promos["next_change_in"])
	}
}

// endText is now as an end time. At 00:00 an end means the whole day, so the test then uses one minute before.
func endText(now time.Time) string {
	if now.Hour() == 0 && now.Minute() == 0 {
		now = now.Add(-time.Minute)
	}
	return now.Format("2006-01-02T15:04")
}
