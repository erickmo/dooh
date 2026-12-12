package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// Config holds the settings read from environment variables.
type Config struct {
	Listen         string
	DatabaseDSN    string
	DeveloperEmail string // sign-in email for the first developer, used once when none exists
	AdminPassword  string // password for the first developer, used once when none exists
	ConsoleHost    string // web address of the developer console, for example console.example.com
	TrustProxy     bool   // true when a proxy sits in front of the server and sets X-Forwarded-For
	AppSecret      string
	CacheTTL       time.Duration
}

func Load() (Config, error) {
	c := Config{
		Listen:         getenv("LISTEN_ADDR", ":8080"),
		DatabaseDSN:    os.Getenv("DATABASE_DSN"),
		DeveloperEmail: os.Getenv("DEVELOPER_EMAIL"),
		AdminPassword:  os.Getenv("ADMIN_PASSWORD"),
		ConsoleHost:    os.Getenv("CONSOLE_HOST"),
		TrustProxy:     os.Getenv("TRUST_PROXY") == "true",
		AppSecret:      os.Getenv("APP_SECRET"),
	}
	ttl, err := time.ParseDuration(getenv("CACHE_TTL", "5m"))
	if err != nil {
		return c, fmt.Errorf("CACHE_TTL: %w", err)
	}
	c.CacheTTL = ttl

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
