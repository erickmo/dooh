package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

// Runs only when TEST_DATABASE_DSN is set (a MariaDB test database).
func openTest(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_DSN to run database tests")
	}
	st, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// uniq makes a value that no earlier test run used, so the test database can be reused.
func uniq(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func TestConnectionAndStationLifecycle(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	clientID, err := s.CreateClient(ctx, "Test client", uniq("a")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	c := Connection{ClientID: clientID, Name: "test erp", Type: "erpnext", BaseURL: "https://erp.example.com", KeyEnc: "k", SecretEnc: "s", PriceList: "Standard Selling"}
	if err := s.SaveConnection(ctx, &c); err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("%032d", time.Now().UnixNano())
	st := Station{ClientID: clientID, Name: "test screen", Design: "classic", Width: 1920, Height: 1080, ConnectionID: c.ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6, Key: key}
	if err := s.SaveStation(ctx, &st); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetStationByKey(ctx, key)
	if err != nil || got.ConnectionName != "test erp" || got.Width != 1920 || got.ClientID != clientID || !got.ClientActive {
		t.Fatalf("GetStationByKey = %+v, %v", got, err)
	}
	if n, _ := s.CountStationsOn(ctx, c.ID); n != 1 {
		t.Fatalf("CountStationsOn = %d, want 1", n)
	}
	if err := s.DeleteConnection(ctx, clientID, c.ID); err == nil {
		t.Fatal("deleting a connection in use must fail (foreign key)")
	}

	if _, err := s.GetStationByKey(ctx, "no-such-key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown key error = %v, want ErrNotFound", err)
	}

	if err := s.DeleteStation(ctx, clientID, st.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteConnection(ctx, clientID, c.ID); err != nil {
		t.Fatal(err)
	}
}

func TestClientsCannotSeeEachOthersItems(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	a, err := s.CreateClient(ctx, "Client A", uniq("a")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateClient(ctx, "Client B", uniq("b")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	conn := Connection{ClientID: a, Name: "a erp", Type: "erpnext", BaseURL: "https://erp.example.com", KeyEnc: "k", SecretEnc: "s", PriceList: "Standard Selling"}
	if err := s.SaveConnection(ctx, &conn); err != nil {
		t.Fatal(err)
	}

	if _, err := s.GetConnection(ctx, b, conn.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other client reading a connection: err = %v, want ErrNotFound", err)
	}
	if list, _ := s.ListConnections(ctx, b); len(list) != 0 {
		t.Fatalf("other client sees %d connections, want 0", len(list))
	}
	if err := s.DeleteConnection(ctx, b, conn.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetConnection(ctx, a, conn.ID); err != nil {
		t.Fatalf("owner lost its connection to another client's delete: %v", err)
	}
	if err := s.DeleteConnection(ctx, a, conn.ID); err != nil {
		t.Fatal(err)
	}
}

func TestSignInAccounts(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	email := uniq("dev") + "@example.com"
	if err := s.CreateDeveloper(ctx, email, "hash"); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateDeveloper(ctx, email, "hash"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("second account with the same email: err = %v, want ErrEmailTaken", err)
	}
	u, err := s.UserByEmail(ctx, email)
	if err != nil || u.Role != "developer" || u.ClientID != 0 {
		t.Fatalf("UserByEmail = %+v, %v", u, err)
	}

	clientEmail := uniq("c") + "@example.com"
	id, err := s.CreateClient(ctx, "Turned off later", clientEmail, "hash")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateClient(ctx, id, "Turned off later", false); err != nil {
		t.Fatal(err)
	}
	cu, err := s.UserByEmail(ctx, clientEmail)
	if err != nil || cu.ClientID != id || cu.ClientActive {
		t.Fatalf("client user = %+v, %v; want its client switched off", cu, err)
	}
	if err := s.SetClientLogin(ctx, id, uniq("new")+"@example.com", "hash2"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserByEmail(ctx, clientEmail); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old email still works after change: err = %v", err)
	}
}
