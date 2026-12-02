package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spikenardco/seedbed/internal/config"
	"github.com/spikenardco/seedbed/internal/database"
	"github.com/spikenardco/seedbed/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("app stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	openCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	db, err := database.Open(openCtx, cfg.DatabasePath)
	cancel()
	if err != nil {
		return err
	}
	defer db.Close()

	provider, err := database.Migrations(db)
	if err != nil {
		return err
	}

	migrationCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	results, err := provider.Up(migrationCtx)
	cancel()
	if err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	logger.Info("migrations applied", "count", len(results))

	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	err = database.Ready(checkCtx, db)
	cancel()
	if err != nil {
		return fmt.Errorf("database not ready: %w", err)
	}

	httpServer := server.NewServer(cfg, db, logger)
	stopped := make(chan error, 1)

	go func() { stopped <- httpServer.ListenAndServe() }()
	logger.Info("starting HTTP server", "address", cfg.HTTPAddr)

	select {
	case err := <-stopped:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			_ = httpServer.Close()
			return err
		}

		if err := <-stopped; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		logger.Info("HTTP server stopped")
		return nil
	}
}
