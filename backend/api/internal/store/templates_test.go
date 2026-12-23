package store

import (
	"context"
	"testing"
)

// A group and a screen on a look that was taken out move to its replacement at the next start; other looks stay.
func TestRetiredTemplatesAreReplaced(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	id, err := s.CreateClient(ctx, "Old looks", uniq("tpl")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: id, Name: "Lobby"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	exec(t, s, `UPDATE screen_groups SET template = 'riso-print' WHERE id = ?`, g.ID)
	add := func(template string) int64 {
		st := Screen{ClientID: id, GroupID: g.ID, Name: template, Key: uniq("k"), Template: template, Width: 1920, Height: 1080, SlideSeconds: 5, RefreshSeconds: 60, ItemsPerPage: 6}
		if err := s.AddScreen(ctx, &st); err != nil {
			t.Fatal(err)
		}
		return st.ID
	}
	old, kept := add("coin-flip"), add("tilt")
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		table string
		id    int64
		want  string
	}{{"screen_groups", g.ID, "three-columns"}, {"screens", old, "classic"}, {"screens", kept, "tilt"}} {
		var got string
		if err := s.db.QueryRowContext(ctx, `SELECT template FROM `+c.table+` WHERE id = ?`, c.id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%s %d is on %q, want %q", c.table, c.id, got, c.want)
		}
	}
}
