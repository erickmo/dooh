package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"promodisplay/internal/auth"
	"promodisplay/internal/config"
	"promodisplay/internal/mail"
	"promodisplay/internal/secret"
	"promodisplay/internal/server"
	"promodisplay/internal/store"

	// The image has no zone files, so the time zone names clients choose are built in.
	_ "time/tzdata"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("stopped", "error", err)
		os.Exit(1)
	}
}

// ensureDeveloper creates the first developer, from DEVELOPER_EMAIL and ADMIN_PASSWORD, when none exists yet.
func ensureDeveloper(ctx context.Context, st *store.Store, cfg config.Config) error {
	has, err := st.HasDeveloper(ctx)
	if err != nil || has {
		return err
	}
	if cfg.DeveloperEmail == "" {
		return errors.New("DEVELOPER_EMAIL is needed to create the first developer")
	}
	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	return st.CreateDeveloper(ctx, strings.ToLower(strings.TrimSpace(cfg.DeveloperEmail)), hash)
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()

	st, err := store.Open(cfg.DatabaseDSN)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}
	if err := ensureDeveloper(ctx, st, cfg); err != nil {
		return err
	}

	box, err := secret.NewBox(cfg.AppSecret)
	if err != nil {
		return err
	}
	// Sign-up needs a way to send confirm links. With no mail server set, sign-up stays closed.
	var mailer mail.Sender
	switch {
	case cfg.SMTPHost != "":
		mailer = mail.SMTP{Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Password: cfg.SMTPPassword, From: cfg.SMTPFrom}
	case cfg.RegisterLogLinks:
		mailer = mail.Logger{Log: log} // development only
		log.Warn("REGISTER_LOG_LINKS is on: sign-up confirm links are written to the log. Never use this on live.")
	}
	srv, err := server.New(server.Options{
		Store:        st,
		Tokens:       auth.NewTokens(cfg.AppSecret, 12*time.Hour),
		ConsoleHost:  cfg.ConsoleHost,
		TrustProxy:   cfg.TrustProxy,
		Secrets:      box,
		Log:          log,
		Mail:         mailer,
		DashboardURL: cfg.DashboardURL,
	})
	if err != nil {
		return err
	}

	// prepaid: once a minute, renew from the wallet the screens whose paid month has run out
	go func() {
		for range time.Tick(time.Minute) {
			if n, err := st.RenewDue(context.Background()); err != nil {
				log.Error("screen renewal failed", "err", err)
			} else if n > 0 {
				log.Info("screens renewed from wallets", "clients", n)
			}
		}
	}()

	httpSrv := &http.Server{Addr: cfg.Listen, Handler: srv.Routes(), ReadHeaderTimeout: 10 * time.Second}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpSrv.Shutdown(shutdown)
	}()

	log.Info("listening", "addr", cfg.Listen)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
