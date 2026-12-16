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

type level struct {
	depth int // how many moves ahead to look
	// missOneIn makes the computer beatable: it overlooks the opponent's
	// winning threat one time in this many. Zero means never.
	missOneIn int
}

var levels = map[Difficulty]level{
	Easy:   {depth: 1, missOneIn: 3},
	Medium: {depth: 4, missOneIn: 25},
	Hard:   {depth: 9},
}

func (d Difficulty) Valid() bool {
	_, ok := levels[d]
	return ok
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
	// Missed is true if the computer overlooked a threat it should have
	// blocked.
	Missed bool
}

// Choose picks a move for the player whose turn it is: win now if possible,
// otherwise stop the opponent winning next move, otherwise search.
//
// rng separates equally good moves and decides when to overlook a threat, so a
// seeded source makes the choice repeatable.
//
// Running out of time is not an error: Choose returns the best move from the
// last depth it completed. It fails only if the game is over or ctx is
// cancelled.
func Choose(ctx context.Context, g game.Game, d Difficulty, rng *rand.Rand) (Result, error) {
	if g.Status() != game.InProgress {
		return Result{}, game.ErrGameOver
	}
	level, ok := levels[d]
	if !ok {
		return Result{}, errors.New("unknown difficulty: " + string(d))
	}

	pos := newPosition(g)
	if pos.moves == 0 {
		return Result{Column: centreFirst[0]}, nil
	}
	if col, ok := winningColumn(pos, pos.turn); ok {
		return Result{Column: col}, nil
	}
	if threat, ok := winningColumn(pos, 1-pos.turn); ok {
		if level.missOneIn > 0 && rng.IntN(level.missOneIn) == 0 {
			return overlook(pos, threat, rng), nil
		}
		return Result{Column: threat}, nil
	}

	limited, cancel := context.WithTimeout(ctx, thinkTime)
	defer cancel()
	result := deepen(limited, pos, level.depth, rng)

	// A cancelled request has nobody waiting for the answer. A deadline is
	// different: the best move so far is still worth playing.
	if errors.Is(ctx.Err(), context.Canceled) {
		return Result{}, ctx.Err()
	}
	return result, nil
}

// winningColumn finds a column where side would win at once.
func winningColumn(pos *position, side int) (col int, ok bool) {
	for _, col := range centreFirst {
		if pos.open(col) && pos.wins(col, side) {
			return col, true
		}
	}
	return 0, false
}

// overlook plays the best-looking move anywhere but the column that needs
// blocking. It looks only one move ahead, because a deeper search would see the
// threat again.
func overlook(pos *position, threat int, rng *rand.Rand) Result {
	s := &search{ctx: context.Background(), pos: pos}
	score := -infinity
	var best []int
	for _, col := range centreFirst {
		if col == threat || !pos.open(col) {
			continue
		}
		value := s.try(col, 1, -infinity, infinity)
		if value > score {
			best, score = best[:0], value
		}
		if value == score {
			best = append(best, col)
		}
	}
	if len(best) == 0 {
		return Result{Column: threat} // nowhere else to play
	}
	return Result{Column: best[rng.IntN(len(best))], Depth: 1, Score: score, Nodes: s.nodes, Missed: true}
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
