// Package store keeps clients, their sign-in accounts, connections and screens in MariaDB.
package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already used")
)

type Store struct {
	db *sql.DB
}

// Client is a customer of the service. Each client owns its connections and screens.
type Client struct {
	ID              int64
	Name            string
	Active          bool
	Email           string // the client's sign-in email, "" when it has no sign-in yet
	ConnectionCount int
	ScreenCount     int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// User is a sign-in account. A developer has no client. A client user belongs to one client.
type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Role         string // "developer" or "client"
	ClientID     int64  // 0 for a developer
	ClientActive bool   // false when the client is turned off
}

type Connection struct {
	ID        int64
	ClientID  int64
	Name      string
	Type      string
	BaseURL   string
	KeyEnc    string // encrypted, see package secret
	SecretEnc string // encrypted, see package secret
	PriceList string
	Company   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Station struct {
	ID             int64
	ClientID       int64
	ClientActive   bool
	Name           string
	Design         string
	Width          int
	Height         int
	ConnectionID   int64
	ConnectionName string
	SlideSeconds   int
	RefreshSeconds int
	ItemsPerPage   int
	Key            string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type scanner interface {
	Scan(dest ...any) error
}

// Open needs the DSN to include parseTime=true, so timestamps scan into time.Time.
func Open(dsn string) (*Store, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

var schema = []string{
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
		CONSTRAINT fk_station_connection FOREIGN KEY (connection_id) REFERENCES connections (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`ALTER TABLE stations ADD COLUMN IF NOT EXISTS items_per_page TINYINT UNSIGNED NOT NULL DEFAULT 6`,
	// shortcut: no foreign key or index on client_id, the code checks it. Add an index when lists get long.
	`ALTER TABLE connections ADD COLUMN IF NOT EXISTS client_id BIGINT NOT NULL DEFAULT 0`,
	`ALTER TABLE stations ADD COLUMN IF NOT EXISTS client_id BIGINT NOT NULL DEFAULT 0`,
}

// Migrate creates and updates the tables. Safe to run on every start.
func (s *Store) Migrate(ctx context.Context) error {
	for _, stmt := range schema {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return s.adoptOldRows(ctx)
}

// adoptOldRows gives connections and screens from before clients existed to a first client, "Test client".
func (s *Store) adoptOldRows(ctx context.Context) error {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM connections WHERE client_id = 0) + (SELECT COUNT(*) FROM stations WHERE client_id = 0)`).Scan(&n)
	if err != nil || n == 0 {
		return err
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO clients (name, active) VALUES ('Test client', 1)`)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE connections SET client_id = ? WHERE client_id = 0`, id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE stations SET client_id = ? WHERE client_id = 0`, id)
		return err
	})
}

// inTx runs fn in a transaction. It rolls back when fn fails.
func (s *Store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// emailTaken reports whether a database error is the "email already used" error.
func emailTaken(err error) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == 1062
}

// ---- users and clients ----

const userSelect = `SELECT u.id, u.email, u.password_hash, u.role, COALESCE(u.client_id, 0), COALESCE(c.active, 1) FROM users u LEFT JOIN clients c ON c.id = u.client_id`

func scanUser(row scanner) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.ClientID, &u.ClientActive)
	return u, notFound(err)
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.db.QueryRowContext(ctx, userSelect+` WHERE u.email = ?`, email))
}

func (s *Store) UserByID(ctx context.Context, id int64) (User, error) {
	return scanUser(s.db.QueryRowContext(ctx, userSelect+` WHERE u.id = ?`, id))
}

// HasDeveloper tells whether at least one developer account exists.
func (s *Store) HasDeveloper(ctx context.Context) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'developer'`).Scan(&n)
	return n > 0, err
}

// SetPassword replaces the password hash of one user.
func (s *Store) SetPassword(ctx context.Context, userID int64, passwordHash string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, passwordHash, userID)
	return err
}

func (s *Store) CreateDeveloper(ctx context.Context, email, passwordHash string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO users (email, password_hash, role) VALUES (?, ?, 'developer')`, email, passwordHash)
	if emailTaken(err) {
		return ErrEmailTaken
	}
	return err
}

