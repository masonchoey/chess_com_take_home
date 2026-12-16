package bot

import (
	"context"

	"connect4/internal/game"
)

const (
	// winScore is worth more than any position that is still undecided.
	// Subtracting the moves played makes quick wins and slow losses better.
	winScore = 1_000_000
	// certain is the lowest score that can only come from a forced win.
	certain  = winScore - game.MaxMoves
	infinity = 2 * winScore

	// checkEvery is how many positions to visit between looks at the clock.
	checkEvery = 1024
)

type search struct {
	ctx     context.Context
	pos     *position
	nodes   uint64
	stopped bool
}

// root scores every move in the current position and returns all the best ones.
// It starts with tryFirst, the best move from the previous depth, because a
// good first move makes the rest quicker to rule out. If done is false, time
// ran out and the other results mean nothing.
func (s *search) root(depth, tryFirst int) (best []int, score int, done bool) {
	score = -infinity
	for _, col := range startingWith(tryFirst) {
		if !s.pos.open(col) {
			continue
		}
		// Searching from one below the best score keeps ties exact, so that
		// equally good moves are all found.
		value := s.try(col, depth, score-1, infinity)
		if s.stopped {
			return nil, 0, false
		}
		if value > score {
			best, score = best[:0], value
		}
		if value == score {
			best = append(best, col)
		}
	}
	return best, score, true
}

// negamax returns the score of the position for the player to move. It is
// minimax written once for both players: what is good for one is equally bad
// for the other, so each level negates the level below.
//
// alpha is the score the player to move can already get elsewhere, and beta is
// the most the opponent will allow. Once alpha reaches beta the opponent would
// never enter this position, so its remaining moves can be skipped.
func (s *search) negamax(depth, alpha, beta int) int {
	if s.outOfTime() {
		return 0
	}
	if s.pos.moves == game.MaxMoves {
		return 0 // draw
	}
	if depth == 0 {
		return s.pos.scoreForTurn()
	}
	for _, col := range centreFirst {
		if !s.pos.open(col) {
			continue
		}
		alpha = max(alpha, s.try(col, depth, alpha, beta))
		if alpha >= beta || s.stopped {
			break
		}
	}
	return alpha
}

// try scores one move for the player making it, leaving the position as it
// found it.
func (s *search) try(col, depth, alpha, beta int) int {
	if s.pos.wins(col, s.pos.turn) {
		return winScore - s.pos.moves - 1
	}
	s.pos.play(col)
	value := -s.negamax(depth-1, -beta, -alpha)
	s.pos.undo(col)
	return value
}

func (s *search) outOfTime() bool {
	s.nodes++
	if s.nodes%checkEvery == 0 && s.ctx.Err() != nil {
		s.stopped = true
	}
	return s.stopped
}

// startingWith returns the columns from the centre outward, with one moved to
// the front.
func startingWith(first int) [game.Cols]int {
	order := [game.Cols]int{first}
	next := 1
	for _, col := range centreFirst {
		if col != first {
			order[next] = col
			next++
		}
	}
	return order
}
