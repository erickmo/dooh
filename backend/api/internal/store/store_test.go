package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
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
	// clients made by tests start unbilled, so their screens stay on; billing tests turn billing on themselves
	if err := st.SetNewClientsBilled(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	// orders left pending by earlier runs would fill the sweep list (50 at a time); close them so each test starts clean
	if _, err := st.db.ExecContext(context.Background(), `UPDATE payments SET status = 'failed' WHERE status = 'pending'`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// uniq makes a value that no earlier test run used, so the test database can be reused.
func uniq(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

var testPNG = &Picture{Type: "image/png", Key: "shared/first.png"}

func TestScreenLifecycle(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	clientID, err := s.CreateClient(ctx, "Test client", uniq("a")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Lobby"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("%032d", time.Now().UnixNano())
	st := Screen{ClientID: clientID, Name: "test screen", Template: "classic", Width: 1920, Height: 1080, GroupID: g.ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6, Key: key}
	if err := s.SaveScreen(ctx, &st); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetScreenByKey(ctx, key)
	if err != nil || got.GroupName != "Lobby" || got.Template != "classic" || got.Width != 1920 || got.ClientID != clientID || !got.ClientActive {
		t.Fatalf("GetScreenByKey = %+v, %v", got, err)
	}
	list, err := s.ListGroups(ctx, clientID)
	if err != nil || len(list) != 1 || list[0].ScreenCount != 1 {
		t.Fatalf("ListGroups = %+v, %v; want one group with one screen", list, err)
	}
	if _, err := s.DeleteGroup(ctx, clientID, g.ID); !errors.Is(err, ErrInUse) {
		t.Fatalf("deleting a group with a screen: err = %v, want ErrInUse", err)
	}

	if _, err := s.GetScreenByKey(ctx, "no-such-key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown key error = %v, want ErrNotFound", err)
	}

	if err := s.DeleteScreen(ctx, clientID, st.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteGroup(ctx, clientID, g.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteGroup(ctx, clientID, g.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleting a group twice: err = %v, want ErrNotFound", err)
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
	g := Group{ClientID: a, Name: "a lobby"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	st := Screen{ClientID: a, Name: "a screen", Template: "bold", Width: 1920, Height: 1080, GroupID: g.ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6, Key: fmt.Sprintf("%032d", time.Now().UnixNano())}
	if err := s.SaveScreen(ctx, &st); err != nil {
		t.Fatal(err)
	}
	c := Content{GroupID: g.ID, Name: "a promo", Currency: "IDR", Price: 1000}
	if _, err := s.SaveContent(ctx, &c, testPNG); err != nil {
		t.Fatal(err)
	}

	if _, err := s.GetGroup(ctx, b, g.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other client reading a group: err = %v, want ErrNotFound", err)
	}
	if list, _ := s.ListGroups(ctx, b); len(list) != 0 {
		t.Fatalf("other client sees %d groups, want 0", len(list))
	}
	if _, err := s.DeleteGroup(ctx, b, g.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other client deleting a group: err = %v, want ErrNotFound", err)
	}
	if _, err := s.GetContent(ctx, b, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other client reading a content: err = %v, want ErrNotFound", err)
	}
	if _, err := s.DeleteContent(ctx, b, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other client deleting a content: err = %v, want ErrNotFound", err)
	}
	if _, err := s.GetGroup(ctx, a, g.ID); err != nil {
		t.Fatalf("owner lost its group to another client's delete: %v", err)
	}
	if _, err := s.GetContent(ctx, a, c.ID); err != nil {
		t.Fatalf("owner lost its content to another client's delete: %v", err)
	}
}

func TestContentsAndPictures(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	clientID, err := s.CreateClient(ctx, "Picture client", uniq("p")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Hall", Template: "grid", SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 4}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	newScreen := func(key string) Screen {
		t.Helper()
		st := Screen{ClientID: clientID, Name: "screen", Template: "grid", Width: 1920, Height: 1080, GroupID: g.ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 4, Key: key}
		if err := s.SaveScreen(ctx, &st); err != nil {
			t.Fatal(err)
		}
		return st
	}
	st := newScreen(fmt.Sprintf("%032d", time.Now().UnixNano()))
	other := newScreen(fmt.Sprintf("%032d", time.Now().UnixNano()+1))

	first := &Picture{Type: "image/png", Key: uniq("first") + ".png"}
	c := Content{GroupID: g.ID, Name: "Promo A", Currency: "IDR", Price: 150000, OldPrice: 200000, DiscountPercent: 25,
		PromoStart: sql.NullTime{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Valid: true}}
	if _, err := s.SaveContent(ctx, &c, first); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListContents(ctx, g.ID)
	if err != nil || len(list) != 1 || list[0].GroupID != g.ID || list[0].Price != 150000 || list[0].PromoEnd.Valid {
		t.Fatalf("ListContents = %+v, %v", list, err)
	}

	// an update with no picture keeps the saved picture
	c.Name = "Promo B"
	if _, err := s.SaveContent(ctx, &c, nil); err != nil {
		t.Fatal(err)
	}
	got, err := s.ContentPicture(ctx, g.ID, c.ID)
	if err != nil || got.Type != "image/png" || got.Key != first.Key {
		t.Fatalf("picture after a text-only update = %+v, %v; want the saved png key", got, err)
	}

	// an update with a picture replaces it and returns the old key, so the caller can delete that object
	jpeg := &Picture{Type: "image/jpeg", Key: uniq("second") + ".jpg"}
	old, err := s.SaveContent(ctx, &c, jpeg)
	if err != nil || old != first.Key {
		t.Fatalf("replace: old key = %q, %v; want %q", old, err, first.Key)
	}
	if got, err := s.ContentPicture(ctx, g.ID, c.ID); err != nil || got.Type != "image/jpeg" || got.Key != jpeg.Key {
		t.Fatalf("picture after replace = %+v, %v; want the new jpeg key", got, err)
	}
	if inUse, err := s.PictureKeyInUse(ctx, first.Key); err != nil || inUse {
		t.Fatalf("old key in use = %v, %v; want false", inUse, err)
	}
	if inUse, err := s.PictureKeyInUse(ctx, jpeg.Key); err != nil || !inUse {
		t.Fatalf("new key in use = %v, %v; want true", inUse, err)
	}

	// a picture is only found through its own group
	otherGroup := Group{ClientID: clientID, Name: "Hall two"}
	if err := s.SaveGroup(ctx, &otherGroup); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ContentPicture(ctx, otherGroup.ID, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("picture through another group: err = %v, want ErrNotFound", err)
	}

	// deleting a screen keeps its group's contents: the group's other screen still shows them
	if err := s.DeleteScreen(ctx, clientID, st.ID); err != nil {
		t.Fatal(err)
	}
	if list, err := s.ListContents(ctx, g.ID); err != nil || len(list) != 1 {
		t.Fatalf("contents after deleting one screen = %d, %v; want 1", len(list), err)
	}

	// a group with a screen cannot be deleted; once the screen is gone, the group takes its contents and returns their picture keys
	if _, err := s.DeleteGroup(ctx, clientID, g.ID); !errors.Is(err, ErrInUse) {
		t.Fatalf("deleting a group with a screen: err = %v, want ErrInUse", err)
	}
	if err := s.DeleteScreen(ctx, clientID, other.ID); err != nil {
		t.Fatal(err)
	}
	keys, err := s.DeleteGroup(ctx, clientID, g.ID)
	if err != nil || len(keys) != 1 || keys[0] != jpeg.Key {
		t.Fatalf("keys of a deleted group = %v, %v; want the one picture key", keys, err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM contents WHERE id = ?`, c.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("contents after deleting their group = %d, %v; want 0", n, err)
	}
}

// TestContentsMoveToGroups: an old database has contents that belong to a screen. Migrate gives each one its
// screen's group, drops the screen link, and adds the group link.
func TestContentsMoveToGroups(t *testing.T) {
	st, err := Open(freshDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	clientID, err := st.CreateClient(ctx, "Old client", "old-move@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Hall"}
	if err := st.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	screen := Screen{ClientID: clientID, Name: "old screen", Template: "classic", Width: 1920, Height: 1080, GroupID: g.ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6, Key: fmt.Sprintf("%032d", time.Now().UnixNano())}
	if err := st.SaveScreen(ctx, &screen); err != nil {
		t.Fatal(err)
	}
	c := Content{GroupID: g.ID, Name: "Old promo", Currency: "IDR", Price: 1000}
	if _, err := st.SaveContent(ctx, &c, &Picture{Type: "image/png", Key: "move/key.png"}); err != nil {
		t.Fatal(err)
	}

	// put back the old shape: contents point at the screen, not the group
	for _, stmt := range []string{
		`ALTER TABLE contents DROP FOREIGN KEY fk_content_group`,
		`ALTER TABLE contents DROP COLUMN group_id`,
		`ALTER TABLE contents ADD COLUMN station_id BIGINT NOT NULL DEFAULT 0`,
		`UPDATE contents SET station_id = ?`,
		`ALTER TABLE contents ADD CONSTRAINT fk_content_station FOREIGN KEY (station_id) REFERENCES screens (id) ON DELETE CASCADE`,
	} {
		var err error
		if stmt == `UPDATE contents SET station_id = ?` {
			_, err = st.db.ExecContext(ctx, stmt, screen.ID)
		} else {
			_, err = st.db.ExecContext(ctx, stmt)
		}
		if err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}

	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("migrate refused the old shape: %v", err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if n := scalar(t, st, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contents' AND COLUMN_NAME = 'station_id'`); n != 0 {
		t.Fatalf("station_id still on contents: %d, want 0", n)
	}
	if n := scalar(t, st, `SELECT COUNT(*) FROM contents WHERE id = ? AND group_id = ?`, c.ID, g.ID); n != 1 {
		t.Fatalf("content not moved to its screen's group: %d rows, want 1", n)
	}
	if n := scalar(t, st, `SELECT COUNT(*) FROM information_schema.KEY_COLUMN_USAGE WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contents' AND CONSTRAINT_NAME = 'fk_content_group' AND REFERENCED_TABLE_NAME = 'screen_groups'`); n != 1 {
		t.Fatalf("group link on contents: %d, want 1", n)
	}
	if p, err := st.ContentPicture(ctx, g.ID, c.ID); err != nil || p.Key != "move/key.png" {
		t.Fatalf("picture after the move = %+v, %v", p, err)
	}
}

func TestAPITokenIsStoredAsHashOnly(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	clientID, err := s.CreateClient(ctx, "Token client", uniq("t")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	token := uniq("token-value")
	tk, err := s.CreateAPIToken(ctx, clientID, "shop system", token)
	if err != nil {
		t.Fatal(err)
	}

	// no column of the table can hold the token itself
	var cols int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'api_tokens' AND COLUMN_NAME = 'token'`).Scan(&cols); err != nil || cols != 0 {
		t.Fatalf("api_tokens has a plain token column: %d, %v", cols, err)
	}
	// the stored value is the SHA-256 of the token in hex
	var stored string
	if err := s.db.QueryRowContext(ctx, `SELECT token_hash FROM api_tokens WHERE id = ?`, tk.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(token))
	if stored != hex.EncodeToString(sum[:]) || stored == token {
		t.Fatalf("stored hash = %q, want the sha-256 hex of the token", stored)
	}

	a, err := s.ClientByAPIToken(ctx, token)
	if err != nil || a.ClientID != clientID || a.TokenID != tk.ID || !a.ClientActive {
		t.Fatalf("ClientByAPIToken = %+v, %v", a, err)
	}
	if _, err := s.ClientByAPIToken(ctx, token+"x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("wrong token: err = %v, want ErrNotFound", err)
	}
	if err := s.TouchAPIToken(ctx, tk.ID); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListAPITokens(ctx, clientID)
	if err != nil || len(list) != 1 || !list[0].LastUsedAt.Valid {
		t.Fatalf("ListAPITokens = %+v, %v; want one token with last_used_at set", list, err)
	}

	if err := s.UpdateClient(ctx, clientID, "Token client", false); err != nil {
		t.Fatal(err)
	}
	if a, err := s.ClientByAPIToken(ctx, token); err != nil || a.ClientActive {
		t.Fatalf("token of a turned-off client = %+v, %v; want ClientActive false", a, err)
	}

	if err := s.DeleteAPIToken(ctx, clientID, tk.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClientByAPIToken(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoked token: err = %v, want ErrNotFound", err)
	}
	if err := s.DeleteAPIToken(ctx, clientID, tk.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoking twice: err = %v, want ErrNotFound", err)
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

// oldSchema is the database layout before groups and contents: connections, and screens that use a connection and a design.
// The screen-to-connection key has no name here, so MariaDB names it itself, as an older version of the code could have left it.
var oldSchema = []string{
	`CREATE TABLE IF NOT EXISTS clients (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		active TINYINT(1) NOT NULL DEFAULT 1,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS users (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		email VARCHAR(190) NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		role VARCHAR(20) NOT NULL,
		client_id BIGINT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		UNIQUE KEY uq_user_email (email),
		UNIQUE KEY uq_user_client (client_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS connections (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		type VARCHAR(20) NOT NULL,
		base_url VARCHAR(255) NOT NULL,
		api_key_enc TEXT NOT NULL,
		api_secret_enc TEXT NOT NULL,
		price_list VARCHAR(140) NOT NULL,
		company VARCHAR(140) NOT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS stations (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		design VARCHAR(40) NOT NULL,
		width INT NOT NULL,
		height INT NOT NULL,
		connection_id BIGINT NOT NULL,
		slide_seconds INT NOT NULL,
		refresh_seconds INT NOT NULL,
		station_key CHAR(32) NOT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		UNIQUE KEY uq_station_key (station_key),
		FOREIGN KEY (connection_id) REFERENCES connections (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`ALTER TABLE stations ADD COLUMN IF NOT EXISTS items_per_page TINYINT UNSIGNED NOT NULL DEFAULT 6`,
	`ALTER TABLE connections ADD COLUMN IF NOT EXISTS client_id BIGINT NOT NULL DEFAULT 0`,
	`ALTER TABLE stations ADD COLUMN IF NOT EXISTS client_id BIGINT NOT NULL DEFAULT 0`,
}

// scalar runs a query that returns one number.
func scalar(t *testing.T, s *Store, query string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMigrationFromOldSchema(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_DSN to run database tests")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	// a new, empty database for this test only
	name := fmt.Sprintf("promo_mig_%d", time.Now().UnixNano())
	admin := cfg.Clone()
	admin.DBName = ""
	adminDB, err := sql.Open("mysql", admin.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adminDB.Exec("CREATE DATABASE `" + name + "`"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		adminDB.Exec("DROP DATABASE IF EXISTS `" + name + "`")
		adminDB.Close()
	})

	cfg.DBName = name
	dbDSN := cfg.FormatDSN()
	old, err := sql.Open("mysql", dbDSN)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range oldSchema {
		if _, err := old.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	// two clients with screens, one client with none
	insert := func(query string, args ...any) int64 {
		t.Helper()
		res, err := old.Exec(query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	clientA := insert(`INSERT INTO clients (name, active) VALUES ('Old A', 1)`)
	clientB := insert(`INSERT INTO clients (name, active) VALUES ('Old B', 1)`)
	clientC := insert(`INSERT INTO clients (name, active) VALUES ('Old C', 0)`)
	insert(`INSERT INTO users (email, password_hash, role, client_id) VALUES ('old-a@example.com', 'hash-a', 'client', ?)`, clientA)
	connA := insert(`INSERT INTO connections (name, type, base_url, api_key_enc, api_secret_enc, price_list, company, client_id) VALUES ('a erp', 'erpnext', 'https://erp.example.com', 'k', 's', 'Standard Selling', '', ?)`, clientA)
	connB := insert(`INSERT INTO connections (name, type, base_url, api_key_enc, api_secret_enc, price_list, company, client_id) VALUES ('b erp', 'erpnext', 'https://erp.example.com', 'k', 's', 'Standard Selling', '', ?)`, clientB)
	insert(`INSERT INTO stations (client_id, name, design, width, height, connection_id, slide_seconds, refresh_seconds, items_per_page, station_key) VALUES (?, 'A one', 'bold', 1920, 1080, ?, 5, 300, 6, 'old-key-a1')`, clientA, connA)
	insert(`INSERT INTO stations (client_id, name, design, width, height, connection_id, slide_seconds, refresh_seconds, items_per_page, station_key) VALUES (?, 'A two', 'grid', 1080, 1920, ?, 8, 600, 4, 'old-key-a2')`, clientA, connA)
	insert(`INSERT INTO stations (client_id, name, design, width, height, connection_id, slide_seconds, refresh_seconds, items_per_page, station_key) VALUES (?, 'B one', 'classic', 1920, 1080, ?, 5, 300, 6, 'old-key-b1')`, clientB, connB)
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	st, err := Open(dbDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	// the old link really has an automatic name here, not fk_station_connection
	if n := scalar(t, st, `SELECT COUNT(*) FROM information_schema.KEY_COLUMN_USAGE WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'stations' AND COLUMN_NAME = 'connection_id' AND REFERENCED_TABLE_NAME IS NOT NULL AND CONSTRAINT_NAME <> 'fk_station_connection'`); n != 1 {
		t.Fatalf("automatically named link to connections: %d, want 1", n)
	}
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	// keys and sign-ins are kept; each client's screens are in one "Default" group
	a1, err := st.GetScreenByKey(ctx, "old-key-a1")
	if err != nil || a1.ClientID != clientA || a1.Template != "bold" || a1.Width != 1920 || a1.GroupName != "Default" {
		t.Fatalf("old screen a1 = %+v, %v", a1, err)
	}
	a2, err := st.GetScreenByKey(ctx, "old-key-a2")
	if err != nil || a2.Template != "grid" || a2.ItemsPerPage != 4 || a2.GroupID != a1.GroupID {
		t.Fatalf("old screen a2 = %+v, %v; want template grid in the same group as a1", a2, err)
	}
	b1, err := st.GetScreenByKey(ctx, "old-key-b1")
	if err != nil || b1.GroupName != "Default" || b1.GroupID == a1.GroupID {
		t.Fatalf("old screen b1 = %+v, %v; want a Default group of its own", b1, err)
	}
	if u, err := st.UserByEmail(ctx, "old-a@example.com"); err != nil || u.ClientID != clientA || u.PasswordHash != "hash-a" {
		t.Fatalf("sign-in after migration = %+v, %v", u, err)
	}
	groups, err := st.ListGroups(ctx, clientA)
	if err != nil || len(groups) != 1 || groups[0].Name != "Default" || groups[0].ScreenCount != 2 {
		t.Fatalf("groups of client A = %+v, %v; want one Default group with 2 screens", groups, err)
	}
	if groups, err := st.ListGroups(ctx, clientC); err != nil || len(groups) != 0 {
		t.Fatalf("groups of client C (no screens) = %+v, %v; want none", groups, err)
	}

	// design is now template, connection is gone, and the new tables exist
	if n := scalar(t, st, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'screens' AND COLUMN_NAME IN ('template', 'group_id')`); n != 2 {
		t.Fatalf("screens has %d of template and group_id, want 2", n)
	}
	if n := scalar(t, st, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'screens' AND COLUMN_NAME IN ('design', 'connection_id')`); n != 0 {
		t.Fatalf("screens still has design or connection_id (%d columns)", n)
	}
	if n := scalar(t, st, `SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'connections'`); n != 0 {
		t.Fatal("connections table still exists")
	}
	if n := scalar(t, st, `SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME IN ('contents', 'api_tokens', 'screen_groups', 'storage_settings')`); n != 4 {
		t.Fatalf("new tables present = %d of 4", n)
	}

	// a second start changes nothing
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if groups, err := st.ListGroups(ctx, clientA); err != nil || len(groups) != 1 || groups[0].ScreenCount != 2 {
		t.Fatalf("groups after a second migrate = %+v, %v", groups, err)
	}
}

// freshDatabase makes an empty database for one test and drops it at the end. It returns the DSN for that database.
func freshDatabase(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_DSN to run database tests")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("promo_fresh_%d", time.Now().UnixNano())
	admin := cfg.Clone()
	admin.DBName = ""
	adminDB, err := sql.Open("mysql", admin.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adminDB.Exec("CREATE DATABASE `" + name + "`"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		adminDB.Exec("DROP DATABASE IF EXISTS `" + name + "`")
		adminDB.Close()
	})
	cfg.DBName = name
	return cfg.FormatDSN()
}

// TestPictureBlobIsDroppedOnlyWhenMoved: an old database keeps picture bytes in contents. Migrate keeps that column,
// nullable, while a picture has no storage key, and drops it once every picture has one.
func TestPictureBlobIsDroppedOnlyWhenMoved(t *testing.T) {
	st, err := Open(freshDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	clientID, err := st.CreateClient(ctx, "Old client", "old@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: clientID, Name: "Hall"}
	if err := st.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	screen := Screen{ClientID: clientID, Name: "old screen", Template: "classic", Width: 1920, Height: 1080, GroupID: g.ID, SlideSeconds: 5, RefreshSeconds: 300, ItemsPerPage: 6, Key: fmt.Sprintf("%032d", time.Now().UnixNano())}
	if err := st.SaveScreen(ctx, &screen); err != nil {
		t.Fatal(err)
	}
	c := Content{GroupID: g.ID, Name: "Old promo", Currency: "IDR", Price: 1000}
	if _, err := st.SaveContent(ctx, &c, &Picture{Type: "image/png", Key: "old/key.png"}); err != nil {
		t.Fatal(err)
	}

	// an old database: the column is back, with the bytes in it and no storage key
	if _, err := st.db.ExecContext(ctx, `ALTER TABLE contents ADD COLUMN picture MEDIUMBLOB NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.ExecContext(ctx, `UPDATE contents SET picture = 'bytes', picture_key = NULL WHERE id = ?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("migrate refused an old database: %v", err)
	}
	if n := scalar(t, st, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contents' AND COLUMN_NAME = 'picture' AND IS_NULLABLE = 'YES'`); n != 1 {
		t.Fatalf("picture column not kept, nullable: %d, want 1", n)
	}

	if _, err := st.db.ExecContext(ctx, `UPDATE contents SET picture_key = 'old/key.png' WHERE id = ?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if n := scalar(t, st, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contents' AND COLUMN_NAME = 'picture'`); n != 0 {
		t.Fatalf("picture column after the move: %d, want 0", n)
	}
	if p, err := st.ContentPicture(ctx, g.ID, c.ID); err != nil || p.Key != "old/key.png" {
		t.Fatalf("picture after the column is gone = %+v, %v", p, err)
	}
}
