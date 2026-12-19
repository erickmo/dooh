package auth

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func TestTokenValidAndExpires(t *testing.T) {
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	tk := NewTokens("a-secret-of-at-least-thirty-two-chars", 12*time.Hour)
	tk.now = func() time.Time { return now }

	token, _ := tk.Issue(7)
	if id, ok := tk.Check(token); !ok || id != 7 {
		t.Fatalf("fresh token: id %d, ok %v; want 7, true", id, ok)
	}
	tk.now = func() time.Time { return now.Add(13 * time.Hour) }
	if _, ok := tk.Check(token); ok {
		t.Fatal("token should expire after 12 hours")
	}
}

func TestTokenTamperedOrForeignFails(t *testing.T) {
	tk := NewTokens("a-secret-of-at-least-thirty-two-chars", time.Hour)
	other := NewTokens("another-secret-that-is-also-long-enough", time.Hour)
	token, _ := tk.Issue(7)

	if _, ok := other.Check(token); ok {
		t.Fatal("token signed with another secret must fail")
	}
	bad := strings.Replace(token, ".", ".x", 1)
	if _, ok := tk.Check(bad); ok {
		t.Fatal("changed signature must fail")
	}
	// Changing the user id in the payload must break the signature.
	forged := strings.Replace(token, ":7:", ":8:", 1)
	if _, ok := tk.Check(forged); ok {
		t.Fatal("changed user id must fail")
	}
	for _, junk := range []string{"", "nodot", "abc.def"} {
		if _, ok := tk.Check(junk); ok {
			t.Fatalf("%q must not be valid", junk)
		}
	}
}

func TestPasswordHashRoundTrip(t *testing.T) {
	h, err := HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h, "correct-horse") {
		t.Fatal("hash must not contain the password")
	}
	if !CheckPassword("correct-horse", h) {
		t.Fatal("same password should match")
	}
	if CheckPassword("wrong", h) {
		t.Fatal("different password should not match")
	}
	if CheckPassword("correct-horse", "not-a-hash") {
		t.Fatal("a broken stored value must never match")
	}
}

func TestLimiterBlocksAfterFailures(t *testing.T) {
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	l := NewLimiter(3, 10*time.Minute)
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if l.Blocked("1.2.3.4") {
			t.Fatalf("blocked too early after %d failures", i)
		}
		l.Failed("1.2.3.4")
	}
	if !l.Blocked("1.2.3.4") {
		t.Fatal("should block after 3 failures")
	}
	if l.Blocked("5.6.7.8") {
		t.Fatal("other address must not be blocked")
	}
	l.now = func() time.Time { return now.Add(11 * time.Minute) }
	if l.Blocked("1.2.3.4") {
		t.Fatal("block should end after the window")
	}
}

// Parallel attempts cannot get past the cap: exactly max are allowed.
func TestLimiterAllowCapsParallelAttempts(t *testing.T) {
	lim := NewLimiter(5, time.Hour)
	var mu sync.Mutex
	allowed := 0
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if lim.Allow("1.2.3.4") {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed != 5 {
		t.Fatalf("allowed %d attempts, want exactly 5", allowed)
	}
}

// A token records its issue time, and a token in the old two-part form is refused.
func TestTokenRecordsIssueTime(t *testing.T) {
	tk := NewTokens("test-secret-that-is-long-enough-123456", time.Hour)
	token, _ := tk.Issue(9)
	issued, ok := tk.IssuedAt(token)
	if !ok || time.Since(issued) > time.Minute {
		t.Fatalf("issued at %v, ok %v", issued, ok)
	}
	if _, ok := tk.Check("1900000000:9.bogus"); ok {
		t.Fatal("token without a signature was accepted")
	}
}
