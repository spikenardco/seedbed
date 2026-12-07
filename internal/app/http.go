package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/spikenardco/ziph-go"
)

type application struct {
	db            *sql.DB
	client        *ziph.Client
	webhookSecret string
	logger        *slog.Logger
}

// NewHandler binds the application's routes to its concrete dependencies.
func NewHandler(db *sql.DB, client *ziph.Client, secret string, logger *slog.Logger) http.Handler {
	app := &application{db: db, client: client, webhookSecret: secret, logger: logger}

	router := chi.NewRouter()
	router.Use(middleware.Recoverer)
	router.Use(middleware.GetHead)
	router.Use(middleware.Logger)
	router.Use(middleware.CleanPath)
	router.Use(middleware.RedirectSlashes)
	router.Use(middleware.StripSlashes)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		render.JSON(w, r, map[string]string{"status": "ok"})
	})

	router.Get("/ready", app.ready)
	router.Post("/bot", app.webhook)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		router.ServeHTTP(w, r)
	})
}

func (app *application) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := app.db.PingContext(ctx); err != nil {
		app.logger.Debug("database not ready", "error", err)
		render.Status(r, http.StatusServiceUnavailable)
		render.JSON(w, r, map[string]bool{"ready": false})
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	render.JSON(w, r, map[string]bool{"ready": true})
}

func (app *application) webhook(w http.ResponseWriter, r *http.Request) {
	if strings.TrimSpace(app.webhookSecret) == "" {
		http.Error(w, "webhook not configured", http.StatusServiceUnavailable)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		status := http.StatusBadRequest
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			status = http.StatusRequestEntityTooLarge
		}
		http.Error(w, "could not read webhook body", status)
		return
	}

	// if err := ziph.VerifyWebhook(body, r.Header, app.webhookSecret); err != nil {
	// 	http.Error(w, "invalid webhook signature", http.StatusUnauthorized)
	// 	return
	// }
	var event ziph.MessageReceivedEvent
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, "invalid message.received event", http.StatusBadRequest)
		return
	}

	// if event.Version != 1 || event.Event != "message.received" || strings.TrimSpace(event.ID) == "" {
	// 	http.Error(w, "invalid message.received event", http.StatusBadRequest)
	// 	return
	// }

	// if strings.TrimSpace(event.Message.SenderPhone) == "" {
	// 	w.WriteHeader(http.StatusNoContent)
	// 	return
	// }

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := app.reply(ctx, event); err != nil {
		app.logger.Error("could not send Ziph reply")
		http.Error(w, "could not send reply", http.StatusBadGateway)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
