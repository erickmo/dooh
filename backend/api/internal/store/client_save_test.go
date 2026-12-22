package store

import (
	"context"
	"errors"
	"testing"
)

func ptrStr(s string) *string { return &s }
func ptrBool(b bool) *bool    { return &b }

// openFreshStore opens an empty database for one test.
func openFreshStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(freshDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}

// A client with no sign-in cannot take an email from SaveClient. The refused save changes nothing,
// and a save without an email still works.
func TestSaveClientNoSignInRefusesEmail(t *testing.T) {
	st := openFreshStore(t)
	ctx := context.Background()
	res, err := st.db.ExecContext(ctx, `INSERT INTO clients (name, active) VALUES ('No sign-in', 1)`)
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SaveClient(ctx, id, ptrStr("Renamed"), ptrBool(true), ptrStr("Asia/Makassar"), ptrStr("new@example.test")); !errors.Is(err, ErrNoSignIn) {
		t.Fatalf("save with an email and no sign-in: err %v, want ErrNoSignIn", err)
	}
	c, err := st.GetClient(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "No sign-in" || c.TimeZone != "Asia/Jakarta" {
		t.Fatalf("refused save changed the client: name %q, zone %q", c.Name, c.TimeZone)
	}
	if err := st.SaveClient(ctx, id, ptrStr("Renamed"), ptrBool(true), ptrStr("Asia/Makassar"), nil); err != nil {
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

// A save writes only the fields it sends. A field it leaves nil keeps the value stored at the moment of the save,
// so a save cannot write back an older value over a newer one that another save made.
func TestSaveClientKeepsFieldsItDoesNotSend(t *testing.T) {
	st := openFreshStore(t)
	ctx := context.Background()
	id, err := st.CreateClient(ctx, "Keep client", "keep@example.test", "hash")
	if err != nil {
		t.Fatal(err)
	}
	// another save changes the zone
	if err := st.SetClientTimeZone(ctx, id, "Asia/Makassar"); err != nil {
		t.Fatal(err)
	}
	// a save that sends only the name keeps the zone stored now
	if err := st.SaveClient(ctx, id, ptrStr("Kept client"), nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	c, err := st.GetClient(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Kept client" || c.TimeZone != "Asia/Makassar" || c.Email != "keep@example.test" || !c.Active {
		t.Fatalf("name-only save: %+v; want name changed and zone, email and switch kept", c)
	}
	// another save changes the email; a save that sends only the switch keeps it
	if err := st.SaveClient(ctx, id, nil, nil, nil, ptrStr("new@example.test")); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveClient(ctx, id, nil, ptrBool(false), nil, nil); err != nil {
		t.Fatal(err)
	}
	c, err = st.GetClient(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.Email != "new@example.test" || c.Active || c.Name != "Kept client" || c.TimeZone != "Asia/Makassar" {
		t.Fatalf("switch-only save: %+v; want email and name and zone kept, switch off", c)
	}
}
