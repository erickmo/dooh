package server

import (
	"encoding/base64"
	"net/url"
	"strings"
	"unicode/utf8"

	qrcode "github.com/skip2/go-qrcode"
)

// qrLinkLimit is the most characters the QR code link can hold.
const qrLinkLimit = 500

// checkQR tidies the QR code link and returns a message for the first problem, or "". A group with its QR code on
// needs a link. A link that is typed must be a web address (http:// or https://).
func checkQR(on bool, link *string) string {
	*link = strings.TrimSpace(*link)
	if utf8.RuneCountInString(*link) > qrLinkLimit {
		return "The QR code link can be up to 500 characters."
	}
	if *link == "" {
		if on {
			return "Type the link for the QR code, or turn the QR code off."
		}
		return ""
	}
	u, err := url.Parse(*link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "The QR code link must start with http:// or https://."
	}
	return ""
}

// qrImage draws the link as a QR code and returns it as a PNG address the screen can show. "" when there is no link.
func qrImage(link string) string {
	if link == "" {
		return ""
	}
	png, err := qrcode.Encode(link, qrcode.Medium, 512)
	if err != nil {
		return "" // the link was checked when it was saved, so this does not happen; the screen then shows no code
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}
