package server

import (
	_ "embed"
	"net/http"
)

// apiDocsPage is the public API guide. It holds no data and no secrets, so anyone can read it.
//
//go:embed api-docs.html
var apiDocsPage []byte

// apiDocs serves the API guide. The content security policy allows inline styles only: no scripts and no outside files.
func (s *Server) apiDocs(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "public, max-age=300")
	w.Write(apiDocsPage)
}
