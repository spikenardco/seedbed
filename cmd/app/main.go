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

	"github.com/joho/godotenv"
	"github.com/spikenardco/seedbed/internal/app"
	"github.com/spikenardco/seedbed/internal/database"
	"github.com/spikenardco/ziph-go"
)

func main() {
	if err := run(); err != nil {
		slog.Error("app stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		// Parser errors can contain secret values from the file.
		return errors.New("could not load .env; check file permissions and syntax")
	}

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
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

	migrationCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	err = database.Migrate(migrationCtx, db)
	cancel()
	if err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}

	client, err := ziph.NewClient(cfg.ZiphAPIKey)
	if err != nil {
		return err
	}

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           app.NewHandler(db, client, cfg.ZiphWebhookSecret, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	stopped := make(chan error, 1)

	go func() { stopped <- httpServer.ListenAndServe() }()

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

		return nil
	}
}
