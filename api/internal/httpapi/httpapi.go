// Package httpapi exposes games as JSON over HTTP.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"connect4/internal/game"
	"connect4/internal/store"
)

const maxBodyBytes = 1 << 10

type api struct {
	store *store.Store
}

// New returns the handler for the whole service.
func New(s *store.Store) http.Handler {
	a := &api{store: s}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/games", a.createGame)
	mux.HandleFunc("GET /api/games/{id}", a.getGame)
	mux.HandleFunc("POST /api/games/{id}/moves", a.playMove)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /readyz", a.ready)
	return mux
}

func (a *api) createGame(w http.ResponseWriter, r *http.Request) {
	rec, err := a.store.Create(r.Context())
	respond(w, r, http.StatusCreated, rec, err)
}

func (a *api) getGame(w http.ResponseWriter, r *http.Request) {
	id, ok := gameID(w, r)
	if !ok {
		return
	}
	rec, err := a.store.Get(r.Context(), id)
	respond(w, r, http.StatusOK, rec, err)
}

type moveRequest struct {
	Column            *int `json:"column"`
	ExpectedMoveCount *int `json:"expectedMoveCount"`
}

func (a *api) playMove(w http.ResponseWriter, r *http.Request) {
	id, ok := gameID(w, r)
	if !ok {
		return
	}
	var req moveRequest
	if !decode(w, r, &req) {
		return
	}
	if req.Column == nil || req.ExpectedMoveCount == nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "column and expectedMoveCount are required.")
		return
	}
	rec, err := a.store.Play(r.Context(), id, *req.Column, *req.ExpectedMoveCount)
	respond(w, r, http.StatusOK, rec, err)
}

func (a *api) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.store.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "NOT_READY", "The database is unavailable.")
		return
	}
	w.WriteHeader(http.StatusOK)
}

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// gameID reads the id from the path. A malformed id cannot name a game, so it
// gets the same answer as an unknown one.
func gameID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		respond(w, r, 0, store.Record{}, store.ErrNotFound)
		return "", false
	}
	return id, true
}

func decode(w http.ResponseWriter, r *http.Request, into any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "The request body is not valid.")
		return false
	}
	return true
}

// failures maps domain errors to responses. Anything else is a server fault.
var failures = []struct {
	err     error
	status  int
	code    string
	message string
}{
	{store.ErrNotFound, http.StatusNotFound, "GAME_NOT_FOUND", "That game does not exist."},
	{store.ErrStale, http.StatusConflict, "STALE_STATE", "The game has changed since this move was chosen."},
	{game.ErrInvalidColumn, http.StatusBadRequest, "INVALID_COLUMN", "Column must be between 0 and 6."},
	{game.ErrColumnFull, http.StatusConflict, "COLUMN_FULL", "That column is full."},
	{game.ErrGameOver, http.StatusConflict, "GAME_OVER", "This game has finished."},
}

func respond(w http.ResponseWriter, r *http.Request, status int, rec store.Record, err error) {
	if err == nil {
		writeJSON(w, status, toResponse(rec))
		return
	}
	for _, f := range failures {
		if errors.Is(err, f.err) {
			writeError(w, f.status, f.code, f.message)
			return
		}
	}
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL", "Something went wrong.")
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	type body struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	writeJSON(w, status, map[string]body{"error": {code, message}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("writing response", "error", err)
	}
}
