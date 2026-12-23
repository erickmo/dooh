package mail

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeServer is a small mail server. With tlsFirst it is encrypted from the first byte (port 465); otherwise it starts
// plain and offers STARTTLS (port 587). got returns every line the client sent after encryption began.
func fakeServer(t *testing.T, tlsFirst bool) (port int, roots *x509.CertPool, got func() string) {
	t.Helper()
	web := httptest.NewTLSServer(nil) // only for its certificate, which is good for 127.0.0.1
	conf := &tls.Config{Certificates: web.TLS.Certificates}
	roots = x509.NewCertPool()
	roots.AddCert(web.Certificate())
	web.Close()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	done := make(chan string, 1)
	go func() {
		var lines strings.Builder
		defer func() { done <- lines.String() }()
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { conn.Close() }()
		if tlsFirst {
			conn = tls.Server(conn, conf)
		}
		secure, body := tlsFirst, false
		in := bufio.NewReader(conn)
		say := func(s string) { conn.Write([]byte(s + "\r\n")) }
		say("220 fake ready")
		for {
			line, err := in.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			if secure {
				lines.WriteString(line + "\n")
			}
			switch {
			case body && line == ".":
				body = false
				say("250 ok")
			case body:
			case strings.HasPrefix(line, "EHLO") && secure:
				say("250-fake\r\n250 AUTH PLAIN")
			case strings.HasPrefix(line, "EHLO"):
				say("250-fake\r\n250 STARTTLS")
			case line == "STARTTLS":
				say("220 go")
				conn = tls.Server(conn, conf)
				in, secure = bufio.NewReader(conn), true
			case strings.HasPrefix(line, "AUTH"):
				say("235 ok")
			case line == "DATA":
				body = true
				say("354 go")
			case line == "QUIT":
				say("221 bye")
				return
			default:
				say("250 ok")
			}
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port, roots, func() string { return <-done }
}

func TestSendOnBothKindsOfPort(t *testing.T) {
	for name, tlsFirst := range map[string]bool{"encrypted from the start, like 465": true, "STARTTLS, like 587": false} {
		t.Run(name, func(t *testing.T) {
			port, roots, got := fakeServer(t, tlsFirst)
			m := SMTP{Host: "127.0.0.1", Port: port, User: "api_token", Password: "pw", From: "from@example.com", tlsFirst: tlsFirst, roots: roots}
			if err := m.Send(context.Background(), "to@example.com", "Hello", "Line one"); err != nil {
				t.Fatalf("send: %v", err)
			}
			all := got()
			for _, want := range []string{"AUTH PLAIN", "MAIL FROM:<from@example.com>", "RCPT TO:<to@example.com>", "Subject: Hello", "Line one"} {
				if !strings.Contains(all, want) {
					t.Errorf("the server did not get %q over the encrypted line; it got:\n%s", want, all)
				}
			}
		})
	}
}

func TestSendRefusesAnUntrustedServer(t *testing.T) {
	port, _, _ := fakeServer(t, true)
	m := SMTP{Host: "127.0.0.1", Port: port, From: "from@example.com", tlsFirst: true}
	if err := m.Send(context.Background(), "to@example.com", "Hello", "x"); err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("send to a server with an unknown certificate: %v, want a certificate error", err)
	}
}