const clientSelect = `SELECT c.id, c.name, c.active, COALESCE(u.email, ''),
	(SELECT COUNT(*) FROM connections x WHERE x.client_id = c.id),
	(SELECT COUNT(*) FROM stations y WHERE y.client_id = c.id),
	c.created_at, c.updated_at
	FROM clients c LEFT JOIN users u ON u.client_id = c.id`

func scanClient(row scanner) (Client, error) {
	var c Client
	err := row.Scan(&c.ID, &c.Name, &c.Active, &c.Email, &c.ConnectionCount, &c.ScreenCount, &c.CreatedAt, &c.UpdatedAt)
	return c, notFound(err)
}

func (s *Store) ListClients(ctx context.Context) ([]Client, error) {
	rows, err := s.db.QueryContext(ctx, clientSelect+` ORDER BY c.name, c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Client
	for rows.Next() {
		c, err := scanClient(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetClient(ctx context.Context, id int64) (Client, error) {
	return scanClient(s.db.QueryRowContext(ctx, clientSelect+` WHERE c.id = ?`, id))
}

// CreateClient makes a client and its first sign-in account.
func (s *Store) CreateClient(ctx context.Context, name, email, passwordHash string) (int64, error) {
	var id int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO clients (name, active) VALUES (?, 1)`, name)
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO users (email, password_hash, role, client_id) VALUES (?, ?, 'client', ?)`, email, passwordHash, id)
		return err
	})
	if emailTaken(err) {
		return 0, ErrEmailTaken
	}
	return id, err
}

func (s *Store) UpdateClient(ctx context.Context, id int64, name string, active bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE clients SET name = ?, active = ? WHERE id = ?`, name, active, id)
	return err
}

// SetClientLogin sets the client's sign-in email and password. It creates the sign-in when there is none.
func (s *Store) SetClientLogin(ctx context.Context, clientID int64, email, passwordHash string) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE client_id = ? FOR UPDATE`, clientID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO users (email, password_hash, role, client_id) VALUES (?, ?, 'client', ?)`, email, passwordHash, clientID)
			return err
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE users SET email = ?, password_hash = ? WHERE id = ?`, email, passwordHash, id)
		return err
	})
	if emailTaken(err) {
		return ErrEmailTaken
	}
	return err
}

// ---- connections (always inside one client) ----

const connCols = `id, client_id, name, type, base_url, api_key_enc, api_secret_enc, price_list, company, created_at, updated_at`

func scanConnection(row scanner) (Connection, error) {
	var c Connection
	err := row.Scan(&c.ID, &c.ClientID, &c.Name, &c.Type, &c.BaseURL, &c.KeyEnc, &c.SecretEnc, &c.PriceList, &c.Company, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func (s *Store) ListConnections(ctx context.Context, clientID int64) ([]Connection, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+connCols+` FROM connections WHERE client_id = ? ORDER BY name, id`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Connection
	for rows.Next() {
		c, err := scanConnection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetConnection returns ErrNotFound for another client's connection too.
func (s *Store) GetConnection(ctx context.Context, clientID, id int64) (Connection, error) {
	c, err := scanConnection(s.db.QueryRowContext(ctx, `SELECT `+connCols+` FROM connections WHERE id = ? AND client_id = ?`, id, clientID))
	return c, notFound(err)
}

// SaveConnection inserts when ID is 0, and updates otherwise. Updates only touch the client's own rows.
func (s *Store) SaveConnection(ctx context.Context, c *Connection) error {
	if c.ID == 0 {
		res, err := s.db.ExecContext(ctx,
			`INSERT INTO connections (client_id, name, type, base_url, api_key_enc, api_secret_enc, price_list, company) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			c.ClientID, c.Name, c.Type, c.BaseURL, c.KeyEnc, c.SecretEnc, c.PriceList, c.Company)
		if err != nil {
			return err
		}
		c.ID, err = res.LastInsertId()
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE connections SET name = ?, type = ?, base_url = ?, api_key_enc = ?, api_secret_enc = ?, price_list = ?, company = ? WHERE id = ? AND client_id = ?`,
		c.Name, c.Type, c.BaseURL, c.KeyEnc, c.SecretEnc, c.PriceList, c.Company, c.ID, c.ClientID)
	return err
}

func (s *Store) DeleteConnection(ctx context.Context, clientID, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM connections WHERE id = ? AND client_id = ?`, id, clientID)
	return err
}

