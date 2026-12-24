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
	"promodisplay/internal/midtrans"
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
	if cfg.RegisterLogLinks {
		log.Warn("REGISTER_LOG_LINKS is on: sign-up confirm links go to the log when no mail server is saved in the console. Never use this on live.")
	}
	// online QR payments through Midtrans: set in the console (Settings, Online payment). Until something is saved there, the
	// environment key applies: sandbox unless MIDTRANS_PRODUCTION is "true"
	midtransBase := midtrans.Sandbox
	if cfg.MidtransProduction {
		midtransBase = midtrans.Production
	}
	// Sign-up needs a saved mail server and dashboard address in the console. Until then sign-up stays closed.
	srv, err := server.New(server.Options{
		Store:            st,
		Tokens:           auth.NewTokens(cfg.AppSecret, 12*time.Hour),
		ConsoleHost:      cfg.ConsoleHost,
		SiteHost:         cfg.SiteHost,
		TrustProxy:       cfg.TrustProxy,
		Secrets:          box,
		Log:              log,
		RegisterLogLinks: cfg.RegisterLogLinks,
		Midtrans:         midtrans.New(cfg.MidtransServerKey, midtransBase),
		MidtransSandbox:  !cfg.MidtransProduction,
	})
	if err != nil {
		return err
	}

	// storage: pictures uploaded before storage limits get their size recorded, once, at start-up
	go srv.CountOldPictures(context.Background())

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

	// online QR payments: check the orders still waiting, in case the client closed the dialog. Its own loop and a
	// deadline, so a slow Midtrans call cannot hold up the renewals above.
	go func() {
		for range time.Tick(time.Minute) {
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
			if err := srv.SettlePendingPayments(ctx); err != nil {
				log.Error("payment check failed", "err", err)
			}
			cancel()
		}
	}()

	// once an hour, email the clients whose wallet cannot pay what falls due in the next days
	go func() {
		for range time.Tick(time.Hour) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
			if err := srv.WarnLowBalances(ctx); err != nil {
				log.Error("low balance email failed", "err", err)
			}
			cancel()
		}
	}()

	// reports: today's row of the daily numbers, at start and then every hour
	go func() {
		for ; ; time.Sleep(time.Hour) {
			if err := st.RecordDay(context.Background(), time.Now()); err != nil {
				log.Error("daily numbers were not saved", "err", err)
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
