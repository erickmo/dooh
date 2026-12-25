// Package store keeps clients, their sign-in accounts, screen groups (with their settings and contents), screens and client API tokens in MariaDB.
package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already used")
	ErrInUse      = errors.New("still in use")
	// ErrNoSignIn means the client has no sign-in yet, so an email cannot be set without a password.
	ErrNoSignIn = errors.New("client has no sign-in")
)

type Store struct {
	db *sql.DB
}

// Client is a customer of the service. Each client owns its groups, screens and API tokens.
type Client struct {
	ID          int64
	Name        string
	Active      bool
	Email       string // the client's sign-in email, "" when it has no sign-in yet
	GroupCount  int
	ScreenCount int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	TimeZone    string // an IANA zone name, for example Asia/Makassar: the zone the client's times and "today" use
}

// User is a sign-in account. A developer has no client. A client user belongs to one client.
type User struct {
	ID                int64
	Email             string
	PasswordHash      string
	Role              string     // "developer" or "client"
	ClientID          int64      // 0 for a developer
	ClientActive      bool       // false when the client is turned off
	Verified          bool       // false until a new sign-up opens its confirm link
	PasswordChangedAt *time.Time // nil until the password is changed; older sign-in tokens are refused
	ClientRole        string     // "owner", "editor" or "viewer" for a client sign-in; see the Role constants
}

