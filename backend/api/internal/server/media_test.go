package server

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

// mediaRequest is a form with one file in the picture field, as the dashboard sends it.
func mediaRequest(t *testing.T, data []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("picture", "file")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

// mp4Head is the start of an MP4 file: the ftyp box with the mp42 brand.
var mp4Head = []byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'}

// webmHead is the start of a WebM file: the EBML header.
var webmHead = []byte{0x1A, 0x45, 0xDF, 0xA3, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x1F}

var pngHead = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n', 0, 0, 0, 0x0D, 'I', 'H', 'D', 'R'}

func pad(head []byte, n int) []byte {
	out := make([]byte, n)
	copy(out, head)
	return out
}

func TestReadMediaAcceptsVideoOnlyWhenAllowed(t *testing.T) {
	const cap = 1 << 20
	cases := []struct {
		name       string
		data       []byte
		videoLimit int64
		wantType   string
		wantMsg    string
	}{
		{"mp4 within the cap", pad(mp4Head, 4096), cap, "video/mp4", ""},
		{"webm within the cap", pad(webmHead, 4096), cap, "video/webm", ""},
		{"video over the cap", pad(mp4Head, cap+1), cap, "", "video must be 1 MB or less."},
		{"video refused for a logo", pad(mp4Head, 4096), 0, "", "picture must be a JPEG, PNG or WebP image."},
		{"video refused when the cap is zero, even if small", pad(webmHead, 64), 0, "", "picture must be a JPEG, PNG or WebP image."},
		{"png still allowed", pad(pngHead, 4096), cap, "image/png", ""},
		{"image over 5 MB refused", pad(pngHead, (5<<20)+1), cap, "", "picture must be 5 MB or less."},
		{"text refused with video allowed", []byte("just some text, not a picture"), cap, "", "picture must be a JPEG, PNG or WebP image, or an MP4 or WebM video."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, ctype, msg := readMedia(mediaRequest(t, tc.data), tc.videoLimit)
			if msg != tc.wantMsg {
				t.Fatalf("message %q, want %q", msg, tc.wantMsg)
			}
			if tc.wantMsg == "" && (ctype != tc.wantType || len(data) != len(tc.data)) {
				t.Fatalf("type %q with %d bytes, want %q with %d", ctype, len(data), tc.wantType, len(tc.data))
			}
		})
	}
}

func TestReadMediaNoFileIsNotAnError(t *testing.T) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err := mw.WriteField("name", "Kopi"); err != nil {
		t.Fatal(err)
	}
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	data, ctype, msg := readMedia(req, 1<<20)
	if data != nil || ctype != "" || msg != "" {
		t.Fatalf("no file: data %d bytes, type %q, message %q; want nothing", len(data), ctype, msg)
	}
}
