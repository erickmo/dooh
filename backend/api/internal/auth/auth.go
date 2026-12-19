package auth

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Tokens are signed "<expiry unix time>:<user id>.<signature>" strings. No database needed to check the signature.
type Tokens struct {
	key []byte
	ttl time.Duration
	now func() time.Time
}

func NewTokens(secret string, ttl time.Duration) *Tokens {
	return &Tokens{key: []byte(secret), ttl: ttl, now: time.Now}
}

// Issue makes a signed token for one user. The token records when it was issued, so a password
// change can refuse every token issued before it.
func (t *Tokens) Issue(userID int64) (string, time.Time) {
	now := t.now()
	exp := now.Add(t.ttl)
	payload := strconv.FormatInt(exp.Unix(), 10) + ":" + strconv.FormatInt(userID, 10) + ":" + strconv.FormatInt(now.UnixMilli(), 10)
	return payload + "." + t.sign(payload), exp
}

// parse checks the signature and expiry of a token. It returns the user id and the issue time.
func (t *Tokens) parse(token string) (int64, time.Time, bool) {
	payload, sig, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(t.sign(payload))) {
		return 0, time.Time{}, false
	}
	parts := strings.Split(payload, ":")
	if len(parts) != 3 {
		return 0, time.Time{}, false
	}
	exp, err1 := strconv.ParseInt(parts[0], 10, 64)
	userID, err2 := strconv.ParseInt(parts[1], 10, 64)
	issuedMs, err3 := strconv.ParseInt(parts[2], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil || t.now().Unix() >= exp {
		return 0, time.Time{}, false
	}
	return userID, time.UnixMilli(issuedMs), true
}

// Check returns the user id from a valid, unexpired token.
func (t *Tokens) Check(token string) (int64, bool) {
	userID, _, ok := t.parse(token)
	return userID, ok
}

// IssuedAt returns when a valid, unexpired token was issued.
func (t *Tokens) IssuedAt(token string) (time.Time, bool) {
	_, issued, ok := t.parse(token)
	return issued, ok
}

func (t *Tokens) sign(payload string) string {
	m := hmac.New(sha256.New, t.key)
	m.Write([]byte("session|" + payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// pbkdf2Rounds is how slow a password check is. Higher is safer and slower.
const pbkdf2Rounds = 600000

// HashPassword returns a salted, scrambled form of the password. Store this, never the password.
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Rounds, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", pbkdf2Rounds, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

// CheckPassword tells whether the password matches a stored hash from HashPassword.
func CheckPassword(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	rounds, err := strconv.Atoi(parts[1])
	if err != nil || rounds < 1 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[2])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[3])
	if err1 != nil || err2 != nil {
		return false
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, rounds, len(want))
	return err == nil && subtle.ConstantTimeCompare(key, want) == 1
}

// Limiter blocks an address after too many failed logins inside a time window.
type Limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	fails  map[string][]time.Time
	now    func() time.Time
}

func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, fails: map[string][]time.Time{}, now: time.Now}
}

func (l *Limiter) Blocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(ip)) >= l.max
}

func (l *Limiter) Failed(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fails[ip] = append(l.recent(ip), l.now())
}

// Allow counts one attempt under key and reports whether it may go ahead. The check and the count
// happen under one lock, so parallel attempts cannot all get through.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	recent := l.recent(key)
	if len(recent) >= l.max {
		return false
	}
	l.fails[key] = append(recent, l.now())
	return true
}

func (l *Limiter) Reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, ip)
}

// recent drops old failures and returns the rest. Caller holds the lock.
func (l *Limiter) recent(ip string) []time.Time {
	cutoff := l.now().Add(-l.window)
	var keep []time.Time
	for _, t := range l.fails[ip] {
		if t.After(cutoff) {
			keep = append(keep, t)
		}
	}
	if len(keep) == 0 {
		delete(l.fails, ip)
	} else {
		l.fails[ip] = keep
	}
	return keep
}
