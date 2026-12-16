package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"connect4/internal/store"
)

// These tests run against a real PostgreSQL: the locking is what they check.
func newServer(t *testing.T) http.Handler {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; run `make test`")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	s := store.New(pool)
	if err := s.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return New(s)
}

type result struct {
	gameResponse
	Error struct{ Code string }
}

func call(t *testing.T, h http.Handler, method, path, body string) (int, result) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	var res result
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Errorf("%s %s: bad JSON %q", method, path, rec.Body)
	}
	return rec.Code, res
}

func newGame(t *testing.T, h http.Handler) string {
	t.Helper()
	status, res := call(t, h, "POST", "/api/games", "")
	if status != http.StatusCreated {
		t.Fatalf("create: status %d", status)
	}
	return "/api/games/" + res.ID
}

func play(t *testing.T, h http.Handler, path string, columns ...int) result {
	t.Helper()
	var res result
	for i, col := range columns {
		var status int
		status, res = call(t, h, "POST", path+"/moves", move(col, i))
		if status != http.StatusOK {
			t.Fatalf("move %d: status %d %s", i, status, res.Error.Code)
		}
	}
	return res
}

func move(col, expected int) string {
	return fmt.Sprintf(`{"column":%d,"expectedMoveCount":%d}`, col, expected)
}

func TestPlayToAWinAndResume(t *testing.T) {
	h := newServer(t)
	path := newGame(t, h)

	if _, fresh := call(t, h, "GET", path, ""); *fresh.CurrentPlayer != "red" || fresh.LastMove != nil {
		t.Errorf("new game: %+v", fresh)
	}

	won := play(t, h, path, 3, 4, 3, 4, 3, 4, 3)
	if won.Status != "won" || *won.Winner != "red" || won.CurrentPlayer != nil || len(won.WinningCells) != 4 {
		t.Errorf("after winning move: %+v", won)
	}

	// A separate server stands in for a refresh after the API restarted.
	status, resumed := call(t, newServer(t), "GET", path, "")
	a, _ := json.Marshal(won.gameResponse)
	b, _ := json.Marshal(resumed.gameResponse)
	if status != http.StatusOK || string(a) != string(b) {
		t.Errorf("resumed game differs:\n%s\n%s", a, b)
	}
}

func TestErrors(t *testing.T) {
	h := newServer(t)
	fresh := newGame(t, h)
	full := newGame(t, h)
	play(t, h, full, 0, 0, 0, 0, 0, 0)
	over := newGame(t, h)
	play(t, h, over, 3, 4, 3, 4, 3, 4, 3)
	unknown := "/api/games/00000000-0000-0000-0000-000000000000"

	tests := []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"unknown game", "GET", unknown, "", 404, "GAME_NOT_FOUND"},
		{"malformed id", "GET", "/api/games/nope", "", 404, "GAME_NOT_FOUND"},
		{"move in unknown game", "POST", unknown + "/moves", move(0, 0), 404, "GAME_NOT_FOUND"},
		{"not JSON", "POST", fresh + "/moves", "{", 400, "INVALID_REQUEST"},
		{"missing column", "POST", fresh + "/moves", `{"expectedMoveCount":0}`, 400, "INVALID_REQUEST"},
		{"unknown field", "POST", fresh + "/moves", `{"column":1,"expectedMoveCount":0,"player":"red"}`, 400, "INVALID_REQUEST"},
		{"column out of range", "POST", fresh + "/moves", move(7, 0), 400, "INVALID_COLUMN"},
		{"stale position", "POST", full + "/moves", move(1, 5), 409, "STALE_STATE"},
		{"full column", "POST", full + "/moves", move(0, 6), 409, "COLUMN_FULL"},
		{"finished game", "POST", over + "/moves", move(0, 7), 409, "GAME_OVER"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, res := call(t, h, tt.method, tt.path, tt.body)
			if status != tt.status || res.Error.Code != tt.code {
				t.Errorf("got %d %s, want %d %s", status, res.Error.Code, tt.status, tt.code)
			}
		})
	}
	if _, res := call(t, h, "GET", fresh, ""); res.MoveCount != 0 {
		t.Errorf("rejected moves were stored: %d", res.MoveCount)
	}
}

func TestSimultaneousMovesOnlyOneSucceeds(t *testing.T) {
	h := newServer(t)
	path := newGame(t, h)

	const players = 8
	var mu sync.Mutex
	outcomes := map[string]int{}
	var wg sync.WaitGroup
	for col := range players {
		wg.Go(func() {
			status, res := call(t, h, "POST", path+"/moves", move(col%7, 0))
			mu.Lock()
			defer mu.Unlock()
			outcomes[fmt.Sprintf("%d %s", status, res.Error.Code)]++
		})
	}
	wg.Wait()

	if outcomes["200 "] != 1 || outcomes["409 STALE_STATE"] != players-1 {
		t.Errorf("outcomes = %v", outcomes)
	}
	if _, res := call(t, h, "GET", path, ""); res.MoveCount != 1 {
		t.Errorf("move count = %d, want 1", res.MoveCount)
	}
}
