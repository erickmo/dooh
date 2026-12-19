package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

// Config holds the settings read from environment variables.
type Config struct {
	Listen           string
	DatabaseDSN      string
	DeveloperEmail   string // sign-in email for the first developer, used once when none exists
	AdminPassword    string // password for the first developer, used once when none exists
	ConsoleHost      string // web address of the developer console, for example console.example.com
	TrustProxy       bool   // true when a proxy sits in front of the server and sets X-Forwarded-For
	AppSecret        string // signs sign-in tokens
	SMTPHost         string // mail server for sign-up confirm links; empty keeps sign-up closed
	SMTPPort         int
	SMTPUser         string
	SMTPPassword     string
	SMTPFrom         string
	DashboardURL     string // address of the client dashboard, used to build the confirm link
	RegisterLogLinks bool   // development only: write confirm links to the log instead of mailing them
}

func Load() (Config, error) {
	port, err := strconv.Atoi(getenv("SMTP_PORT", "587"))
	if err != nil {
		return Config{}, errors.New("SMTP_PORT must be a number")
	}
	c := Config{
		Listen:           getenv("LISTEN_ADDR", ":8080"),
		DatabaseDSN:      os.Getenv("DATABASE_DSN"),
		DeveloperEmail:   os.Getenv("DEVELOPER_EMAIL"),
		AdminPassword:    os.Getenv("ADMIN_PASSWORD"),
		ConsoleHost:      os.Getenv("CONSOLE_HOST"),
		TrustProxy:       os.Getenv("TRUST_PROXY") == "true",
		AppSecret:        os.Getenv("APP_SECRET"),
		SMTPHost:         os.Getenv("SMTP_HOST"),
		SMTPPort:         port,
		SMTPUser:         os.Getenv("SMTP_USER"),
		SMTPPassword:     os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:         os.Getenv("SMTP_FROM"),
		DashboardURL:     strings.TrimRight(os.Getenv("DASHBOARD_URL"), "/"),
		RegisterLogLinks: os.Getenv("REGISTER_LOG_LINKS") == "true",
	}

	switch {
	case c.DatabaseDSN == "":
		return c, errors.New("DATABASE_DSN is required")
	case len(c.AdminPassword) < 8:
		return c, errors.New("ADMIN_PASSWORD must be at least 8 characters")
	case len(c.AppSecret) < 32:
		return c, errors.New("APP_SECRET must be at least 32 characters")
	case c.SMTPHost != "" && (c.SMTPFrom == "" || c.DashboardURL == ""):
		return c, errors.New("SMTP_HOST needs SMTP_FROM and DASHBOARD_URL")
	case c.RegisterLogLinks && c.DashboardURL == "":
		return c, errors.New("REGISTER_LOG_LINKS needs DASHBOARD_URL")
	}
	return c, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
