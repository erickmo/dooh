package server

import (
	"fmt"
	"testing"
)

// A banner may have a picture or a video, with or without a label, and may go back to text only.
func TestBannerWithPicture(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Banner client", uniqEmail("bnmedia"))
	sid, key := makeScreen(t, env.ts, tok, "Banner screen")
	path := fmt.Sprintf("/api/admin/groups/%d/contents", groupOfScreen(t, env.ts, tok, sid))

	code, b := upload(t, env.ts, "POST", path, tok, map[string]string{"kind": "banner", "banner_format": "strip"}, testPNG)
	if code != 201 || b["has_picture"] != true || b["name"] != "" {
		t.Fatalf("banner with a picture and no label: status %d, %v", code, b)
	}
	onScreen := func() map[string]any {
		_, out := getRawJSON(t, env.ts, "/screen/"+key+"/promos")
		list, _ := out["promos"].([]any)
		if len(list) != 1 {
			t.Fatalf("screen promos: %v; want one banner", out)
		}
		return list[0].(map[string]any)
	}
	if p, _ := onScreen()["picture"].(string); p == "" {
		t.Fatal("the screen gets no picture for the banner")
	}
	one := fmt.Sprintf("/api/admin/contents/%d", int64(b["id"].(float64)))

	// taking out the picture would leave nothing to show
	if code, out := upload(t, env.ts, "PUT", one, tok, map[string]string{"remove_picture": "true"}, nil); code != 400 {
		t.Fatalf("remove the only thing it shows: status %d, %v; want 400", code, out)
	}
	if n := len(env.objs.objects); n != 1 {
		t.Fatalf("%d stored pictures after a refused change; want 1", n)
	}
	code, b = upload(t, env.ts, "PUT", one, tok, map[string]string{"remove_picture": "true", "name": "Open now"}, nil)
	if code != 200 || b["has_picture"] != false {
		t.Fatalf("back to text: status %d, %v", code, b)
	}
	if onScreen()["picture"] != nil {
		t.Error("the screen still gets the removed picture")
	}
	if n := len(env.objs.objects); n != 0 {
		t.Errorf("%d stored pictures after the removal; want 0", n)
	}
	// a YouTube link alone is enough
	code, b = upload(t, env.ts, "PUT", one, tok, map[string]string{"name": "", "youtube_url": "https://youtu.be/dQw4w9WgXcQ"}, nil)
	if code != 200 || b["youtube_id"] != "dQw4w9WgXcQ" {
		t.Errorf("a YouTube banner: status %d, %v", code, b)
	}
	// remove_picture does nothing to a promo: a promo always keeps its picture
	code, p := upload(t, env.ts, "POST", path, tok, map[string]string{"name": "Latte", "price": "1"}, testPNG)
	if code != 201 {
		t.Fatalf("promo: status %d, %v", code, p)
	}
	code, p = upload(t, env.ts, "PUT", fmt.Sprintf("/api/admin/contents/%d", int64(p["id"].(float64))), tok, map[string]string{"remove_picture": "true"}, nil)
	if code != 200 || p["has_picture"] != true {
		t.Errorf("remove_picture on a promo: status %d, %v; want the picture kept", code, p)
	}
	// a promo with only a YouTube link needs no file: the screen falls back to the video's own still picture
	code, y := upload(t, env.ts, "POST", path, tok, map[string]string{"name": "Tea", "price": "1", "youtube_url": "https://youtu.be/dQw4w9WgXcQ"}, nil)
	if code != 201 || y["has_picture"] != false {
		t.Fatalf("a YouTube promo: status %d, %v", code, y)
	}
	_, out := getRawJSON(t, env.ts, "/screen/"+key+"/promos")
	for _, item := range out["promos"].([]any) {
		if m := item.(map[string]any); m["name"] == "Tea" && m["picture"] != "https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg" {
			t.Errorf("the YouTube promo's fallback picture is %v", m["picture"])
		}
	}
	// taking the link out would leave it empty
	if code, out := upload(t, env.ts, "PUT", fmt.Sprintf("/api/admin/contents/%d", int64(y["id"].(float64))), tok, map[string]string{"youtube_url": ""}, nil); code != 400 {
		t.Errorf("a promo with nothing to show: status %d, %v; want 400", code, out)
	}
}
