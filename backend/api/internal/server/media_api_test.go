package server

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"promodisplay/internal/auth"
)

// TestVideoPromoIsServedAsVideo: a promo can hold an MP4. Its screen gets the picture path with video set, and an image
// promo in the same group keeps video false.
func TestVideoPromoIsServedAsVideo(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("video")
	clientID, err := st.CreateClient(ctx, "Video client", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetScreenQuota(ctx, clientID, 5, 1); err != nil {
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

	code, out = upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api,
		map[string]string{"name": "Clip", "price": "15000"}, pad(mp4Head, 4096))
	if code != 201 {
		t.Fatalf("create video promo: status %d, body %v", code, out)
	}
	if out["video"] != true {
		t.Fatalf("video promo: video = %v, want true", out["video"])
	}
	videoID := int64(out["id"].(float64))

	code, out = upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api,
		map[string]string{"name": "Mug", "price": "20000"}, testPNG)
	if code != 201 {
		t.Fatalf("create image promo: status %d, body %v", code, out)
	}
	if out["video"] != false {
		t.Fatalf("image promo: video = %v, want false", out["video"])
	}

	_, promos := getRawJSON(t, ts, "/screen/"+key+"/promos")
	list, _ := promos["promos"].([]any)
	seen := map[string]bool{}
	for _, p := range list {
		m := p.(map[string]any)
		name := fmt.Sprint(m["name"])
		pic := fmt.Sprint(m["picture"])
		if name == "Clip" {
			if m["video"] != true || !strings.HasPrefix(pic, fmt.Sprintf("/screen/%s/picture/%d", key, videoID)) {
				t.Fatalf("screen gets Clip as %v; want video true with its picture path", m)
			}
		}
		if name == "Mug" && m["video"] != false {
			t.Fatalf("screen gets Mug as %v; want video false", m)
		}
		seen[name] = true
	}
	if !seen["Clip"] || !seen["Mug"] {
		t.Fatalf("screen promos %v; want both Clip and Mug", list)
	}
}
