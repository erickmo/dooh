package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// tvScreen makes a client with one group and one screen, and returns the client id and the screen.
func tvScreen(t *testing.T, s *Store, name string) (int64, Screen) {
	t.Helper()
	ctx := context.Background()
	clientID, err := s.CreateClient(ctx, name, uniq("tv")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Hall"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	st := Screen{ClientID: clientID, Name: name + " screen", Template: "classic", Width: 1920, Height: 1080, GroupID: g.ID,
		SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6, Key: fmt.Sprintf("%032d", time.Now().UnixNano())}
	if err := s.SaveScreen(ctx, &st); err != nil {
		t.Fatal(err)
	}
	return clientID, st
}

// codes hands out the given codes in order, as the random code maker would.
func codes(list ...string) func() (string, error) {
	i := 0
	return func() (string, error) {
		if i >= len(list) {
			return "", errors.New("no more test codes")
		}
		i++
		return list[i-1], nil
	}
}

// sixDigits makes a code no earlier test run left behind.
func sixDigits() string {
	return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
}

// A TV code opens its screen once, and only while it is live.
func TestTVCodeWorksOnceAndRunsOut(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	clientID, st := tvScreen(t, s, "Once")

	code := sixDigits()
	got, until, err := s.NewTVCode(ctx, clientID, st.ID, codes(code))
	if err != nil || got != code {
		t.Fatalf("NewTVCode = %q, %v; want %q", got, err, code)
	}
	if left := time.Until(until); left < 14*time.Minute || left > 16*time.Minute {
		t.Fatalf("the code runs out in %v, want about 15 minutes", left)
	}
	if key, err := s.UseTVCode(ctx, code); err != nil || key != st.Key {
		t.Fatalf("UseTVCode = %q, %v; want the screen key", key, err)
	}
	if _, err := s.UseTVCode(ctx, code); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second use: err = %v, want ErrNotFound", err)
	}

	// a code past its end time opens nothing
	late := sixDigits()
	if _, _, err := s.NewTVCode(ctx, clientID, st.ID, codes(late)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE tv_codes SET expires_at = NOW(3) - INTERVAL 1 MINUTE WHERE code = ?`, late); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UseTVCode(ctx, late); !errors.Is(err, ErrNotFound) {
		t.Fatalf("code past its end time: err = %v, want ErrNotFound", err)
	}
}

// A screen has one live code: a new one replaces the old one. A code in use by another screen is skipped.
func TestTVCodeOnePerScreenAndNoClash(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	clientA, screenA := tvScreen(t, s, "Clash A")
	clientB, screenB := tvScreen(t, s, "Clash B")

	first, second := sixDigits(), fmt.Sprintf("%06d", (time.Now().UnixNano()+1)%1000000)
	if _, _, err := s.NewTVCode(ctx, clientA, screenA.ID, codes(first)); err != nil {
		t.Fatal(err)
	}
	// B's first candidate is A's live code: it must be skipped, not taken over
	got, _, err := s.NewTVCode(ctx, clientB, screenB.ID, codes(first, second))
	if err != nil || got != second {
		t.Fatalf("NewTVCode with a clash = %q, %v; want the second candidate %q", got, err, second)
	}
	if key, err := s.UseTVCode(ctx, first); err != nil || key != screenA.Key {
		t.Fatalf("A's code after the clash = %q, %v; want A's screen key", key, err)
	}

	// a new code for B replaces B's old one
	third := fmt.Sprintf("%06d", (time.Now().UnixNano()+2)%1000000)
	if _, _, err := s.NewTVCode(ctx, clientB, screenB.ID, codes(third)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UseTVCode(ctx, second); !errors.Is(err, ErrNotFound) {
		t.Fatalf("B's replaced code: err = %v, want ErrNotFound", err)
	}
	if key, err := s.UseTVCode(ctx, third); err != nil || key != screenB.Key {
		t.Fatalf("B's new code = %q, %v; want B's screen key", key, err)
	}
}

// A client cannot make a code for another client's screen, and a deleted screen takes its code with it.
func TestTVCodeStaysWithItsClient(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	clientA, screenA := tvScreen(t, s, "Owner A")
	clientB, _ := tvScreen(t, s, "Owner B")

	if _, _, err := s.NewTVCode(ctx, clientB, screenA.ID, codes(sixDigits())); !errors.Is(err, ErrNotFound) {
		t.Fatalf("code for another client's screen: err = %v, want ErrNotFound", err)
	}
	// a new key shuts the old link, and a code made before it goes too
	early := sixDigits()
	if _, _, err := s.NewTVCode(ctx, clientA, screenA.ID, codes(early)); err != nil {
		t.Fatal(err)
	}
	if err := s.SetScreenKey(ctx, clientA, screenA.ID, fmt.Sprintf("%032d", time.Now().UnixNano())); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UseTVCode(ctx, early); !errors.Is(err, ErrNotFound) {
		t.Fatalf("code made before a new key: err = %v, want ErrNotFound", err)
	}

	code := sixDigits()
	if _, _, err := s.NewTVCode(ctx, clientA, screenA.ID, codes(code)); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteScreen(ctx, clientA, screenA.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UseTVCode(ctx, code); !errors.Is(err, ErrNotFound) {
		t.Fatalf("code of a deleted screen: err = %v, want ErrNotFound", err)
	}
}
