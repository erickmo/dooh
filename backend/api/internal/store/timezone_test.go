package store

import (
	"context"
	"testing"
)

// A new client starts on Jakarta time. Saving a zone changes what GetClient returns.
func TestClientTimeZoneDefaultsAndSaves(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	clientID, err := s.CreateClient(ctx, "Zone client", uniq("z")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetClient(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	if got.TimeZone != "Asia/Jakarta" {
		t.Fatalf("new client zone = %q, want Asia/Jakarta", got.TimeZone)
	}

	if err := s.SetClientTimeZone(ctx, clientID, "Asia/Makassar"); err != nil {
		t.Fatal(err)
	}
	got, err = s.GetClient(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	if got.TimeZone != "Asia/Makassar" {
		t.Fatalf("saved zone = %q, want Asia/Makassar", got.TimeZone)
	}
}
