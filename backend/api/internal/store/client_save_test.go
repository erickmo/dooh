package store

import (
	"context"
	"errors"
	"testing"
)

// A client with no sign-in cannot take an email from SaveClient. The refused save changes nothing,
// and a save without an email still works.
func TestSaveClientNoSignInRefusesEmail(t *testing.T) {
	st, err := Open(freshDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	res, err := st.db.ExecContext(ctx, `INSERT INTO clients (name, active) VALUES ('No sign-in', 1)`)
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SaveClient(ctx, id, "Renamed", true, "Asia/Makassar", "new@example.test"); !errors.Is(err, ErrNoSignIn) {
		t.Fatalf("save with an email and no sign-in: err %v, want ErrNoSignIn", err)
	}
	c, err := st.GetClient(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "No sign-in" || c.TimeZone != "Asia/Jakarta" {
		t.Fatalf("refused save changed the client: name %q, zone %q", c.Name, c.TimeZone)
	}
	if err := st.SaveClient(ctx, id, "Renamed", true, "Asia/Makassar", ""); err != nil {
		t.Fatal(err)
	}
	c, err = st.GetClient(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Renamed" || c.TimeZone != "Asia/Makassar" {
		t.Fatalf("save without an email: name %q, zone %q; want Renamed and Asia/Makassar", c.Name, c.TimeZone)
	}
}