// Group is a set of screens inside one client. It has a name only.
type Group struct {
	ID              int64
	ClientID        int64
	Name            string
	Template        string
	SlideSeconds    int
	RefreshSeconds  int
	ItemsPerPage    int
	News            string // footer news, one item per line
	Color           string // accent color as #rrggbb, or "" for the template's own colors
	BackgroundColor string // screen background as #rrggbb, or "" for the template's own
	FooterTextColor string // footer text as #rrggbb, or "" for white
	LogoSide        string // "left" or "right": where the logo sits in the footer
	LogoKey         string // object key of the logo in the Space, "" when none
	SplitLeft       int64  // the section for the left grid of the split template, 0 when none
	SplitRight      int64  // the section for the right grid
	SplitThird      int64  // the section for the third grid (three-section templates), 0 when none
	QREnabled       bool   // a QR code shows on every screen of the group
	QRURL           string // the link the QR code opens, "" when none
	Event           string // a special event's look for every screen of the group, "" for none
	YouTubeSound    bool   // the YouTube videos of the group's promos play with sound on every screen
	ScreenCount     int
	ContentCount    int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Section is a part of a screen group, for one kind of promo (for example product promos or membership invitations).
type Section struct {
	ID           int64
	GroupID      int64
	Name         string
	ContentCount int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Screen is a screen. It is in one group and is drawn with one template.
type Screen struct {
	ID               int64
	ClientID         int64
	ClientActive     bool
	Paid             bool         // false when the client is billed and this screen's paid month has run out
	LastSeenAt       sql.NullTime // when the screen last connected (TouchScreen); NULL before its first connection
	ClientTimeZone   string       // the client's zone: the day that decides which slides show on this screen
	Name             string
	Template         string
	Width            int
	Height           int
	GroupID          int64
	GroupName        string
	UseGroupSettings bool
	// Own* are the screen's own layout and timing. They are kept while UseGroupSettings is on.
	OwnTemplate       string
	OwnSlideSeconds   int
	OwnRefreshSeconds int
	OwnItemsPerPage   int
	// Template, SlideSeconds, RefreshSeconds and ItemsPerPage are the effective values the screen shows.
	SlideSeconds   int
	RefreshSeconds int
	ItemsPerPage   int
	// ShownSectionID is the one section the screen shows. 0 shows every section of the group.
	ShownSectionID int64
	// The group's branding and split sections, as the screen gets them.
	News            string
	Color           string
	BackgroundColor string
	FooterTextColor string
	LogoSide        string
	LogoKey         string
	SplitLeft       int64
	SplitRight      int64
	SplitThird      int64
	QREnabled       bool
	QRURL           string
	Event           string
	YouTubeSound    bool
	Key             string
	QRCode          string // the short code in its QR link, "" until it first shows one
	ContentCount    int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Content is one promo slide on a screen. The picture itself is in storage; PictureKey is its object key ("" when none).
type Content struct {
	ID              int64
	GroupID         int64
	SectionID       int64  // 0 when the promo is in no section
	Kind            string // "promo" or "banner"
	Name            string // a promo's product name, or a banner's label
	PromoTitle      string
	Caption         string // banner only
	Price           float64
	OldPrice        float64
	Currency        string
	PromoStart      sql.NullTime
	PromoEnd        sql.NullTime
	ShowTime        bool   // the screen shows the time, not only the day
	TimeZone        string // IANA name of the zone the time is in; the admin shows it, the screen does not
	DiscountPercent float64
	BannerFormat    string // banner only: full, half or strip
	BannerPosition  string // banner only: top, bottom, left, right or center
	ShowDays        uint8  // days it shows, as a bit mask (see ShowsAt); AllDays for every day
	ShowFrom        int    // minutes after midnight it starts to show, in the client's zone
	ShowUntil       int    // minutes after midnight it stops showing; DayMinutes for the end of the day; before ShowFrom means the next day
	PictureKey      string
	PictureIsVideo  bool   // the picture is an MP4 or WebM video
	YouTubeID       string // the video ID of a YouTube link that plays in place of the picture; "" for none
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Picture says where a content's picture is kept: its real type and its object key in the Space.
type Picture struct {
	Type string
	Key  string
}

// StorageSettings is the one saved Space setup. SecretEnc is the encrypted secret key, never the plain one.
type StorageSettings struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretEnc string
	UpdatedAt time.Time
}

// MailSettings is the one saved mail server for sign-up emails. PasswordEnc is the encrypted password, empty when
// the server needs none.
type MailSettings struct {
	Host        string
	Port        int
	Username    string
	From        string
	PasswordEnc string
	UpdatedAt   time.Time
}

// APIToken lets a client's own system add and change contents. Only the hash of the token is stored.
type APIToken struct {
	ID         int64
	ClientID   int64
	Name       string
	CreatedAt  time.Time
	LastUsedAt sql.NullTime
}

// APIClient is the client that owns a token, and the token's id.
type APIClient struct {
	TokenID      int64
	ClientID     int64
	ClientActive bool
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
	// existing clients start on Jakarta time (WIB); each client can pick its own zone
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS time_zone VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta'`,
	// clients that signed up themselves are on the free screen plan; the developer's own clients are not
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS self_signed TINYINT(1) NOT NULL DEFAULT 0`,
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
	// accounts that existed before sign-up was added stay verified; new sign-ups start at 0 until the link is opened
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified TINYINT(1) NOT NULL DEFAULT 1`,
	// team sign-ins: a client can have several client users. Every old client sign-in is its owner.
	// The index on client_id is added before the unique one goes, so lookups by client keep an index.
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS client_role VARCHAR(10) NOT NULL DEFAULT 'owner'`,
	`ALTER TABLE users ADD INDEX IF NOT EXISTS ix_user_client (client_id)`,
	`ALTER TABLE users DROP INDEX IF EXISTS uq_user_client`,
	// when the password was last changed; sign-in tokens issued before this are refused
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS password_changed_at DATETIME(3) NULL`,
	`CREATE TABLE IF NOT EXISTS email_checks (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		user_id BIGINT NOT NULL,
		token_hash CHAR(64) NOT NULL,
		expires_at DATETIME(3) NOT NULL,
		used_at DATETIME(3) NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		UNIQUE KEY uq_email_check_token (token_hash),
		CONSTRAINT fk_email_check_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS screen_groups (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		client_id BIGINT NOT NULL,
		name VARCHAR(100) NOT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS template VARCHAR(40) NOT NULL DEFAULT 'classic'`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS slide_seconds INT NOT NULL DEFAULT 10`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS refresh_seconds INT NOT NULL DEFAULT 300`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS items_per_page TINYINT UNSIGNED NOT NULL DEFAULT 6`,
	// branding: footer news, colors, the logo side, and the logo's object key (kept in the Space like a picture)
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS news VARCHAR(1000) NOT NULL DEFAULT ''`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS color VARCHAR(20) NOT NULL DEFAULT ''`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS background_color VARCHAR(20) NOT NULL DEFAULT ''`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS footer_text_color VARCHAR(20) NOT NULL DEFAULT ''`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS logo_side VARCHAR(10) NOT NULL DEFAULT 'left'`,
	// the first color choices were names; they become their hex colors (matches nothing once done)
	`UPDATE screen_groups SET color = CASE color WHEN 'red' THEN '#b91c1c' WHEN 'green' THEN '#15803d' WHEN 'blue' THEN '#1d4ed8' WHEN 'purple' THEN '#7e22ce' END WHERE color IN ('red', 'green', 'blue', 'purple')`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS logo_key VARCHAR(255) NOT NULL DEFAULT ''`,
	// the two sections the split template shows, one per grid; 0 means none
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS split_left BIGINT NOT NULL DEFAULT 0`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS split_right BIGINT NOT NULL DEFAULT 0`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS split_third BIGINT NOT NULL DEFAULT 0`,
	// the QR code: shown on every screen of the group when on, and it opens qr_url ("" when none)
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS qr_enabled BOOLEAN NOT NULL DEFAULT FALSE`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS qr_url VARCHAR(500) NOT NULL DEFAULT ''`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS event VARCHAR(20) NOT NULL DEFAULT ''`,
	`ALTER TABLE screen_groups ADD COLUMN IF NOT EXISTS youtube_sound BOOLEAN NOT NULL DEFAULT FALSE`,
	// The group foreign key is added in Migrate, after old screens get their group.
	`CREATE TABLE IF NOT EXISTS screens (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		template VARCHAR(40) NOT NULL,
		width INT NOT NULL,
		height INT NOT NULL,
		group_id BIGINT NOT NULL,
		slide_seconds INT NOT NULL,
		refresh_seconds INT NOT NULL,
		screen_key CHAR(32) NOT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		UNIQUE KEY uq_screen_key (screen_key)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS items_per_page TINYINT UNSIGNED NOT NULL DEFAULT 6`,
	// shortcut: no foreign key on client_id, the code checks it
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS client_id BIGINT NOT NULL DEFAULT 0`,
	// InnoDB keeps the id in every index, so this also serves "older screens of the same client"
	`ALTER TABLE screens ADD INDEX IF NOT EXISTS ix_screen_client (client_id)`,
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS group_id BIGINT NOT NULL DEFAULT 0`,
	`ALTER TABLE screens CHANGE COLUMN IF EXISTS design template VARCHAR(40) NOT NULL`,
	// on: the screen shows its group's template and timing; off: its own
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS use_group_settings TINYINT(1) NOT NULL DEFAULT 0`,
	// prepaid: a billed client's screen shows only while its paid month lasts. Clients that existed before billing stay unbilled.
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS billed TINYINT(1) NOT NULL DEFAULT 0`,
	`ALTER TABLE clients ALTER COLUMN billed SET DEFAULT 1`,
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS balance BIGINT NOT NULL DEFAULT 0`,
	// bonus free numbers the developer added for one client, on top of the default (see client_free.go). NULL means no bonus.
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS free_screens INT NULL`,
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS free_storage_mb INT NULL`,
	// storage: every picture uploaded is one row here with its size; a client's use is the sum of its rows. The limit is the
	// free storage plus the packs bought for the current month (storage_quota_mb, storage_quota_until, storage_quota_cost).
	`CREATE TABLE IF NOT EXISTS storage_objects (
		object_key VARCHAR(255) PRIMARY KEY,
		client_id BIGINT NOT NULL,
		size_bytes BIGINT NOT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		KEY ix_storage_client (client_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS storage_packs (
		id INT AUTO_INCREMENT PRIMARY KEY,
		size_mb INT UNSIGNED NOT NULL,
		price_per_month BIGINT NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// online payments by QR code: one order is storage packs; status goes pending, paid, done or failed
	`CREATE TABLE IF NOT EXISTS payments (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		client_id BIGINT NOT NULL,
		order_id VARCHAR(64) NOT NULL,
		amount BIGINT NOT NULL,
		pack_id BIGINT NULL,
		pack_qty INT NOT NULL DEFAULT 0,
		status VARCHAR(16) NOT NULL DEFAULT 'pending',
		qr_string TEXT NULL,
		provider_ref VARCHAR(64) NOT NULL DEFAULT '',
		note VARCHAR(255) NOT NULL DEFAULT '',
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		paid_at DATETIME(3) NULL,
		UNIQUE KEY payments_order (order_id),
		KEY payments_client (client_id, created_at),
		KEY payments_status (status, created_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`ALTER TABLE payments ADD COLUMN IF NOT EXISTS checked_at DATETIME(3) NULL`,
	// months the order buys for the client's paid screens, 0 for none; and whether it was opened on Midtrans' test site
	`ALTER TABLE payments ADD COLUMN IF NOT EXISTS months INT NOT NULL DEFAULT 0`,
	// places of screen quota the order buys, for one month; 0 for none
	`ALTER TABLE payments ADD COLUMN IF NOT EXISTS screens INT NOT NULL DEFAULT 0`,
	`ALTER TABLE payments ADD COLUMN IF NOT EXISTS sandbox TINYINT(1) NOT NULL DEFAULT 0`,
	`CREATE TABLE IF NOT EXISTS payment_settings (
		id TINYINT UNSIGNED PRIMARY KEY,
		mode VARCHAR(12) NOT NULL,
		sandbox_key_enc TEXT NOT NULL,
		production_key_enc TEXT NOT NULL,
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// for the console reports: where a sign-up came from (the ref in its sign-up link), and each user's last sign-in
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS source VARCHAR(60) NOT NULL DEFAULT ''`,
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS last_login_at DATETIME(3) NULL`,
	// one row a day (Jakarta date), kept up to date through the day; past days cannot be rebuilt later
	`CREATE TABLE IF NOT EXISTS daily_stats (
		day DATE PRIMARY KEY,
		clients INT NOT NULL,
		live_clients INT NOT NULL,
		paying_clients INT NOT NULL,
		screens INT NOT NULL,
		paid_screens INT NOT NULL,
		seen_screens INT NOT NULL,
		run_rate BIGINT NOT NULL,
		wallet_owed BIGINT NOT NULL,
		storage_bytes BIGINT NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// the developer dealt with one reason on the call list; the note keeps what the client said
	`CREATE TABLE IF NOT EXISTS follow_ups (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		client_id BIGINT NOT NULL,
		reason VARCHAR(20) NOT NULL,
		note VARCHAR(500) NOT NULL DEFAULT '',
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		KEY ix_follow_up_client (client_id, created_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS storage_quota_mb INT NOT NULL DEFAULT 0`,
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS storage_quota_cost BIGINT NOT NULL DEFAULT 0`,
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS storage_quota_until DATETIME(3) NULL`,
	// when the client was last emailed that the wallet is too low (see low_balance.go)
	`ALTER TABLE clients ADD COLUMN IF NOT EXISTS low_balance_mail_at DATETIME(3) NULL`,
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS paid_until DATETIME(3) NULL`,
	// the grace month after a screen stops being free: it stays on until this time, then needs a paid month
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS grace_until DATETIME(3) NULL`,
	// what was paid (rupiah) for the time from paid_from to paid_until; a refund gives back the unused part.
	// paid_from is NULL for a screen paid before these columns were kept.
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS paid_from DATETIME(3) NULL`,
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS paid_amount BIGINT NOT NULL DEFAULT 0`,
	`CREATE TABLE IF NOT EXISTS price_tiers (
		from_screens INT NOT NULL PRIMARY KEY,
		price_per_month BIGINT NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// shortcut: no index on client_id, the code filters by it. Add an index when a client has many entries.
	`CREATE TABLE IF NOT EXISTS wallet_entries (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		client_id BIGINT NOT NULL,
		amount BIGINT NOT NULL,
		balance_after BIGINT NOT NULL,
		kind VARCHAR(20) NOT NULL,
		note VARCHAR(200) NOT NULL DEFAULT '',
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// contents belong to a group; the foreign key to the group is added in Migrate, after old rows move
	`CREATE TABLE IF NOT EXISTS contents (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		group_id BIGINT NOT NULL,
		name VARCHAR(100) NOT NULL,
		promo_title VARCHAR(200) NOT NULL DEFAULT '',
		price DECIMAL(14,2) NOT NULL,
		old_price DECIMAL(14,2) NOT NULL DEFAULT 0,
		currency CHAR(3) NOT NULL DEFAULT 'IDR',
		promo_start DATETIME NULL,
		promo_end DATETIME NULL,
		discount_percent DECIMAL(5,2) NOT NULL DEFAULT 0,
		picture_type VARCHAR(40) NOT NULL,
		picture_key VARCHAR(255) NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		KEY ix_content_group (group_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// databases made before the time part had DATE offer dates; a DATE becomes that day at midnight
	`ALTER TABLE contents MODIFY COLUMN promo_start DATETIME NULL, MODIFY COLUMN promo_end DATETIME NULL`,
	// existing rows become product promos that show the day only, in Jakarta time, with no banner settings
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS kind VARCHAR(10) NOT NULL DEFAULT 'promo'`,
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS caption VARCHAR(200) NOT NULL DEFAULT ''`,
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS show_time TINYINT(1) NOT NULL DEFAULT 0`,
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS time_zone VARCHAR(40) NOT NULL DEFAULT 'Asia/Jakarta'`,
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS banner_format VARCHAR(10) NOT NULL DEFAULT ''`,
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS banner_position VARCHAR(10) NOT NULL DEFAULT ''`,
	// older databases have station_id instead; moveContentsToGroups fills group_id from the screen, then drops station_id
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS group_id BIGINT NOT NULL DEFAULT 0`,
	`ALTER TABLE contents ADD INDEX IF NOT EXISTS ix_content_group (group_id)`,
	// older databases kept the picture bytes in contents; dropPictureBlob removes that column once every picture is in storage
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS picture_key VARCHAR(255) NULL`,
	`ALTER TABLE contents ADD INDEX IF NOT EXISTS ix_content_picture (picture_key)`,
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS youtube_id VARCHAR(11) NOT NULL DEFAULT ''`,
	// sections are the parts of a screen group; deleting the group deletes them. A promo with section 0 is in none.
	`CREATE TABLE IF NOT EXISTS sections (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		group_id BIGINT NOT NULL,
		name VARCHAR(100) NOT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		KEY ix_section_group (group_id),
		CONSTRAINT fk_section_group FOREIGN KEY (group_id) REFERENCES screen_groups (id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS section_id BIGINT NOT NULL DEFAULT 0`,
	// 0 shows every section of the screen's group
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS shown_section_id BIGINT NOT NULL DEFAULT 0`,
	// when a content shows, in the client's zone: days as a bit mask (bit 0 Monday), minutes after midnight (1440 = end of day)
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS show_days TINYINT UNSIGNED NOT NULL DEFAULT 127`,
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS show_from SMALLINT UNSIGNED NOT NULL DEFAULT 0`,
	`ALTER TABLE contents ADD COLUMN IF NOT EXISTS show_until SMALLINT UNSIGNED NOT NULL DEFAULT 1440`,
	// the last time a screen connected (see TouchScreen); NULL until its first connection
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS last_seen_at DATETIME(3) NULL`,
	// the one TV that shows the screen now (see one_tv.go)
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS tv_device VARCHAR(40) NOT NULL DEFAULT ''`,
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS tv_tab VARCHAR(40) NOT NULL DEFAULT ''`,
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS tv_held_at DATETIME(3) NULL`,
	`CREATE TABLE IF NOT EXISTS storage_settings (
		id TINYINT UNSIGNED PRIMARY KEY,
		endpoint VARCHAR(255) NOT NULL,
		region VARCHAR(40) NOT NULL,
		bucket VARCHAR(100) NOT NULL,
		access_key VARCHAR(128) NOT NULL,
		secret_enc TEXT NOT NULL,
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS signup_settings (
		id TINYINT UNSIGNED PRIMARY KEY,
		free_screens INT UNSIGNED NOT NULL,
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// storage settings live on the same one row: free storage per client and the largest video allowed, both in MB
	`ALTER TABLE signup_settings ADD COLUMN IF NOT EXISTS free_storage_mb INT UNSIGNED NOT NULL DEFAULT 1`,
	`ALTER TABLE signup_settings ADD COLUMN IF NOT EXISTS video_cap_mb INT UNSIGNED NOT NULL DEFAULT 500`,
	// the window on the public website that offers the free screens
	`ALTER TABLE signup_settings ADD COLUMN IF NOT EXISTS site_popup TINYINT(1) NOT NULL DEFAULT 1`,
	`CREATE TABLE IF NOT EXISTS mail_settings (
		id TINYINT UNSIGNED PRIMARY KEY,
		host VARCHAR(255) NOT NULL,
		port INT UNSIGNED NOT NULL,
		username VARCHAR(255) NOT NULL DEFAULT '',
		from_address VARCHAR(255) NOT NULL,
		password_enc TEXT NOT NULL,
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS dashboard_settings (
		id TINYINT UNSIGNED PRIMARY KEY,
		address VARCHAR(200) NOT NULL,
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS api_tokens (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		client_id BIGINT NOT NULL,
		name VARCHAR(100) NOT NULL,
		token_hash CHAR(64) NOT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		last_used_at DATETIME(3) NULL,
		UNIQUE KEY uq_api_token_hash (token_hash),
		KEY ix_api_token_client (client_id),
		CONSTRAINT fk_api_token_client FOREIGN KEY (client_id) REFERENCES clients (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// links that set a new password, sent by email to a client who forgot it (see password_reset.go)
	`CREATE TABLE IF NOT EXISTS password_resets (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		user_id BIGINT NOT NULL,
		token_hash CHAR(64) NOT NULL,
		expires_at DATETIME(3) NOT NULL,
		used_at DATETIME(3) NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		UNIQUE KEY uq_password_reset_token (token_hash),
		KEY ix_password_reset_user (user_id),
		KEY ix_password_reset_expires (expires_at),
		CONSTRAINT fk_password_reset_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// devices that sign in with a fingerprint, each tied to one web address (see passkeys.go)
	`CREATE TABLE IF NOT EXISTS passkeys (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		user_id BIGINT NOT NULL,
		host VARCHAR(190) NOT NULL,
		credential_id VARBINARY(1023) NOT NULL,
		name VARCHAR(60) NOT NULL,
		data MEDIUMTEXT NOT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		last_used_at DATETIME(3) NULL,
		UNIQUE KEY uq_passkey_credential (credential_id),
		KEY ix_passkey_user (user_id, host),
		CONSTRAINT fk_passkey_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// a short code that stands in for a screen's link while a TV is set up (see tv_code.go)
	`CREATE TABLE IF NOT EXISTS tv_codes (
		code CHAR(6) NOT NULL PRIMARY KEY,
		screen_id BIGINT NOT NULL,
		expires_at DATETIME(3) NOT NULL,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		KEY ix_tv_code_screen (screen_id),
		KEY ix_tv_code_expires (expires_at),
		CONSTRAINT fk_tv_code_screen FOREIGN KEY (screen_id) REFERENCES screens (id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// the short code in the QR link of a screen (see qr_scans.go); NULL until the screen first shows a QR code
	`ALTER TABLE screens ADD COLUMN IF NOT EXISTS qr_code CHAR(8) NULL`,
	`ALTER TABLE screens ADD UNIQUE INDEX IF NOT EXISTS uq_screen_qr_code (qr_code)`,
	// QR scans, counted per hour (UTC). No visitor details are kept: only the screen, its group and the kind of phone.
	// screen_id has no foreign key, so the group keeps its totals when a screen is deleted.
	`CREATE TABLE IF NOT EXISTS qr_scans (
		group_id BIGINT NOT NULL,
		hour DATETIME NOT NULL,
		screen_id BIGINT NOT NULL,
		phone VARCHAR(10) NOT NULL,
		scans INT UNSIGNED NOT NULL,
		PRIMARY KEY (group_id, hour, screen_id, phone),
		CONSTRAINT fk_qr_scans_group FOREIGN KEY (group_id) REFERENCES screen_groups (id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// what the screens showed (see shown.go), per day on the client's own clock. The kind and name are kept here too, so
	// the report still names a slide that was deleted; screen_id and content_id have no foreign key for the same reason.
	`CREATE TABLE IF NOT EXISTS content_shown (
		group_id BIGINT NOT NULL,
		day DATE NOT NULL,
		screen_id BIGINT NOT NULL,
		content_id BIGINT NOT NULL,
		kind VARCHAR(10) NOT NULL,
		name VARCHAR(200) NOT NULL,
		times INT UNSIGNED NOT NULL,
		seconds INT UNSIGNED NOT NULL,
		PRIMARY KEY (group_id, day, screen_id, content_id),
		CONSTRAINT fk_content_shown_group FOREIGN KEY (group_id) REFERENCES screen_groups (id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	// one row for each unbroken time a screen was connected (see markOnline)
	`CREATE TABLE IF NOT EXISTS screen_online (
		screen_id BIGINT NOT NULL,
		from_at DATETIME(3) NOT NULL,
		until_at DATETIME(3) NOT NULL,
		PRIMARY KEY (screen_id, from_at),
		CONSTRAINT fk_screen_online_screen FOREIGN KEY (screen_id) REFERENCES screens (id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
}

// renameOldNames moves a database made under the old "station" names to the "screen" names. It runs before the
// schema, or the schema would make empty screen tables beside the old ones. Each step does nothing once done.
func (s *Store) renameOldNames(ctx context.Context) error {
	if err := s.renameTable(ctx, "stations", "screens"); err != nil {
		return err
	}
	if err := s.renameTable(ctx, "station_groups", "screen_groups"); err != nil {
		return err
	}
	for _, step := range []struct{ check, stmt string }{
		{`SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'screens' AND COLUMN_NAME = 'station_key'`,
			"ALTER TABLE screens CHANGE COLUMN station_key screen_key CHAR(32) NOT NULL"},
		{`SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'screens' AND INDEX_NAME = 'uq_station_key'`,
			"ALTER TABLE screens DROP INDEX uq_station_key, ADD UNIQUE KEY uq_screen_key (screen_key)"},
		// Migrate adds the group link back under the new name, after the rows have their group
		{`SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'screens' AND CONSTRAINT_NAME = 'fk_station_group'`,
			"ALTER TABLE screens DROP FOREIGN KEY fk_station_group"},
	} {
		var n int
		if err := s.db.QueryRowContext(ctx, step.check).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		if _, err := s.db.ExecContext(ctx, step.stmt); err != nil {
			return err
		}
	}
	return nil
}

// renameTable renames a table only when the old name is there and the new name is not. Both names at once is an
// error, so no rows are moved or lost.
func (s *Store) renameTable(ctx context.Context, from, to string) error {
	var oldN, newN int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?`, from).Scan(&oldN); err != nil {
		return err
	}
	if oldN == 0 {
		return nil
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?`, to).Scan(&newN); err != nil {
		return err
	}
	if newN > 0 {
		return fmt.Errorf("both tables %s and %s exist; move the rows by hand before starting again", from, to)
	}
	_, err := s.db.ExecContext(ctx, "RENAME TABLE `"+from+"` TO `"+to+"`")
	return err
}

// Migrate creates and updates the tables. Safe to run on every start.
func (s *Store) Migrate(ctx context.Context) error {
	if err := s.renameOldNames(ctx); err != nil {
		return err
	}
	for _, stmt := range schema {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	if err := s.dropPictureBlob(ctx); err != nil {
		return err
	}
	if err := s.dropConnections(ctx); err != nil {
		return err
	}
	// screen slots are no longer sold; their columns go once they hold nothing
	for _, c := range []struct{ table, column, used string }{
		{"clients", "screen_quota", "screen_quota <> 0"},
		{"clients", "screen_quota_until", "screen_quota_until IS NOT NULL"},
		{"payments", "slots", "slots <> 0"},
	} {
		if err := s.dropUnusedColumn(ctx, c.table, c.column, c.used); err != nil {
			return err
		}
	}
	if err := s.adoptOldRows(ctx); err != nil {
		return err
	}
	if err := s.moveToDefaultGroups(ctx); err != nil {
		return err
	}
	if err := s.moveContentsToGroups(ctx); err != nil {
		return err
	}
	if err := s.replaceRetiredTemplates(ctx); err != nil {
		return err
	}
	// Added last: the rows with group 0 must have their group first.
	for _, stmt := range []string{
		`ALTER TABLE screens ADD CONSTRAINT fk_screen_group FOREIGN KEY IF NOT EXISTS (group_id) REFERENCES screen_groups (id)`,
		`ALTER TABLE contents ADD CONSTRAINT fk_content_group FOREIGN KEY IF NOT EXISTS (group_id) REFERENCES screen_groups (id)`,
		// a paid place that no screen uses yet has no group (see screen_quota.go)
		`ALTER TABLE screens MODIFY COLUMN group_id BIGINT NULL DEFAULT 0`,
	} {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// moveContentsToGroups gives each content its screen's group, then drops the screen link. Contents already have a
// group are not touched. Once station_id is gone, this does nothing.
func (s *Store) moveContentsToGroups(ctx context.Context) error {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contents' AND COLUMN_NAME = 'station_id'`).Scan(&n)
	if err != nil || n == 0 {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE contents k JOIN screens st ON st.id = k.station_id SET k.group_id = st.group_id WHERE k.group_id = 0`); err != nil {
		return err
	}
	// MariaDB may have named the link itself, so its name is looked up first (as in dropConnections)
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT CONSTRAINT_NAME FROM information_schema.KEY_COLUMN_USAGE WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contents' AND COLUMN_NAME = 'station_id' AND REFERENCED_TABLE_NAME IS NOT NULL`)
	if err != nil {
		return err
	}
	var links []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		links = append(links, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, name := range links {
		// the name comes from the catalog; quote it as one identifier
		stmt := "ALTER TABLE contents DROP FOREIGN KEY `" + strings.ReplaceAll(name, "`", "``") + "`"
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(ctx, `ALTER TABLE contents DROP COLUMN IF EXISTS station_id`)
	return err
}

// dropPictureBlob removes the old picture column, which held the picture bytes, once every picture is in storage
// (picture_key set). Until then the column stays, nullable, so new contents can still be saved, and the old bytes are
// kept, not lost. Once the column is gone, this does nothing.
func (s *Store) dropPictureBlob(ctx context.Context) error {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'contents' AND COLUMN_NAME = 'picture'`).Scan(&n)
	if err != nil || n == 0 {
		return err
	}
	var pending int
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM contents WHERE picture IS NOT NULL AND picture_key IS NULL`).Scan(&pending)
	if err != nil {
		return err
	}
	if pending > 0 {
		// Those contents show no picture until they are uploaded again. Warn at every start until then.
		log.Printf("contents: %d picture(s) are kept only in the database and show no picture until uploaded again", pending)
		_, err = s.db.ExecContext(ctx, `ALTER TABLE contents MODIFY picture MEDIUMBLOB NULL`)
		return err
	}
	_, err = s.db.ExecContext(ctx, `ALTER TABLE contents DROP COLUMN IF EXISTS picture`)
	return err
}

// retiredTemplates are looks that were taken out, each with the look that takes its place. It has the same number of
// sections, so the group's picks still fit. A screen on a look the player does not have would show only a message.
var retiredTemplates = map[string]string{
	"cover": "classic", "coin-flip": "classic", "front-page": "classic", "comic": "classic", "receipt": "classic",
	"big-number": "classic", "aurora": "classic", "pill": "classic",
	"film-strip":  "two-stack",
	"stamp-sheet": "three-big-left", "classifieds": "three-columns", "riso-print": "three-columns",
}

// replaceRetiredTemplates moves groups and screens off the looks that were taken out. It matches nothing once done.
func (s *Store) replaceRetiredTemplates(ctx context.Context) error {
	for old, now := range retiredTemplates {
		for _, table := range []string{"screen_groups", "screens"} {
			if _, err := s.db.ExecContext(ctx, `UPDATE `+table+` SET template = ? WHERE template = ?`, now, old); err != nil {
				return err
			}
		}
	}
	return nil
}

// dropUnusedColumn drops an old column when no row uses it. used is the SQL test for a row that does. A column that still
// holds data (such as a record of what a client paid for) is kept, with a warning at every start. The names are constants.
func (s *Store) dropUnusedColumn(ctx context.Context, table, column, used string) error {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`, table, column).Scan(&n)
	if err != nil || n == 0 {
		return err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table+` WHERE `+used).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		log.Printf("%s.%s: old column kept, %d row(s) still hold data", table, column, n)
		return nil
	}
	_, err = s.db.ExecContext(ctx, `ALTER TABLE `+table+` DROP COLUMN IF EXISTS `+column)
	return err
}

// dropConnections removes the old link from screens to connections, then the connections table. MariaDB may have
// named the link itself, so its name is looked up first. Once connection_id is gone, this does nothing.
func (s *Store) dropConnections(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT CONSTRAINT_NAME FROM information_schema.KEY_COLUMN_USAGE WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'screens' AND COLUMN_NAME = 'connection_id' AND REFERENCED_TABLE_NAME IS NOT NULL`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var links []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		links = append(links, name)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, name := range links {
		// the name comes from the catalog; quote it as one identifier
		stmt := "ALTER TABLE screens DROP FOREIGN KEY `" + strings.ReplaceAll(name, "`", "``") + "`"
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	for _, stmt := range []string{
		`ALTER TABLE screens DROP COLUMN IF EXISTS connection_id`,
		`DROP TABLE IF EXISTS connections`,
	} {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// adoptOldRows gives screens from before clients existed to a first client, "Test client".
func (s *Store) adoptOldRows(ctx context.Context) error {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM screens WHERE client_id = 0`).Scan(&n)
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
		_, err = tx.ExecContext(ctx, `UPDATE screens SET client_id = ? WHERE client_id = 0`, id)
		return err
	})
}

// moveToDefaultGroups gives each client's screens that have no group a group called "Default".
// Screens that already have a group are not touched, so a second run does nothing.
func (s *Store) moveToDefaultGroups(ctx context.Context) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO screen_groups (client_id, name) SELECT DISTINCT client_id, 'Default' FROM screens WHERE group_id = 0`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE screens s SET s.group_id = (SELECT g.id FROM screen_groups g WHERE g.client_id = s.client_id AND g.name = 'Default' ORDER BY g.id LIMIT 1) WHERE s.group_id = 0`)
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

// hasMySQLError reports whether a database error has the given MariaDB error number.
func hasMySQLError(err error, number uint16) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == number
}

// oneRow returns ErrNotFound when a change touched no row.
func oneRow(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ---- users and clients ----

const userSelect = `SELECT u.id, u.email, u.password_hash, u.role, COALESCE(u.client_id, 0), COALESCE(c.active, 1), u.email_verified, u.password_changed_at, u.client_role FROM users u LEFT JOIN clients c ON c.id = u.client_id`

func scanUser(row scanner) (User, error) {
	var u User
	var changed sql.NullTime
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.ClientID, &u.ClientActive, &u.Verified, &changed, &u.ClientRole)
	if changed.Valid {
		at := changed.Time
		u.PasswordChangedAt = &at
	}
	return u, notFound(err)
}

// passwordChangeTime is the moment a password change is recorded. It uses the app clock, the same
// clock the sign-in tokens use, and drops sub-millisecond digits so the two compare exactly.
func passwordChangeTime() time.Time {
	return time.Now().Truncate(time.Millisecond)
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
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, password_changed_at = ? WHERE id = ?`, passwordHash, passwordChangeTime(), userID); err != nil {
			return err
		}
		// a reset link sent before this change must not be able to undo it
		return closePasswordResets(ctx, tx, userID)
	})
}

func (s *Store) CreateDeveloper(ctx context.Context, email, passwordHash string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO users (email, password_hash, role) VALUES (?, ?, 'developer')`, email, passwordHash)
	if hasMySQLError(err, 1062) {
		return ErrEmailTaken
	}
	return err
}

const clientSelect = `SELECT c.id, c.name, c.active, COALESCE(u.email, ''),
	(SELECT COUNT(*) FROM screen_groups g WHERE g.client_id = c.id),
	(SELECT COUNT(*) FROM screens y WHERE y.client_id = c.id AND y.group_id IS NOT NULL),
	c.created_at, c.updated_at, c.time_zone
	FROM clients c LEFT JOIN users u ON u.id = (SELECT MIN(o.id) FROM users o WHERE o.client_id = c.id AND o.client_role = 'owner')`

func scanClient(row scanner) (Client, error) {
	var c Client
	err := row.Scan(&c.ID, &c.Name, &c.Active, &c.Email, &c.GroupCount, &c.ScreenCount, &c.CreatedAt, &c.UpdatedAt, &c.TimeZone)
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
	if hasMySQLError(err, 1062) {
		return 0, ErrEmailTaken
	}
	return id, err
}

func (s *Store) UpdateClient(ctx context.Context, id int64, name string, active bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE clients SET name = ?, active = ? WHERE id = ?`, name, active, id)
	return err
}

// SaveClient saves only the fields that are not nil: name, on or off switch, time zone and sign-in email. A field
// left nil keeps the value in the database at the moment of the save, not a value read earlier, so two saves at the
// same time cannot write back an older value of a field that neither of them changed. It all commits together, so a
// taken email leaves the name and zone as they were.
func (s *Store) SaveClient(ctx context.Context, id int64, name *string, active *bool, zone, email *string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		// The client row first, then the owner's sign-in row. Team role changes (SetMemberRole) lock in the same order,
		// so the two cannot deadlock. Sign-up (register.go) takes the sign-in row first; that path is a known limit.
		var curName, curZone string
		var curActive bool
		err := tx.QueryRowContext(ctx, `SELECT name, active, time_zone FROM clients WHERE id = ? FOR UPDATE`, id).Scan(&curName, &curActive, &curZone)
		if err != nil {
			return notFound(err)
		}
		if email != nil {
			if err := changeOwnerEmail(ctx, tx, id, *email); err != nil {
				return err
			}
		}
		if name != nil {
			curName = *name
		}
		if active != nil {
			curActive = *active
		}
		if zone != nil {
			curZone = *zone
		}
		_, err = tx.ExecContext(ctx, `UPDATE clients SET name = ?, active = ?, time_zone = ? WHERE id = ?`, curName, curActive, curZone, id)
		return err
	})
}

// changeOwnerEmail sets the owner's sign-in email and keeps the password. The developer makes the change, so the new
// email counts as confirmed, open confirm links stop, and a reset link sent to the old email stops too.
func changeOwnerEmail(ctx context.Context, tx *sql.Tx, clientID int64, email string) error {
	var id int64
	var current string
	err := tx.QueryRowContext(ctx, `SELECT id, email FROM users WHERE client_id = ? AND client_role = 'owner' ORDER BY id LIMIT 1 FOR UPDATE`, clientID).Scan(&id, &current)
	if errors.Is(err, sql.ErrNoRows) {
		if email == "" {
			return nil
		}
		return ErrNoSignIn
	}
	if err != nil {
		return err
	}
	if email == current {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET email = ?, email_verified = 1 WHERE id = ?`, email, id); err != nil {
		if hasMySQLError(err, 1062) {
			return ErrEmailTaken
		}
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE email_checks SET used_at = NOW(3) WHERE user_id = ? AND used_at IS NULL`, id); err != nil {
		return err
	}
	return closePasswordResets(ctx, tx, id)
}

// SetClientLogin sets the client's sign-in email and password. It creates the sign-in when there is none.
func (s *Store) SetClientLogin(ctx context.Context, clientID int64, email, passwordHash string) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var id int64
		// the developer sets the owner's sign-in only; team sign-ins are changed by the owner in the dashboard
		err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE client_id = ? AND client_role = 'owner' ORDER BY id LIMIT 1 FOR UPDATE`, clientID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO users (email, password_hash, role, client_id) VALUES (?, ?, 'client', ?)`, email, passwordHash, clientID)
			return err
		}
		if err != nil {
			return err
		}
		// The developer sets this sign-in, so the email counts as confirmed and any open confirm link is cancelled.
		_, err = tx.ExecContext(ctx, `UPDATE users SET email = ?, password_hash = ?, password_changed_at = ?, email_verified = 1 WHERE id = ?`, email, passwordHash, passwordChangeTime(), id)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE email_checks SET used_at = NOW(3) WHERE user_id = ? AND used_at IS NULL`, id); err != nil {
			return err
		}
		// a reset link sent to the old email must not be able to take the sign-in back
		return closePasswordResets(ctx, tx, id)
	})
	if hasMySQLError(err, 1062) {
		return ErrEmailTaken
	}
	return err
}

// ---- screen groups (always inside one client) ----

const groupSelect = `SELECT g.id, g.client_id, g.name, g.template, g.slide_seconds, g.refresh_seconds, g.items_per_page, g.news, g.color, g.background_color, g.footer_text_color, g.logo_side, g.logo_key, g.split_left, g.split_right, g.split_third, g.qr_enabled, g.qr_url, g.event, g.youtube_sound, (SELECT COUNT(*) FROM screens s WHERE s.group_id = g.id), (SELECT COUNT(*) FROM contents k WHERE k.group_id = g.id), g.created_at, g.updated_at FROM screen_groups g`

func scanGroup(row scanner) (Group, error) {
	var g Group
	err := row.Scan(&g.ID, &g.ClientID, &g.Name, &g.Template, &g.SlideSeconds, &g.RefreshSeconds, &g.ItemsPerPage, &g.News, &g.Color, &g.BackgroundColor, &g.FooterTextColor, &g.LogoSide, &g.LogoKey, &g.SplitLeft, &g.SplitRight, &g.SplitThird, &g.QREnabled, &g.QRURL, &g.Event, &g.YouTubeSound, &g.ScreenCount, &g.ContentCount, &g.CreatedAt, &g.UpdatedAt)
	return g, err
}

func (s *Store) ListGroups(ctx context.Context, clientID int64) ([]Group, error) {
	rows, err := s.db.QueryContext(ctx, groupSelect+` WHERE g.client_id = ? ORDER BY g.name, g.id`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Group
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// GetGroup returns ErrNotFound for another client's group too.
func (s *Store) GetGroup(ctx context.Context, clientID, id int64) (Group, error) {
	g, err := scanGroup(s.db.QueryRowContext(ctx, groupSelect+` WHERE g.id = ? AND g.client_id = ?`, id, clientID))
	return g, notFound(err)
}

// SaveGroup inserts when ID is 0, and updates otherwise. Updates only touch the client's own rows.
func (s *Store) SaveGroup(ctx context.Context, g *Group) error {
	if g.ID == 0 {
		res, err := s.db.ExecContext(ctx,
			`INSERT INTO screen_groups (client_id, name, template, slide_seconds, refresh_seconds, items_per_page, news, color, background_color, footer_text_color, logo_side, split_left, split_right, split_third, qr_enabled, qr_url, event, youtube_sound) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			g.ClientID, g.Name, g.Template, g.SlideSeconds, g.RefreshSeconds, g.ItemsPerPage, g.News, g.Color, g.BackgroundColor, g.FooterTextColor, g.LogoSide, g.SplitLeft, g.SplitRight, g.SplitThird, g.QREnabled, g.QRURL, g.Event, g.YouTubeSound)
		if err != nil {
			return err
		}
		g.ID, err = res.LastInsertId()
		return err
	}
	// the logo is not written here: SetGroupLogo owns it
	_, err := s.db.ExecContext(ctx,
		`UPDATE screen_groups SET name = ?, template = ?, slide_seconds = ?, refresh_seconds = ?, items_per_page = ?, news = ?, color = ?, background_color = ?, footer_text_color = ?, logo_side = ?, split_left = ?, split_right = ?, split_third = ?, qr_enabled = ?, qr_url = ?, event = ?, youtube_sound = ? WHERE id = ? AND client_id = ?`,
		g.Name, g.Template, g.SlideSeconds, g.RefreshSeconds, g.ItemsPerPage, g.News, g.Color, g.BackgroundColor, g.FooterTextColor, g.LogoSide, g.SplitLeft, g.SplitRight, g.SplitThird, g.QREnabled, g.QRURL, g.Event, g.YouTubeSound, g.ID, g.ClientID)
	return err
}

// SetGroupLogo saves the group's logo key, or clears it when key is "". It returns the key the group had before, so the
// caller can delete that object once the change is committed. Another client's group is ErrNotFound.
func (s *Store) SetGroupLogo(ctx context.Context, clientID, id int64, key string) (string, error) {
	var old string
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `SELECT logo_key FROM screen_groups WHERE id = ? AND client_id = ? FOR UPDATE`, id, clientID).Scan(&old); err != nil {
			return notFound(err)
		}
		_, err := tx.ExecContext(ctx, `UPDATE screen_groups SET logo_key = ? WHERE id = ? AND client_id = ?`, key, id, clientID)
		return err
	})
	return old, err
}

// DeleteGroup removes a group and its contents. It returns the picture keys of those contents, read in the same
// transaction, so the caller can delete the objects after the commit. It returns ErrInUse while screens still use the group.
func (s *Store) DeleteGroup(ctx context.Context, clientID, id int64) ([]string, error) {
	var keys []string
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var found int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM screen_groups WHERE id = ? AND client_id = ? FOR UPDATE`, id, clientID).Scan(&found); err != nil {
			return notFound(err)
		}
		var err error
		if keys, err = groupKeys(ctx, tx, id); err != nil {
			return err
		}
		var logo string
		if err := tx.QueryRowContext(ctx, `SELECT logo_key FROM screen_groups WHERE id = ?`, id).Scan(&logo); err != nil {
			return err
		}
		if logo != "" {
			keys = append(keys, logo)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM contents WHERE group_id = ?`, id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM screen_groups WHERE id = ? AND client_id = ?`, id, clientID)
		if hasMySQLError(err, 1451) {
			return ErrInUse
		}
		return err
	})
	return keys, err
}

// groupKeys reads the picture keys of a group's contents, locked for the delete that follows.
func groupKeys(ctx context.Context, tx *sql.Tx, groupID int64) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT picture_key FROM contents WHERE group_id = ? AND picture_key IS NOT NULL FOR UPDATE`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}

// ---- screens (always inside one client) ----

// screenSelect gives the screen's effective timing and layout: the group's when the screen uses group settings,
// otherwise its own. The screen keeps its own values, so switching the setting off brings them back.
var screenSelect = `SELECT s.id, s.client_id, cl.active, cl.time_zone, s.name, s.width, s.height, s.group_id, g.name, s.use_group_settings,
s.template, s.slide_seconds, s.refresh_seconds, s.items_per_page,
IF(s.use_group_settings, g.template, s.template), IF(s.use_group_settings, g.slide_seconds, s.slide_seconds),
IF(s.use_group_settings, g.refresh_seconds, s.refresh_seconds), IF(s.use_group_settings, g.items_per_page, s.items_per_page),
s.screen_key, (SELECT COUNT(*) FROM contents k WHERE k.group_id = s.group_id), s.created_at, s.updated_at, s.shown_section_id,
g.news, g.color, g.background_color, g.footer_text_color, g.logo_side, g.logo_key, g.split_left, g.split_right, g.split_third, g.qr_enabled, g.qr_url, g.event, g.youtube_sound,
(cl.billed = 0 OR ` + freeCond("s") + ` OR COALESCE(s.paid_until > NOW(3), FALSE) OR COALESCE(s.grace_until > NOW(3), FALSE)), s.last_seen_at, COALESCE(s.qr_code, '')
FROM screens s JOIN screen_groups g ON g.id = s.group_id JOIN clients cl ON cl.id = s.client_id`

func scanScreen(row scanner) (Screen, error) {
	var st Screen
	err := row.Scan(&st.ID, &st.ClientID, &st.ClientActive, &st.ClientTimeZone, &st.Name, &st.Width, &st.Height, &st.GroupID, &st.GroupName, &st.UseGroupSettings,
		&st.OwnTemplate, &st.OwnSlideSeconds, &st.OwnRefreshSeconds, &st.OwnItemsPerPage,
		&st.Template, &st.SlideSeconds, &st.RefreshSeconds, &st.ItemsPerPage, &st.Key, &st.ContentCount, &st.CreatedAt, &st.UpdatedAt, &st.ShownSectionID,
		&st.News, &st.Color, &st.BackgroundColor, &st.FooterTextColor, &st.LogoSide, &st.LogoKey, &st.SplitLeft, &st.SplitRight, &st.SplitThird, &st.QREnabled, &st.QRURL, &st.Event, &st.YouTubeSound, &st.Paid, &st.LastSeenAt, &st.QRCode)
	return st, err
}

func (s *Store) ListScreens(ctx context.Context, clientID int64) ([]Screen, error) {
	rows, err := s.db.QueryContext(ctx, screenSelect+` WHERE s.client_id = ? ORDER BY s.name, s.id`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Screen
	for rows.Next() {
		st, err := scanScreen(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// GetScreen returns ErrNotFound for another client's screen too.
func (s *Store) GetScreen(ctx context.Context, clientID, id int64) (Screen, error) {
	st, err := scanScreen(s.db.QueryRowContext(ctx, screenSelect+` WHERE s.id = ? AND s.client_id = ?`, id, clientID))
	return st, notFound(err)
}

// GetScreenByKey is for screens. The key in the address is the only access.
func (s *Store) GetScreenByKey(ctx context.Context, key string) (Screen, error) {
	st, err := scanScreen(s.db.QueryRowContext(ctx, screenSelect+` WHERE s.screen_key = ?`, key))
	return st, notFound(err)
}

// SaveScreen inserts when ID is 0 (Key and ClientID must be set). Updates never change the key or owner.
// A new screen made by a client goes through AddScreen.
func (s *Store) SaveScreen(ctx context.Context, st *Screen) error {
	if st.ID == 0 {
		return insertScreen(ctx, s.db, st)
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE screens SET name = ?, template = ?, width = ?, height = ?, group_id = ?, slide_seconds = ?, refresh_seconds = ?, items_per_page = ?, use_group_settings = ?, shown_section_id = ? WHERE id = ? AND client_id = ?`,
		st.Name, st.Template, st.Width, st.Height, st.GroupID, st.SlideSeconds, st.RefreshSeconds, st.ItemsPerPage, st.UseGroupSettings, st.ShownSectionID, st.ID, st.ClientID)
	return err
}

func (s *Store) SetScreenKey(ctx context.Context, clientID, id int64, key string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE screens SET screen_key = ?, tv_held_at = NULL WHERE id = ? AND client_id = ?`, key, id, clientID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err
		}
		// a new key shuts the old link, so a TV code made for the old link goes too
		_, err = tx.ExecContext(ctx, `DELETE FROM tv_codes WHERE screen_id = ?`, id)
		return err
	})
}

// DeleteScreen removes a screen. Its group's contents stay: other screens in the group still show them.
func (s *Store) DeleteScreen(ctx context.Context, clientID, id int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		billed, _, err := lockClient(ctx, tx, clientID)
		if err != nil {
			return err
		}
		before, err := freeStateIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM screens WHERE id = ? AND client_id = ?`, id, clientID); err != nil {
			return err
		}
		// the oldest billable screen may now be free, so the settle rule runs for the client
		after, err := freeStateIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		return settleFreeChange(ctx, tx, clientID, billed, before, after)
	})
}

// CountScreensByTemplate counts a client's screens by the template each one shows (its group's, when it uses group settings).
func (s *Store) CountScreensByTemplate(ctx context.Context, clientID int64) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT t.template, COUNT(*) FROM (SELECT IF(s.use_group_settings, g.template, s.template) AS template FROM screens s JOIN screen_groups g ON g.id = s.group_id WHERE s.client_id = ?) t GROUP BY t.template`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var template string
		var n int
		if err := rows.Scan(&template, &n); err != nil {
			return nil, err
		}
		out[template] = n
	}
	return out, rows.Err()
}

// ---- contents (a screen group's promo slides, shown on every screen in the group) ----

// contentSelect leaves out the picture itself, which is in storage. The picture key is included.
const contentSelect = `SELECT k.id, k.group_id, k.section_id, k.kind, k.name, k.promo_title, k.caption, k.price, k.old_price, k.currency, k.promo_start, k.promo_end, k.show_time, k.time_zone, k.discount_percent, k.banner_format, k.banner_position, k.show_days, k.show_from, k.show_until, COALESCE(k.picture_key, ''), (k.picture_type LIKE 'video/%'), k.youtube_id, k.created_at, k.updated_at FROM contents k`

func scanContent(row scanner) (Content, error) {
	var c Content
	err := row.Scan(&c.ID, &c.GroupID, &c.SectionID, &c.Kind, &c.Name, &c.PromoTitle, &c.Caption, &c.Price, &c.OldPrice, &c.Currency, &c.PromoStart, &c.PromoEnd, &c.ShowTime, &c.TimeZone, &c.DiscountPercent, &c.BannerFormat, &c.BannerPosition, &c.ShowDays, &c.ShowFrom, &c.ShowUntil, &c.PictureKey, &c.PictureIsVideo, &c.YouTubeID, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// ListContents returns a group's contents, oldest first.
func (s *Store) ListContents(ctx context.Context, groupID int64) ([]Content, error) {
	rows, err := s.db.QueryContext(ctx, contentSelect+` WHERE k.group_id = ? ORDER BY k.created_at, k.id`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Content
	for rows.Next() {
		c, err := scanContent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetContent returns ErrNotFound for a content of another client too.
func (s *Store) GetContent(ctx context.Context, clientID, id int64) (Content, error) {
	c, err := scanContent(s.db.QueryRowContext(ctx, contentSelect+` JOIN screen_groups g ON g.id = k.group_id WHERE k.id = ? AND g.client_id = ?`, id, clientID))
	return c, notFound(err)
}

// SaveContent inserts when ID is 0 (GroupID and pic must be set) and updates otherwise. A nil pic keeps the saved picture.
// On an update it returns the picture key the content had before the change, read in the same transaction. The caller
// deletes that object after the commit. On an insert it returns "".
func (s *Store) SaveContent(ctx context.Context, c *Content, pic *Picture) (string, error) {
	var picType, picKey any // nil is stored as NULL, so COALESCE keeps the saved picture on update
	if pic != nil {
		picType, picKey = pic.Type, pic.Key
	}
	if c.ID == 0 {
		res, err := s.db.ExecContext(ctx,
			`INSERT INTO contents (group_id, section_id, kind, name, promo_title, caption, price, old_price, currency, promo_start, promo_end, show_time, time_zone, discount_percent, banner_format, banner_position, show_days, show_from, show_until, picture_type, picture_key, youtube_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, COALESCE(?, ''), ?, ?)`,
			c.GroupID, c.SectionID, c.Kind, c.Name, c.PromoTitle, c.Caption, c.Price, c.OldPrice, c.Currency, c.PromoStart, c.PromoEnd, c.ShowTime, c.TimeZone, c.DiscountPercent, c.BannerFormat, c.BannerPosition, c.ShowDays, c.ShowFrom, c.ShowUntil, picType, picKey, c.YouTubeID)
		if err != nil {
			return "", err
		}
		c.ID, err = res.LastInsertId()
		return "", err
	}
	var old string
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT COALESCE(picture_key, '') FROM contents WHERE id = ? AND group_id = ? FOR UPDATE`, c.ID, c.GroupID).Scan(&old)
		if err != nil {
			return notFound(err)
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE contents SET section_id = ?, name = ?, promo_title = ?, caption = ?, price = ?, old_price = ?, currency = ?, promo_start = ?, promo_end = ?, show_time = ?, time_zone = ?, discount_percent = ?, banner_format = ?, banner_position = ?, show_days = ?, show_from = ?, show_until = ?, picture_type = COALESCE(?, picture_type), picture_key = COALESCE(?, picture_key), youtube_id = ? WHERE id = ? AND group_id = ?`,
			c.SectionID, c.Name, c.PromoTitle, c.Caption, c.Price, c.OldPrice, c.Currency, c.PromoStart, c.PromoEnd, c.ShowTime, c.TimeZone, c.DiscountPercent, c.BannerFormat, c.BannerPosition, c.ShowDays, c.ShowFrom, c.ShowUntil, picType, picKey, c.YouTubeID, c.ID, c.GroupID)
		return err
	})
	return old, err
}

// DeleteContent removes a content of the client's groups. It returns the content's picture key, read in the same
// transaction, so the caller can delete the object after the commit. Another client's content is ErrNotFound.
func (s *Store) DeleteContent(ctx context.Context, clientID, id int64) (string, error) {
	var key string
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		// Lock the group first, the same order as DeleteGroup, so the two cannot deadlock.
		var gid int64
		if err := tx.QueryRowContext(ctx, `SELECT k.group_id FROM contents k JOIN screen_groups g ON g.id = k.group_id WHERE k.id = ? AND g.client_id = ?`, id, clientID).Scan(&gid); err != nil {
			return notFound(err)
		}
		var locked int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM screen_groups WHERE id = ? FOR UPDATE`, gid).Scan(&locked); err != nil {
			return notFound(err)
		}
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(picture_key, '') FROM contents WHERE id = ? AND group_id = ? FOR UPDATE`, id, gid).Scan(&key); err != nil {
			return notFound(err)
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM contents WHERE id = ?`, id)
		return err
	})
	return key, err
}

// ContentPicture returns where a content's picture is kept, for one group. Another group's content is ErrNotFound.
// A content with no picture key has an empty Key.
func (s *Store) ContentPicture(ctx context.Context, groupID, id int64) (Picture, error) {
	var p Picture
	err := s.db.QueryRowContext(ctx, `SELECT picture_type, COALESCE(picture_key, '') FROM contents WHERE id = ? AND group_id = ?`, id, groupID).Scan(&p.Type, &p.Key)
	return p, notFound(err)
}

// PictureKeyInUse tells whether any content or group logo still uses a picture key.
func (s *Store) PictureKeyInUse(ctx context.Context, key string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM contents WHERE picture_key = ?) + (SELECT COUNT(*) FROM screen_groups WHERE logo_key = ?)`, key, key).Scan(&n)
	return n > 0, err
}

// ---- sections (the parts of one screen group) ----

const sectionSelect = `SELECT sec.id, sec.group_id, sec.name, (SELECT COUNT(*) FROM contents k WHERE k.section_id = sec.id), sec.created_at, sec.updated_at FROM sections sec`

func scanSection(row scanner) (Section, error) {
	var sec Section
	err := row.Scan(&sec.ID, &sec.GroupID, &sec.Name, &sec.ContentCount, &sec.CreatedAt, &sec.UpdatedAt)
	return sec, err
}

// ListSections returns a group's sections, oldest first.
func (s *Store) ListSections(ctx context.Context, groupID int64) ([]Section, error) {
	rows, err := s.db.QueryContext(ctx, sectionSelect+` WHERE sec.group_id = ? ORDER BY sec.id`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Section
	for rows.Next() {
		sec, err := scanSection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sec)
	}
	return out, rows.Err()
}

// GetSection returns ErrNotFound for another client's section too.
func (s *Store) GetSection(ctx context.Context, clientID, id int64) (Section, error) {
	sec, err := scanSection(s.db.QueryRowContext(ctx, sectionSelect+` JOIN screen_groups g ON g.id = sec.group_id WHERE sec.id = ? AND g.client_id = ?`, id, clientID))
	return sec, notFound(err)
}

// SaveSection inserts when ID is 0, and renames otherwise. The caller has checked that the client owns the group.
func (s *Store) SaveSection(ctx context.Context, sec *Section) error {
	if sec.ID == 0 {
		res, err := s.db.ExecContext(ctx, `INSERT INTO sections (group_id, name) VALUES (?, ?)`, sec.GroupID, sec.Name)
		if err != nil {
			return err
		}
		sec.ID, err = res.LastInsertId()
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE sections SET name = ? WHERE id = ?`, sec.Name, sec.ID)
	return err
}

// DeleteSection removes a section. Its promos stay in the group with no section, and a screen that showed only this
// section shows every section again. Another client's section is ErrNotFound.
func (s *Store) DeleteSection(ctx context.Context, clientID, id int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		// Lock the group first, the same order as DeleteContent and DeleteGroup, so they cannot deadlock.
		var gid int64
		if err := tx.QueryRowContext(ctx, `SELECT sec.group_id FROM sections sec JOIN screen_groups g ON g.id = sec.group_id WHERE sec.id = ? AND g.client_id = ?`, id, clientID).Scan(&gid); err != nil {
			return notFound(err)
		}
		var locked int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM screen_groups WHERE id = ? FOR UPDATE`, gid).Scan(&locked); err != nil {
			return notFound(err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE contents SET section_id = 0 WHERE section_id = ?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE screens SET shown_section_id = 0 WHERE shown_section_id = ?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE screen_groups SET split_left = IF(split_left = ?, 0, split_left), split_right = IF(split_right = ?, 0, split_right), split_third = IF(split_third = ?, 0, split_third) WHERE id = ?`, id, id, id, gid); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM sections WHERE id = ?`, id)
		return err
	})
}

// SetShownSection sets the one section a screen shows. 0 shows every section. The caller has checked that the
// section belongs to the screen's group.
func (s *Store) SetShownSection(ctx context.Context, clientID, screenID, sectionID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE screens SET shown_section_id = ? WHERE id = ? AND client_id = ?`, sectionID, screenID, clientID)
	return err
}

// ---- storage settings (one row: the Space that keeps promo pictures) ----

// GetStorageSettings returns the saved Space setup. ErrNotFound means none is saved yet.
func (s *Store) GetStorageSettings(ctx context.Context) (StorageSettings, error) {
	var v StorageSettings
	err := s.db.QueryRowContext(ctx, `SELECT endpoint, region, bucket, access_key, secret_enc, updated_at FROM storage_settings WHERE id = 1`).Scan(&v.Endpoint, &v.Region, &v.Bucket, &v.AccessKey, &v.SecretEnc, &v.UpdatedAt)
	return v, notFound(err)
}

// SaveStorageSettings replaces the one settings row. The caller has already encrypted the secret.
func (s *Store) SaveStorageSettings(ctx context.Context, v StorageSettings) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO storage_settings (id, endpoint, region, bucket, access_key, secret_enc) VALUES (1, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE endpoint = VALUES(endpoint), region = VALUES(region), bucket = VALUES(bucket), access_key = VALUES(access_key), secret_enc = VALUES(secret_enc)`,
		v.Endpoint, v.Region, v.Bucket, v.AccessKey, v.SecretEnc)
	return err
}

// execer is what an insert needs. Both *sql.DB and *sql.Tx have it.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// insertScreen adds a row. Group 0 makes a place of the screen quota that no screen uses yet (see screen_quota.go).
func insertScreen(ctx context.Context, ex execer, st *Screen) error {
	res, err := ex.ExecContext(ctx,
		`INSERT INTO screens (client_id, name, template, width, height, group_id, slide_seconds, refresh_seconds, items_per_page, use_group_settings, screen_key) VALUES (?, ?, ?, ?, ?, NULLIF(?, 0), ?, ?, ?, ?, ?)`,
		st.ClientID, st.Name, st.Template, st.Width, st.Height, st.GroupID, st.SlideSeconds, st.RefreshSeconds, st.ItemsPerPage, st.UseGroupSettings, st.Key)
	if err != nil {
		return err
	}
	st.ID, err = res.LastInsertId()
	return err
}

// defaultFreeScreens is how many screens are free for every client until the developer saves another number.
const defaultFreeScreens = 1

// GetFreeScreens returns how many screens are free for every client (the default, before any bonus).
func (s *Store) GetFreeScreens(ctx context.Context) (int, error) {
	return freeScreens(ctx, s.db)
}

// freeScreens reads the free screens count with the given query runner: the database, or a transaction.
func freeScreens(ctx context.Context, q rowQuerier) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT free_screens FROM signup_settings WHERE id = 1`).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultFreeScreens, nil
	}
	return n, err
}

// SitePopup tells whether the public website shows the window that offers the free screens. It does until it is turned off.
func (s *Store) SitePopup(ctx context.Context) (bool, error) {
	on := true
	err := s.db.QueryRowContext(ctx, `SELECT site_popup FROM signup_settings WHERE id = 1`).Scan(&on)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return on, err
}

// SaveSitePopup turns that window on or off.
func (s *Store) SaveSitePopup(ctx context.Context, on bool) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO signup_settings (id, free_screens, site_popup) VALUES (1, ?, ?) ON DUPLICATE KEY UPDATE site_popup = VALUES(site_popup)`, defaultFreeScreens, on)
	return err
}

// GetDashboardAddress returns the client dashboard web address the developer saved. ErrNotFound when none is saved.
func (s *Store) GetDashboardAddress(ctx context.Context) (string, error) {
	var v string
	err := s.db.QueryRowContext(ctx, `SELECT address FROM dashboard_settings WHERE id = 1`).Scan(&v)
	return v, notFound(err)
}

// SaveDashboardAddress replaces the one row. An empty address clears it.
func (s *Store) SaveDashboardAddress(ctx context.Context, address string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO dashboard_settings (id, address) VALUES (1, ?) ON DUPLICATE KEY UPDATE address = VALUES(address)`, address)
	return err
}

// GetMailSettings returns the saved mail server. ErrNotFound means none is saved yet.
func (s *Store) GetMailSettings(ctx context.Context) (MailSettings, error) {
	var v MailSettings
	err := s.db.QueryRowContext(ctx, `SELECT host, port, username, from_address, password_enc, updated_at FROM mail_settings WHERE id = 1`).Scan(&v.Host, &v.Port, &v.Username, &v.From, &v.PasswordEnc, &v.UpdatedAt)
	return v, notFound(err)
}

// SaveMailSettings replaces the one settings row. The caller has already encrypted the password.
func (s *Store) SaveMailSettings(ctx context.Context, v MailSettings) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO mail_settings (id, host, port, username, from_address, password_enc) VALUES (1, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE host = VALUES(host), port = VALUES(port), username = VALUES(username), from_address = VALUES(from_address), password_enc = VALUES(password_enc)`,
		v.Host, v.Port, v.Username, v.From, v.PasswordEnc)
	return err
}

// ---- client API tokens (always inside one client) ----

// tokenHash is what the database keeps of a token: its SHA-256 in hex. The token itself is never stored.
func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func scanAPIToken(row scanner) (APIToken, error) {
	var t APIToken
	err := row.Scan(&t.ID, &t.ClientID, &t.Name, &t.CreatedAt, &t.LastUsedAt)
	return t, err
}

func (s *Store) ListAPITokens(ctx context.Context, clientID int64) ([]APIToken, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, client_id, name, created_at, last_used_at FROM api_tokens WHERE client_id = ? ORDER BY created_at, id`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []APIToken
	for rows.Next() {
		t, err := scanAPIToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// CreateAPIToken stores the hash of token and returns the new row. The caller shows the token once, then forgets it.
func (s *Store) CreateAPIToken(ctx context.Context, clientID int64, name, token string) (APIToken, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO api_tokens (client_id, name, token_hash) VALUES (?, ?, ?)`, clientID, name, tokenHash(token))
	if err != nil {
		return APIToken{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return APIToken{}, err
	}
	return scanAPIToken(s.db.QueryRowContext(ctx, `SELECT id, client_id, name, created_at, last_used_at FROM api_tokens WHERE id = ?`, id))
}

// DeleteAPIToken revokes a token of the client. Another client's token is ErrNotFound.
func (s *Store) DeleteAPIToken(ctx context.Context, clientID, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM api_tokens WHERE id = ? AND client_id = ?`, id, clientID)
	if err != nil {
		return err
	}
	return oneRow(res)
}

// ClientByAPIToken finds the client that owns a token. An unknown token is ErrNotFound.
func (s *Store) ClientByAPIToken(ctx context.Context, token string) (APIClient, error) {
	var a APIClient
	err := s.db.QueryRowContext(ctx, `SELECT t.id, t.client_id, c.active FROM api_tokens t JOIN clients c ON c.id = t.client_id WHERE t.token_hash = ?`, tokenHash(token)).Scan(&a.TokenID, &a.ClientID, &a.ClientActive)
	return a, notFound(err)
}

// TouchAPIToken records that a token was just used.
func (s *Store) TouchAPIToken(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = CURRENT_TIMESTAMP(3) WHERE id = ?`, id)
	return err
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
