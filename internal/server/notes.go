package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/spikenardco/seedbed/internal/database/sqlc"
)

func notesRoutes(router chi.Router, db *sql.DB, logger *slog.Logger) {
	queries := sqlc.New(db)
	router.Post("/notes", func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input struct {
			Body string `json:"body"`
		}
		err = decoder.Decode(&input)
		if err == nil {
			err = decoder.Decode(new(any))
			if err == io.EOF {
				err = nil
			} else if err == nil {
				err = errors.New("multiple JSON values")
			}
		}
		if err != nil {
			status := http.StatusBadRequest
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				status = http.StatusRequestEntityTooLarge
			}
			http.Error(w, "expected one JSON object within 64 KiB", status)
			return
		}
		if strings.TrimSpace(input.Body) == "" {
			http.Error(w, "body must not be blank", http.StatusBadRequest)
			return
		}
		note, err := queries.CreateNote(r.Context(), input.Body)
		if err != nil {
			logger.Error("create note", "error", err)
			http.Error(w, "could not create note", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Location", fmt.Sprintf("/notes/%d", note.ID))
		render.Status(r, http.StatusCreated)
		render.JSON(w, r, note)
	})
	router.Get("/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil || id <= 0 {
			http.Error(w, "id must be a positive integer", http.StatusBadRequest)
			return
		}
		note, err := queries.GetNote(r.Context(), id)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "note not found", http.StatusNotFound)
			return
		}
		if err != nil {
			logger.Error("get note", "error", err)
			http.Error(w, "could not get note", http.StatusInternalServerError)
			return
		}
		render.JSON(w, r, note)
	})
}
