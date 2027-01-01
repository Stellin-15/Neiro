// Command api serves the Neiro HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
	"github.com/Stellin-15/Neiro/backend/internal/library"
	"github.com/Stellin-15/Neiro/backend/internal/platform/config"
	"github.com/Stellin-15/Neiro/backend/internal/platform/health"
	"github.com/Stellin-15/Neiro/backend/internal/platform/logging"
	"github.com/Stellin-15/Neiro/backend/internal/platform/postgres"
	"github.com/Stellin-15/Neiro/backend/internal/platform/redisx"
	"github.com/Stellin-15/Neiro/backend/internal/playback"
	"github.com/Stellin-15/Neiro/backend/internal/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("stopped", "error", err)
		os.Exit(1)
	}
}

// run does the work and returns an error, so that deferred cleanup still runs
// (os.Exit would skip it).
func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	logger := logging.New(os.Stdout, cfg.LogLevel)
	slog.SetDefault(logger)

	// ctx is cancelled when Docker or Ctrl+C asks the program to stop.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	// "api migrate" and "api owner create" do one thing and exit.
	command := strings.Join(os.Args[1:], " ")
	switch command {
	case "", "owner create":
	case "migrate":
		return postgres.Migrate(ctx, pool)
	default:
		return fmt.Errorf("unknown command %q; use no arguments, migrate, or owner create", command)
	}

	cache, err := redisx.NewClient(cfg.RedisCacheURL)
	if err != nil {
		return fmt.Errorf("cache: %w", err)
	}
	defer func() { _ = cache.Close() }()
	durable, err := redisx.NewClient(cfg.RedisDurableURL)
	if err != nil {
		return fmt.Errorf("durable: %w", err)
	}
	defer func() { _ = durable.Close() }()

	checks := []health.Check{
		{Name: "postgres", Run: pool.Ping},
		{Name: "redis_durable", Run: func(ctx context.Context) error { return durable.Ping(ctx).Err() }},
		// Losing the cache only makes things slower.
		{Name: "redis_cache", Run: func(ctx context.Context) error { return cache.Ping(ctx).Err() }, Optional: true},
	}

	service, err := auth.NewService(pool, auth.NewSessionStore(durable, nil))
	if err != nil {
		return err
	}
	if command == "owner create" {
		return createOwner(ctx, service, os.Stdin, os.Stdout)
	}
	store, err := storage.NewLocal(cfg.StorageDir)
	if err != nil {
		return fmt.Errorf("open storage: %w", err)
	}
	limiter := auth.NewRateLimiter(durable, "neiro:v1:limit:")
	router := newRouter(logger, checks...)
	accounts := auth.NewHandlers(auth.HandlerConfig{
		Service:        service,
		Limiter:        limiter,
		Origin:         cfg.PublicURL,
		TrustedProxies: cfg.TrustedProxies,
		Logger:         logger,
	})
	accounts.Register(router)
	library.NewHandlers(library.HandlerConfig{
		Service:  library.NewService(pool, store, cfg.MinFreeBytes),
		Limiter:  limiter,
		MaxBytes: cfg.MaxUploadBytes,
		Logger:   logger,
	}).Register(router, accounts.Authenticate)

	playback.NewHandlers(playback.NewService(pool), logger).Register(router, accounts.Authenticate)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       2 * time.Minute,
		// No WriteTimeout: it would cut off long audio streams.
	}

	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	logger.Info("listening", "addr", cfg.HTTPAddr)

	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