func (s *Store) CountStationsOn(ctx context.Context, connID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM stations WHERE connection_id = ?`, connID).Scan(&n)
	return n, err
}

// ---- screens ----

const stationSelect = `SELECT s.id, s.client_id, cl.active, s.name, s.design, s.width, s.height, s.connection_id, c.name, s.slide_seconds, s.refresh_seconds, s.items_per_page, s.station_key, s.created_at, s.updated_at FROM stations s JOIN connections c ON c.id = s.connection_id JOIN clients cl ON cl.id = s.client_id`

func scanStation(row scanner) (Station, error) {
	var st Station
	err := row.Scan(&st.ID, &st.ClientID, &st.ClientActive, &st.Name, &st.Design, &st.Width, &st.Height, &st.ConnectionID, &st.ConnectionName, &st.SlideSeconds, &st.RefreshSeconds, &st.ItemsPerPage, &st.Key, &st.CreatedAt, &st.UpdatedAt)
	return st, err
}

func (s *Store) ListStations(ctx context.Context, clientID int64) ([]Station, error) {
	rows, err := s.db.QueryContext(ctx, stationSelect+` WHERE s.client_id = ? ORDER BY s.name, s.id`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Station
	for rows.Next() {
		st, err := scanStation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// GetStation returns ErrNotFound for another client's screen too.
func (s *Store) GetStation(ctx context.Context, clientID, id int64) (Station, error) {
	st, err := scanStation(s.db.QueryRowContext(ctx, stationSelect+` WHERE s.id = ? AND s.client_id = ?`, id, clientID))
	return st, notFound(err)
}

// GetStationByKey is for screens. The key in the address is the only access.
func (s *Store) GetStationByKey(ctx context.Context, key string) (Station, error) {
	st, err := scanStation(s.db.QueryRowContext(ctx, stationSelect+` WHERE s.station_key = ?`, key))
	return st, notFound(err)
}

// SaveStation inserts when ID is 0 (Key and ClientID must be set). Updates never change the key or owner.
func (s *Store) SaveStation(ctx context.Context, st *Station) error {
	if st.ID == 0 {
		res, err := s.db.ExecContext(ctx,
			`INSERT INTO stations (client_id, name, design, width, height, connection_id, slide_seconds, refresh_seconds, items_per_page, station_key) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			st.ClientID, st.Name, st.Design, st.Width, st.Height, st.ConnectionID, st.SlideSeconds, st.RefreshSeconds, st.ItemsPerPage, st.Key)
		if err != nil {
			return err
		}
		st.ID, err = res.LastInsertId()
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE stations SET name = ?, design = ?, width = ?, height = ?, connection_id = ?, slide_seconds = ?, refresh_seconds = ?, items_per_page = ? WHERE id = ? AND client_id = ?`,
		st.Name, st.Design, st.Width, st.Height, st.ConnectionID, st.SlideSeconds, st.RefreshSeconds, st.ItemsPerPage, st.ID, st.ClientID)
	return err
}

func (s *Store) SetStationKey(ctx context.Context, clientID, id int64, key string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE stations SET station_key = ? WHERE id = ? AND client_id = ?`, key, id, clientID)
	return err
}

func (s *Store) DeleteStation(ctx context.Context, clientID, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM stations WHERE id = ? AND client_id = ?`, id, clientID)
	return err
}

func (s *Store) CountStationsByDesign(ctx context.Context, clientID int64) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT design, COUNT(*) FROM stations WHERE client_id = ? GROUP BY design`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var design string
		var n int
		if err := rows.Scan(&design, &n); err != nil {
			return nil, err
		}
		out[design] = n
	}
	return out, rows.Err()
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
