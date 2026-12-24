package server

import (
	"context"
	"fmt"
	"testing"
	"time"

	"promodisplay/internal/store"
)

// A screen's report is added to the group's month, only for the group's own slides and only when the numbers are possible.
// It wakes no screen, and the numbers stay after a slide is deleted.
func TestScreenReportsWhatItShowed(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Shown client", uniqEmail("shown"))
	sid, key := makeScreen(t, env.ts, tok, "Shown screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	add := func(gid int64, name string) int64 {
		code, out := upload(t, env.ts, "POST", fmt.Sprintf("/api/admin/groups/%d/contents", gid), tok, map[string]string{"name": name, "price": "1000"}, testPNG)
		if code != 201 {
			t.Fatalf("add %s: status %d, body %v", name, code, out)
		}
		return int64(out["id"].(float64))
	}
	coffee, tea := add(gid, "Coffee"), add(gid, "Tea")
	path := "/screen/" + key + "/shown"
	send := func(ago int, shown map[string]any) int {
		code, _ := call(t, env.ts, "POST", path, "", map[string]any{"ago": ago, "shown": shown})
		return code
	}
	id := func(n int64) string { return fmt.Sprint(n) }

	wake := env.srv.screens.subscribe()
	defer env.srv.screens.unsubscribe(wake)
	for range 2 {
		if code := send(0, map[string]any{id(coffee): []int{3, 30}, id(tea): []int{1, 10}, "999999999": []int{5, 50}}); code != 204 {
			t.Fatalf("report: status %d, want 204", code)
		}
	}
	select {
	case <-wake:
		t.Fatal("a report woke the screens")
	default:
	}
	for name, bad := range map[string]int{
		"more times than seconds": send(0, map[string]any{id(coffee): []int{50, 10}}),
		"below zero":              send(0, map[string]any{id(coffee): []int{-1, 10}}),
		"too long":                send(0, map[string]any{id(coffee): []int{1, 90000}}),
		"from the future":         send(-60, map[string]any{id(coffee): []int{1, 10}}),
		"too old":                 send(90*3600, map[string]any{id(coffee): []int{1, 10}}),
	} {
		if bad != 400 {
			t.Errorf("%s: status %d, want 400", name, bad)
		}
	}
	if code, _ := call(t, env.ts, "DELETE", "/api/admin/contents/"+id(coffee), tok, nil); code >= 300 {
		t.Fatalf("delete: status %d", code)
	}
	report := fmt.Sprintf("/api/admin/groups/%d/shown", gid)
	code, out := call(t, env.ts, "GET", report, tok, nil)
	contents, _ := out["contents"].([]any)
	screens, _ := out["screens"].([]any)
	if code != 200 || len(contents) != 2 || len(screens) != 1 || screens[0].(map[string]any)["times"] != float64(8) {
		t.Fatalf("month: status %d, body %v; want 2 contents and 8 times on one screen", code, out)
	}
	first := contents[0].(map[string]any)
	if first["name"] != "Coffee" || first["deleted"] != true || first["times"] != float64(6) || first["seconds"] != float64(60) || first["days"] != float64(1) {
		t.Fatalf("first content %v; want the deleted Coffee, 6 times, 60 seconds, 1 day", first)
	}
	if code, out := call(t, env.ts, "GET", report+"?month=2020-02", tok, nil); code != 200 || len(out["contents"].([]any)) != 0 || len(out["days"].([]any)) != 29 || out["since"] == nil {
		t.Fatalf("an empty month: status %d, body %v", code, out)
	}
	if code, _ := call(t, env.ts, "GET", report+"?month=x", tok, nil); code != 400 {
		t.Fatalf("a wrong month: status %d, want 400", code)
	}
	other, _ := clientToken(t, env, "Other client", uniqEmail("shown2"))
	for _, p := range []string{report, fmt.Sprintf("/api/admin/screens/%d/online", sid)} {
		if code, _ := call(t, env.ts, "GET", p, other, nil); code != 404 {
			t.Fatalf("%s for another client: status %d, want 404", p, code)
		}
	}
}

// Connections close together are one time; a silence starts a new one. A time that runs past midnight is cut at midnight
// on the client's clock, and the month counts only its own part.
func TestScreenOnlineTimes(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	tok, _ := clientToken(t, env, "Online client", uniqEmail("online"))
	sid, _ := makeScreen(t, env.ts, tok, "Online screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	jakarta := time.FixedZone("WIB", 7*3600)
	run := func(from, to time.Time) {
		for at := from; !at.After(to); at = at.Add(time.Minute) {
			if err := env.st.TouchScreen(ctx, sid, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	run(time.Date(2026, 11, 30, 23, 0, 0, 0, jakarta), time.Date(2026, 12, 1, 1, 30, 0, 0, jakarta))
	run(time.Date(2026, 12, 1, 8, 0, 0, 0, jakarta), time.Date(2026, 12, 1, 9, 0, 0, 0, jakarta))
	run(time.Date(2026, 12, 1, 9, 2, 0, 0, jakarta), time.Date(2026, 12, 1, 9, 30, 0, 0, jakarta)) // 2 minutes of silence is no gap
	got, err := env.st.ScreenOnline(ctx, sid, 3, jakarta, time.Date(2026, 12, 1, 12, 0, 0, 0, jakarta))
	if err != nil {
		t.Fatal(err)
	}
	want := []store.DayOnline{
		{Day: "2026-12-01", Minutes: 180, Spans: [][2]int{{0, 90}, {480, 570}}},
		{Day: "2026-11-30", Minutes: 60, Spans: [][2]int{{1380, 1440}}},
		{Day: "2026-11-29", Minutes: 0, Spans: [][2]int{}},
	}
	if fmt.Sprint(got.Days) != fmt.Sprint(want) || got.Since == nil {
		t.Fatalf("days %v, since %v; want %v", got.Days, got.Since, want)
	}
	month, err := env.st.GroupShown(ctx, gid, time.Date(2026, 12, 1, 0, 0, 0, 0, jakarta))
	if err != nil {
		t.Fatal(err)
	}
	if len(month.Screens) != 1 || month.Screens[0].Connected != 180*60 || month.Since != nil {
		t.Fatalf("month %+v; want 180 minutes connected in December", month)
	}
}
