// Package mail sends the emails the server needs, such as the link that confirms a new sign-up.
package mail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// Sender sends one plain-text email. The server holds a Sender; tests put in a fake.
type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

// SMTP sends mail through an SMTP server, always encrypted. Port 465 is encrypted from the first byte; any other port
// (normally 587) starts plain and must offer STARTTLS.
type SMTP struct {
	Host     string
	Port     int
	User     string // empty when the server needs no login
	Password string
	From     string

	tlsFirst bool           // tests only: treat the port like 465
	roots    *x509.CertPool // tests only: trust the test server; nil means the system's list
}

// Send sends one email. The connection must be encrypted before any login or message is sent.
func (m SMTP) Send(ctx context.Context, to, subject, body string) error {
	if !ValidAddress(to) {
		return errors.New("mail: bad recipient address")
	}
	dialer := net.Dialer{Timeout: 15 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(m.Host, strconv.Itoa(m.Port)))
	if err != nil {
		return err
	}
	// One deadline covers the whole conversation, so a stuck server cannot hold the request.
	conn.SetDeadline(time.Now().Add(30 * time.Second))
	conf := &tls.Config{ServerName: m.Host, MinVersion: tls.VersionTLS12, RootCAs: m.roots}
	tlsFirst := m.Port == 465 || m.tlsFirst
	if tlsFirst {
		conn = tls.Client(conn, conf)
	}
	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if !tlsFirst {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("mail: server does not offer STARTTLS")
		}
		if err := c.StartTLS(conf); err != nil {
			return err
		}
	}
	if m.User != "" {
		if err := c.Auth(smtp.PlainAuth("", m.User, m.Password, m.Host)); err != nil {
			return err
		}
	}
	if err := c.Mail(m.From); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(message(m.From, to, subject, body)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// Logger writes the mail to the log instead of sending it. It is for development only:
// the log then holds live confirm links, so never turn it on for the live server.
type Logger struct {
	Log *slog.Logger
}

// Send writes the email to the log.
func (l Logger) Send(_ context.Context, to, subject, body string) error {
	l.Log.Warn("mail not sent (dev log mode)", "to", to, "subject", subject, "body", body)
	return nil
}

// ValidAddress tells whether s is one plain email address, with no display name and no line breaks.
func ValidAddress(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && len(s) <= 190
}

// message builds the email text. Header values cannot carry line breaks, so a line break in a
// subject cannot add a header.
func message(from, to, subject, body string) []byte {
	subject = strings.NewReplacer("\r", " ", "\n", " ").Replace(subject)
	return []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
		from, to, subject, body))
}
