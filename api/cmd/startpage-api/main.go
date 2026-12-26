// Command startpage-api serves the links and the live data of the Startpage.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/frankjuniorr/startpage/api/internal/config"
	"github.com/frankjuniorr/startpage/api/internal/homepage"
	"github.com/frankjuniorr/startpage/api/internal/links"
	"github.com/frankjuniorr/startpage/api/internal/live"
	"github.com/frankjuniorr/startpage/api/internal/server"
)

var version = "dev" // set by -ldflags

func main() {
	if err := run(); err != nil {
		slog.Error("startpage-api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	repo, err := links.NewPostgres(ctx, pool)
	if err != nil {
		return err
	}
	if err := links.Seed(ctx, repo, cfg.SeedFile); err != nil {
		return err
	}
	collector := live.New(homepage.New(cfg.HomepageURL, cfg.HomepageHost), repo)
	go collector.Run(ctx, cfg.Refresh)

	app := &server.Server{Repo: repo, Live: collector, Ping: pool.Ping, Version: version}
	srv := &http.Server{Addr: cfg.Addr, Handler: app.Handler(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	slog.Info("listening", "addr", cfg.Addr, "version", version)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
