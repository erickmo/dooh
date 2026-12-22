package store

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// TestYouTubeFieldsSaveAndLoad: a promo's YouTube video ID and the group's sound switch are saved, read back,
// and reach the screen that shows the group. Clearing them saves too.
func TestYouTubeFieldsSaveAndLoad(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	clientID, err := s.CreateClient(ctx, "YouTube client", uniq("yt")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Lobby", Template: "classic", SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 4, YouTubeSound: true}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("%032d", time.Now().UnixNano())
	st := Screen{ClientID: clientID, Name: "screen", Template: "classic", Width: 1920, Height: 1080, GroupID: g.ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 4, Key: key}
	if err := s.SaveScreen(ctx, &st); err != nil {
		t.Fatal(err)
	}

	c := Content{GroupID: g.ID, Name: "Promo", Currency: "IDR", Price: 1000, YouTubeID: "dQw4w9WgXcQ"}
	if _, err := s.SaveContent(ctx, &c, &Picture{Type: "image/png", Key: uniq("yt") + ".png"}); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetContent(ctx, clientID, c.ID)
	if err != nil || got.YouTubeID != "dQw4w9WgXcQ" {
		t.Fatalf("GetContent YouTubeID = %q, %v; want dQw4w9WgXcQ", got.YouTubeID, err)
	}
	gg, err := s.GetGroup(ctx, clientID, g.ID)
	if err != nil || !gg.YouTubeSound {
		t.Fatalf("GetGroup YouTubeSound = %v, %v; want true", gg.YouTubeSound, err)
	}
	sc, err := s.GetScreenByKey(ctx, key)
	if err != nil || !sc.YouTubeSound {
		t.Fatalf("GetScreenByKey YouTubeSound = %v, %v; want true", sc.YouTubeSound, err)
	}

	// an update with the ID cleared and the switch off saves both
	c.YouTubeID = ""
	if _, err := s.SaveContent(ctx, &c, nil); err != nil {
		t.Fatal(err)
	}
	g.YouTubeSound = false
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetContent(ctx, clientID, c.ID)
	gg, _ = s.GetGroup(ctx, clientID, g.ID)
	sc, _ = s.GetScreenByKey(ctx, key)
	if got.YouTubeID != "" || gg.YouTubeSound || sc.YouTubeSound {
		t.Fatalf("after clearing: YouTubeID %q, group sound %v, screen sound %v; want empty, false, false", got.YouTubeID, gg.YouTubeSound, sc.YouTubeSound)
	}
}
