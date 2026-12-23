package server

import (
	"net/url"
	"testing"

	"promodisplay/internal/store"
)

// TestYouTubeID: each accepted link form gives its 11-character ID, and anything else is refused.
func TestYouTubeID(t *testing.T) {
	good := map[string]string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ":      "dQw4w9WgXcQ",
		"https://youtube.com/watch?v=dQw4w9WgXcQ&t=42s":    "dQw4w9WgXcQ",
		"https://m.youtube.com/watch?v=dQw4w9WgXcQ&si=abc": "dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ?si=abc":              "dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ":       "dQw4w9WgXcQ",
		"https://www.youtube.com/embed/dQw4w9WgXcQ":        "dQw4w9WgXcQ",
		"https://www.youtube.com/live/dQw4w9WgXcQ":         "dQw4w9WgXcQ",
		"  https://youtu.be/-_012345678  ":                 "-_012345678",
		"":                                                 "",
	}
	for raw, want := range good {
		id, msg := youtubeID(raw)
		if msg != "" || id != want {
			t.Errorf("youtubeID(%q) = %q, %q; want %q, no message", raw, id, msg, want)
		}
	}
	bad := []string{
		"http://www.youtube.com/watch?v=dQw4w9WgXcQ",  // not https
		"https://www.youtube.com/watch?v=short",       // ID too short
		"https://www.youtube.com/watch?v=dQw4w9WgXc!", // bad character
		"https://www.youtube.com/watch",               // no ID
		"https://example.com/watch?v=dQw4w9WgXcQ",     // not YouTube
		"https://youtube.com.evil.net/watch?v=dQw4w9WgXcQ",
		"https://www.youtube.com/user/dQw4w9WgXcQ", // not a video path
		"dQw4w9WgXcQ", // bare ID is not a link
	}
	for _, raw := range bad {
		if id, msg := youtubeID(raw); msg == "" || id != "" {
			t.Errorf("youtubeID(%q) = %q, %q; want refused", raw, id, msg)
		}
	}
}

// TestReadContentFormYouTube: a promo and a banner keep only the video ID of the link, and a bad link gives a message.
func TestReadContentFormYouTube(t *testing.T) {
	form := func(link string) url.Values {
		return url.Values{"name": {"Latte"}, "price": {"65000"}, "youtube_url": {link}}
	}
	var c store.Content
	c.Kind = "promo"
	if msg := readContentForm(&c, form("https://youtu.be/dQw4w9WgXcQ"), true); msg != "" || c.YouTubeID != "dQw4w9WgXcQ" {
		t.Fatalf("promo: msg %q, YouTubeID %q; want no message and dQw4w9WgXcQ", msg, c.YouTubeID)
	}
	banner := store.Content{Kind: "banner"}
	bannerForm := form("https://youtu.be/dQw4w9WgXcQ")
	bannerForm.Set("kind", "banner")
	if msg := readContentForm(&banner, bannerForm, true); msg != "" || banner.YouTubeID != "dQw4w9WgXcQ" {
		t.Fatalf("banner: msg %q, YouTubeID %q; want no message and dQw4w9WgXcQ", msg, banner.YouTubeID)
	}
	bad := store.Content{Kind: "promo"}
	if msg := readContentForm(&bad, form("https://example.com/video"), true); msg == "" || bad.YouTubeID != "" {
		t.Fatalf("bad link: msg %q, YouTubeID %q; want a message and no ID", msg, bad.YouTubeID)
	}
}
