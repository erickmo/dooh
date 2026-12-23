package config

import (
	"errors"
	"os"
)

// Config holds the settings read from environment variables. The mail server and the client dashboard address
// are set in the developer console, not here.
type Config struct {
	Listen           string
	DatabaseDSN      string
	DeveloperEmail   string // sign-in email for the first developer, used once when none exists
	AdminPassword    string // password for the first developer, used once when none exists
	ConsoleHost      string // web address of the developer console, for example console.example.com
	SiteHost         string // web address of the public website, for example example.com; its www. address works too
	TrustProxy       bool   // true when a proxy sits in front of the server and sets X-Forwarded-For
	AppSecret        string // signs sign-in tokens and seals saved secrets
	RegisterLogLinks bool   // development only: write confirm links to the log when no mail server is saved
	// online payment by QR code (Midtrans). With no server key, online payment is off and the buy dialog says so.
	MidtransServerKey  string // Midtrans server key: sandbox key on dev, live key only when the owner approves live
	MidtransProduction bool   // true sends payments to the live Midtrans site; false (default) uses the sandbox
}

func Load() (Config, error) {
	c := Config{
		Listen:             getenv("LISTEN_ADDR", ":8080"),
		DatabaseDSN:        os.Getenv("DATABASE_DSN"),
		DeveloperEmail:     os.Getenv("DEVELOPER_EMAIL"),
		AdminPassword:      os.Getenv("ADMIN_PASSWORD"),
		ConsoleHost:        os.Getenv("CONSOLE_HOST"),
		SiteHost:           os.Getenv("SITE_HOST"),
		TrustProxy:         os.Getenv("TRUST_PROXY") == "true",
		AppSecret:          os.Getenv("APP_SECRET"),
		RegisterLogLinks:   os.Getenv("REGISTER_LOG_LINKS") == "true",
		MidtransServerKey:  os.Getenv("MIDTRANS_SERVER_KEY"),
		MidtransProduction: os.Getenv("MIDTRANS_PRODUCTION") == "true",
	}

	switch {
	case c.DatabaseDSN == "":
		return c, errors.New("DATABASE_DSN is required")
	case len(c.AdminPassword) < 8:
		return c, errors.New("ADMIN_PASSWORD must be at least 8 characters")
	case len(c.AppSecret) < 32:
		return c, errors.New("APP_SECRET must be at least 32 characters")
	}
	return c, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
