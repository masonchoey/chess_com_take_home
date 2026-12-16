// Package httpapi exposes games as JSON over HTTP.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"regexp"
	"time"

	"connect4/internal/bot"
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
	mux.HandleFunc("POST /api/games/{id}/computer-move", a.playComputerMove)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /readyz", a.ready)
	return mux
}

func (a *api) createGame(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if !decode(w, r, &req) {
		return
	}
	settings, ok := req.settings()
	if !ok {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST",
			"Use mode human on its own, or mode computer with difficulty (easy, medium, hard) and humanPlayer (red, yellow).")
		return
	}
	rec, err := a.store.Create(r.Context(), settings)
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

type createRequest struct {
	Mode        store.Mode     `json:"mode"` // human if left out
	Difficulty  bot.Difficulty `json:"difficulty"`
	HumanPlayer string         `json:"humanPlayer"`
}

func (req createRequest) settings() (settings store.Settings, ok bool) {
	settings = store.Settings{
		Mode:        req.Mode,
		Difficulty:  req.Difficulty,
		HumanPlayer: game.ParsePlayer(req.HumanPlayer),
	}
	switch req.Mode {
	case "", store.Human:
		settings.Mode = store.Human
		return settings, req.Difficulty == "" && req.HumanPlayer == ""
	case store.Computer:
		return settings, req.Difficulty.Valid() && settings.HumanPlayer != game.None
	default:
		return settings, false
	}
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
	rec, err := a.store.Play(r.Context(), id, *req.Column, *req.ExpectedMoveCount, false)
	respond(w, r, http.StatusOK, rec, err)
}

type computerMoveRequest struct {
	ExpectedMoveCount *int `json:"expectedMoveCount"`
}

// playComputerMove makes the computer's move when the client asks for it. As a
// separate request it also covers the computer moving first, and a refresh or a
// lost reply while it was thinking.
func (a *api) playComputerMove(w http.ResponseWriter, r *http.Request) {
	id, ok := gameID(w, r)
	if !ok {
		return
	}
	var req computerMoveRequest
	if !decode(w, r, &req) {
		return
	}
	if req.ExpectedMoveCount == nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "expectedMoveCount is required.")
		return
	}
	rec, err := a.computerMove(r.Context(), id, *req.ExpectedMoveCount)
	respond(w, r, http.StatusOK, rec, err)
}

func (a *api) computerMove(ctx context.Context, id string, expectedMoves int) (store.Record, error) {
	rec, err := a.store.Get(ctx, id)
	switch {
	case err != nil:
		return store.Record{}, err
	case rec.Game.MoveCount() != expectedMoves:
		return store.Record{}, store.ErrStale
	case rec.Game.Status() != game.InProgress:
		return store.Record{}, game.ErrGameOver
	case !rec.ComputerToMove():
		return store.Record{}, store.ErrWrongTurn
	}

	// Think without holding a lock. Play then checks that nothing has changed,
	// so if two tabs ask at once only one move is saved.
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	start := time.Now()
	move, err := bot.Choose(ctx, rec.Game, rec.Difficulty, rng)
	if err != nil {
		return store.Record{}, err
	}
	slog.InfoContext(ctx, "computer moved", "difficulty", rec.Difficulty, "depth", move.Depth,
		"nodes", move.Nodes, "missed", move.Missed, "ms", time.Since(start).Milliseconds())
	return a.store.Play(ctx, id, move.Column, expectedMoves, true)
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
	{store.ErrWrongTurn, http.StatusConflict, "WRONG_TURN", "It is the other player's turn."},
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
	if errors.Is(err, context.Canceled) {
		return // the client has gone, so nobody is waiting for an answer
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
