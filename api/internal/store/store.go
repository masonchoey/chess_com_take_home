// Package store keeps games in PostgreSQL. It decides when a move is applied;
// package game decides whether the move is legal.
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"connect4/internal/bot"
	"connect4/internal/game"
)

var (
	ErrNotFound = errors.New("game not found")
	// ErrStale means the caller based its move on an older position.
	ErrStale = errors.New("game has moved on")
	// ErrWrongTurn means a person tried to move for the computer, or the reverse.
	ErrWrongTurn = errors.New("not this player's turn")
)

// Mode says who is playing.
type Mode string

const (
	Human    Mode = "human"    // two people on one screen
	Computer Mode = "computer" // one person against the bot
)

// Settings are chosen when a game starts and never change. Difficulty and
// HumanPlayer are only set when playing the computer.
type Settings struct {
	Mode        Mode
	Difficulty  bot.Difficulty
	HumanPlayer game.Player
}

// Record is a stored game with its current position.
type Record struct {
	ID string
	Settings
	Game game.Game
}

// ComputerToMove reports whether the game is waiting for the computer.
func (r Record) ComputerToMove() bool {
	return r.Mode == Computer && r.Game.Turn() == r.HumanPlayer.Opponent()
}

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Store) Create(ctx context.Context, settings Settings) (Record, error) {
	rec := Record{Settings: settings}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO games (mode, difficulty, human_player)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, ''))
		RETURNING id::text`,
		string(settings.Mode), string(settings.Difficulty), settings.HumanPlayer.String(),
	).Scan(&rec.ID)
	return rec, err
}

func (s *Store) Get(ctx context.Context, id string) (Record, error) {
	return load(ctx, s.pool, id)
}

// Play applies a move if the game still has exactly expectedMoves discs. The
// row lock makes concurrent moves queue up, so only the first one can match.
// byComputer says who is moving, so neither side can take the other's turn.
func (s *Store) Play(ctx context.Context, id string, col, expectedMoves int, byComputer bool) (Record, error) {
	var rec Record
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Lock first and read in a second statement: a single statement would
		// see the moves as they were before it waited for the lock.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM games WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		var err error
		if rec, err = load(ctx, tx, id); err != nil {
			return err
		}
		if rec.Game.MoveCount() != expectedMoves {
			return ErrStale
		}
		if rec.ComputerToMove() != byComputer {
			return ErrWrongTurn
		}
		if err := rec.Game.Play(col); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO moves (game_id, ply, col) VALUES ($1, $2, $3)`,
			id, rec.Game.MoveCount(), col); err != nil {
			return err
		}
		_, err = tx.Exec(ctx,
			`UPDATE games SET status = $2, winner = NULLIF($3, ''), updated_at = now() WHERE id = $1`,
			id, string(rec.Game.Status()), rec.Game.Winner().String())
		return err
	})
	if err != nil {
		return Record{}, err
	}
	return rec, nil
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func load(ctx context.Context, q querier, id string) (Record, error) {
	rec := Record{ID: id}
	var humanPlayer string
	var columns []int
	err := q.QueryRow(ctx, `
		SELECT mode, COALESCE(difficulty, ''), COALESCE(human_player, ''),
		       ARRAY(SELECT col FROM moves WHERE game_id = games.id ORDER BY ply)
		FROM games WHERE id = $1`, id,
	).Scan(&rec.Mode, &rec.Difficulty, &humanPlayer, &columns)
	if errors.Is(err, pgx.ErrNoRows) {
		return Record{}, ErrNotFound
	}
	if err != nil {
		return Record{}, err
	}
	rec.HumanPlayer = game.ParsePlayer(humanPlayer)
	if rec.Game, err = game.Replay(columns); err != nil {
		return Record{}, fmt.Errorf("stored game %s is corrupt: %w", id, err)
	}
	return rec, nil
}
