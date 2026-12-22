package server

import (
	"net/url"
	"regexp"
	"strings"
)

// youtubeIDText is a YouTube video ID: 11 letters, digits, "-" or "_". Only this part of a link is kept,
// because the screen puts it into the address of a video frame.
var youtubeIDText = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

const youtubeLinkMsg = "youtube_url must be a YouTube video link that starts with https://, for example https://www.youtube.com/watch?v=dQw4w9WgXcQ."

// youtubeID reads a YouTube video link and returns its video ID. An empty link gives "" and no message, which clears it.
// A link that is not a YouTube video gives a message for the answer.
func youtubeID(raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return "", youtubeLinkMsg
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	host = strings.TrimPrefix(host, "m.")
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	var id string
	switch {
	case host == "youtu.be" && len(parts) == 1:
		id = parts[0]
	case host == "youtube.com" && u.Path == "/watch":
		id = u.Query().Get("v")
	case host == "youtube.com" && len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "embed" || parts[0] == "live"):
		id = parts[1]
	}
	if !youtubeIDText.MatchString(id) {
		return "", youtubeLinkMsg
	}
	return id, ""
}
