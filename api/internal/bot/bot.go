// Package bot chooses moves for the computer player. It depends only on the
// rules in package game, so the search can be read and tested on its own.
//
// The search is minimax with alpha-beta pruning, deepened one move at a time:
//
//   - bot.go decides when to search and which result to use.
//   - search.go looks ahead.
//   - position.go is the board the search plays on, and its score.
package bot

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"connect4/internal/game"
)

type Difficulty string

const (
	Easy   Difficulty = "easy"
	Medium Difficulty = "medium"
	Hard   Difficulty = "hard"
)

// depths is how many moves ahead each difficulty looks.
var depths = map[Difficulty]int{Easy: 1, Medium: 4, Hard: 9}

func (d Difficulty) Valid() bool {
	return depths[d] > 0
}

// thinkTime is a safety net for slow machines. Every difficulty normally
// finishes well inside it.
const thinkTime = time.Second

// centreFirst lists the columns from the centre outward. Central discs take
// part in more lines, so trying them first lets alpha-beta prune more.
var centreFirst = [game.Cols]int{3, 2, 4, 1, 5, 0, 6}

// Result is the chosen move and how it was found.
type Result struct {
	Column int
	// Depth is the last depth searched in full. It is 0 if no search was
	// needed, or if there was no time for one.
	Depth int
	// Score is from the point of view of the player to move.
	Score int
	Nodes uint64
}

// Choose picks a move for the player whose turn it is. Equally good moves are
// separated with rng, so a seeded source makes the choice repeatable.
//
// Running out of time is not an error: Choose returns the best move from the
// last depth it completed. It fails only if the game is over or ctx is
// cancelled.
func Choose(ctx context.Context, g game.Game, d Difficulty, rng *rand.Rand) (Result, error) {
	if g.Status() != game.InProgress {
		return Result{}, game.ErrGameOver
	}
	if !d.Valid() {
		return Result{}, errors.New("unknown difficulty: " + string(d))
	}

	pos := newPosition(g)
	if col, ok := obviousMove(pos); ok {
		return Result{Column: col}, nil
	}

	limited, cancel := context.WithTimeout(ctx, thinkTime)
	defer cancel()
	result := deepen(limited, pos, depths[d], rng)

	// A cancelled request has nobody waiting for the answer. A deadline is
	// different: the best move so far is still worth playing.
	if errors.Is(ctx.Err(), context.Canceled) {
		return Result{}, ctx.Err()
	}
	return result, nil
}

// obviousMove handles positions that need no search: open in the centre, win
// now, or else stop the opponent from winning next move.
func obviousMove(pos *position) (col int, ok bool) {
	if pos.moves == 0 {
		return centreFirst[0], true
	}
	for _, side := range [2]int{pos.turn, 1 - pos.turn} {
		for _, col := range centreFirst {
			if pos.open(col) && pos.wins(col, side) {
				return col, true
			}
		}
	}
	return 0, false
}

// deepen searches one move ahead, then two, and so on. Each depth costs far
// more than the one before, so repeating the shallow ones is cheap, and there
// is always a complete answer to fall back on when time runs out.
func deepen(ctx context.Context, pos *position, maxDepth int, rng *rand.Rand) Result {
	s := &search{ctx: ctx, pos: pos}
	result := Result{Column: firstOpen(pos)}
	maxDepth = min(maxDepth, game.MaxMoves-pos.moves)

	for depth := 1; depth <= maxDepth && ctx.Err() == nil; depth++ {
		columns, score, done := s.root(depth, result.Column)
		if !done {
			break
		}
		result.Column = columns[rng.IntN(len(columns))]
		result.Depth = depth
		result.Score = score
		if score >= certain || score <= -certain {
			break // a forced win or loss: looking further cannot change it
		}
	}
	result.Nodes = s.nodes
	return result
}

func firstOpen(pos *position) int {
	for _, col := range centreFirst {
		if pos.open(col) {
			return col
		}
	}
	return -1 // unreachable: a game in progress has an open column
}
