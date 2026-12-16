package bot

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"connect4/internal/game"
)

var difficulties = []Difficulty{Easy, Medium, Hard}

func seeded(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, 0))
}

func replay(t testing.TB, columns ...int) game.Game {
	t.Helper()
	g, err := game.Replay(columns)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func choose(t testing.TB, g game.Game, d Difficulty, rng *rand.Rand) Result {
	t.Helper()
	res, err := Choose(context.Background(), g, d, rng)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func playRandom(g *game.Game, rng *rand.Rand) {
	for g.Play(rng.IntN(game.Cols)) != nil {
	}
}

// randomGame plays up to the given number of random moves, starting again
// whenever the game ends early.
func randomGame(moves int, rng *rand.Rand) game.Game {
	for {
		var g game.Game
		for g.MoveCount() < moves && g.Status() == game.InProgress {
			playRandom(&g, rng)
		}
		if g.Status() == game.InProgress {
			return g
		}
	}
}

func TestTactics(t *testing.T) {
	tests := []struct {
		name    string
		columns []int
		want    []int
		levels  []Difficulty // all of them if left out
	}{
		{name: "opens in the centre", want: []int{3}},
		{name: "takes a vertical win", columns: []int{0, 3, 0, 3, 1, 3, 6}, want: []int{3}},
		{name: "takes a horizontal win through a gap", columns: []int{0, 0, 1, 1, 3, 3}, want: []int{2}},
		{name: "blocks a vertical loss", columns: []int{3, 0, 3, 0, 3}, want: []int{3}, levels: []Difficulty{Hard}},
		{name: "blocks a diagonal loss", columns: []int{0, 1, 1, 2, 2, 3, 2, 3, 3, 6}, want: []int{3}, levels: []Difficulty{Hard}},
		{name: "wins rather than blocks", columns: []int{0, 3, 0, 3, 0, 3}, want: []int{0}},
		// Red has two in the middle of the bottom row. Anywhere but next to
		// them lets Red make three with both ends open. Seeing that takes a
		// look at four moves, which Easy does not take.
		{name: "stops an open three", columns: []int{2, 2, 3}, want: []int{1, 4}, levels: []Difficulty{Medium, Hard}},
	}
	for _, tt := range tests {
		if tt.levels == nil {
			tt.levels = difficulties
		}
		for _, d := range tt.levels {
			t.Run(fmt.Sprint(tt.name, "/", d), func(t *testing.T) {
				g := replay(t, tt.columns...)
				for seed := range uint64(20) { // ties are broken at random
					if got := choose(t, g, d, seeded(seed)); !slices.Contains(tt.want, got.Column) {
						t.Fatalf("seed %d: chose %d, want one of %v", seed, got.Column, tt.want)
					}
				}
			})
		}
	}
}

// Each level must overlook a threat about as often as it is meant to. Medium
// matters most here: its search would find the block again if it were allowed
// to run.
func TestOverlooksThreatsAtTheSetRate(t *testing.T) {
	g := replay(t, 3, 0, 3, 0, 3) // Red wins in column 3 unless blocked
	const tries = 20_000
	for d, want := range map[Difficulty]float64{Easy: 1.0 / 3, Medium: 1.0 / 25, Hard: 0} {
		rng := seeded(8)
		missed := 0
		for range tries {
			res := choose(t, g, d, rng)
			if res.Missed != (res.Column != 3) {
				t.Fatalf("%s: %+v", d, res)
			}
			if res.Missed {
				missed++
			}
		}
		rate := float64(missed) / tries
		t.Logf("%s missed %.1f%%", d, 100*rate)
		if rate < want*0.9 || rate > want*1.1 {
			t.Errorf("%s missed %.3f of threats, want about %.3f", d, rate, want)
		}
	}
}

func TestCannotOverlookTheOnlyColumn(t *testing.T) {
	pos := newPosition(replay(t, drawn[:40]...)) // only column 6 is open
	if res := overlook(pos, 6, seeded(1)); res.Column != 6 || res.Missed {
		t.Errorf("result = %+v", res)
	}
}

func TestSameSeedSameMove(t *testing.T) {
	rng := seeded(1)
	for range 50 {
		g := randomGame(rng.IntN(30), rng)
		if a, b := choose(t, g, Medium, seeded(9)), choose(t, g, Medium, seeded(9)); a != b {
			t.Fatalf("%+v and %+v", a, b)
		}
	}
}

func TestAlwaysLegal(t *testing.T) {
	rng := seeded(2)
	for moves := range game.MaxMoves {
		for range 100 {
			// Random games rarely last long, so late positions come from a
			// drawn game instead.
			g := lateOrRandom(t, moves, rng)
			for _, d := range []Difficulty{Easy, Medium} {
				next := g
				if err := next.Play(choose(t, g, d, rng).Column); err != nil {
					t.Fatalf("%s at move %d: %v", d, moves, err)
				}
			}
		}
	}
}

// drawn is a full game with no winner, so every prefix of it is in progress.
var drawn = []int{
	0, 1, 0, 1, 0, 1, 1, 0, 1, 0, 1, 0,
	2, 3, 2, 3, 2, 3, 3, 2, 3, 2, 3, 2,
	4, 5, 4, 5, 4, 5, 5, 4, 5, 4, 5, 4,
	6, 6, 6, 6, 6, 6,
}

func lateOrRandom(t testing.TB, moves int, rng *rand.Rand) game.Game {
	if moves > 24 {
		return replay(t, drawn[:moves]...)
	}
	return randomGame(moves, rng)
}

func TestFinishedGame(t *testing.T) {
	for _, columns := range [][]int{{3, 4, 3, 4, 3, 4, 3}, drawn} {
		if _, err := Choose(context.Background(), replay(t, columns...), Easy, seeded(1)); !errors.Is(err, game.ErrGameOver) {
			t.Errorf("error = %v", err)
		}
	}
}

func TestOutOfTimeStillMoves(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	// The centre column is full, so the fallback must look further out.
	g := replay(t, 3, 3, 3, 3, 3, 3)
	res, err := Choose(ctx, g, Hard, seeded(1))
	if err != nil || res.Depth != 0 || res.Column != 2 {
		t.Errorf("result %+v, error %v", res, err)
	}
}

func TestStoppedPartwayKeepsLastCompletedDepth(t *testing.T) {
	g := replay(t, 3, 2)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	res := deepen(ctx, newPosition(g), game.MaxMoves, seeded(1)) // far too deep to finish
	if took := time.Since(start); took > time.Second {
		t.Errorf("took %v to notice the deadline", took)
	}
	if res.Depth < 1 || res.Depth >= game.MaxMoves-2 || g.Play(res.Column) != nil {
		t.Errorf("result = %+v", res)
	}
}

func TestCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Choose(ctx, replay(t, 3, 2), Hard, seeded(1)); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v", err)
	}
}

// Playing and undoing must leave no trace, and the running score must match
// one counted from scratch.
func TestPlayAndUndo(t *testing.T) {
	rng := seeded(3)
	for range 500 {
		g := randomGame(rng.IntN(30), rng)
		pos := newPosition(g)
		if want := countScore(g.Board()); pos.score != want {
			t.Fatalf("score = %d, want %d", pos.score, want)
		}
		before := *pos
		var played []int
		for range 8 {
			col := rng.IntN(game.Cols)
			if pos.open(col) && !pos.wins(col, pos.turn) {
				pos.play(col)
				played = append(played, col)
			}
		}
		for _, col := range slices.Backward(played) {
			pos.undo(col)
		}
		if *pos != before {
			t.Fatalf("undo left %+v, want %+v", *pos, before)
		}
	}
}

// countScore scores a board for Red by looking at every line.
func countScore(b game.Board) int {
	worth := map[int]int{2: openTwo, 3: openThree}
	score := 0
	for row := range game.Rows {
		for col := range game.Cols {
			if col == centreColumn {
				switch b[row][col] {
				case game.Red:
					score += centreDisc
				case game.Yellow:
					score -= centreDisc
				}
			}
			for _, d := range [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}} {
				if row+3*d[0] >= game.Rows || col+3*d[1] < 0 || col+3*d[1] >= game.Cols {
					continue
				}
				count := map[game.Player]int{}
				for i := range 4 {
					count[b[row+i*d[0]][col+i*d[1]]]++
				}
				if count[game.Yellow] == 0 {
					score += worth[count[game.Red]]
				} else if count[game.Red] == 0 {
					score -= worth[count[game.Yellow]]
				}
			}
		}
	}
	return score
}

// Pruning must only save time. It has to find the same score and the same best
// moves as plain minimax, which looks at everything.
func TestPruningMatchesPlainMinimax(t *testing.T) {
	rng := seeded(4)
	for range 60 {
		g := randomGame(1+rng.IntN(24), rng)
		pos := newPosition(g)
		for depth := 1; depth <= 5; depth++ {
			wantScore, want := -infinity, []int(nil)
			for col := range game.Cols {
				if !pos.open(col) {
					continue
				}
				score := plainTry(pos, col, depth)
				if score > wantScore {
					wantScore, want = score, nil
				}
				if score == wantScore {
					want = append(want, col)
				}
			}
			s := &search{ctx: context.Background(), pos: pos}
			got, score, _ := s.root(depth, firstOpen(pos))
			slices.Sort(got)
			if score != wantScore || !slices.Equal(got, want) {
				t.Fatalf("depth %d: got %v scoring %d, want %v scoring %d", depth, got, score, want, wantScore)
			}
		}
	}
}

func plainTry(pos *position, col, depth int) int {
	if pos.wins(col, pos.turn) {
		return winScore - pos.moves - 1
	}
	pos.play(col)
	defer pos.undo(col)
	if pos.moves == game.MaxMoves {
		return 0
	}
	if depth == 1 {
		return -pos.scoreForTurn()
	}
	best := -infinity
	for next := range game.Cols {
		if pos.open(next) {
			best = max(best, plainTry(pos, next, depth-1))
		}
	}
	return -best
}

type player func(g game.Game) int

func (d Difficulty) player(t *testing.T, rng *rand.Rand) player {
	return func(g game.Game) int { return choose(t, g, d, rng).Column }
}

func randomPlayer(rng *rand.Rand) player {
	return func(g game.Game) int {
		playRandom(&g, rng) // g is a copy, so this only picks a column
		last, _ := g.LastMove()
		return last.Col
	}
}

// match plays games with a moving first in every other one.
func match(t *testing.T, a, b player, games int) (won, lost, drawn int) {
	t.Helper()
	for i := range games {
		sides := map[game.Player]player{game.Red: a, game.Yellow: b}
		if i%2 == 1 {
			sides[game.Red], sides[game.Yellow] = b, a
		}
		aSide := game.Red
		if i%2 == 1 {
			aSide = game.Yellow
		}
		var g game.Game
		for g.Status() == game.InProgress {
			if err := g.Play(sides[g.Turn()](g)); err != nil {
				t.Fatalf("illegal move: %v", err)
			}
		}
		switch g.Winner() {
		case aSide:
			won++
		case game.None:
			drawn++
		default:
			lost++
		}
	}
	return won, lost, drawn
}

func TestAgainstRandomPlayer(t *testing.T) {
	tests := []struct {
		difficulty     Difficulty
		games, maxLost int
	}{
		// Easy and Medium overlook threats on purpose, so now and then even a
		// random player gets lucky. Hard must never lose.
		{Easy, 2000, 40},
		{Medium, 2000, 10},
		{Hard, 300, 0},
	}
	for _, tt := range tests {
		t.Run(string(tt.difficulty), func(t *testing.T) {
			rng := seeded(5)
			won, lost, drawn := match(t, tt.difficulty.player(t, rng), randomPlayer(rng), tt.games)
			t.Logf("won %d, lost %d, drew %d", won, lost, drawn)
			if lost > tt.maxLost {
				t.Errorf("lost %d of %d, want at most %d", lost, tt.games, tt.maxLost)
			}
		})
	}
}

func TestHarderLevelsAreStronger(t *testing.T) {
	for _, pair := range [][2]Difficulty{{Medium, Easy}, {Hard, Medium}} {
		rng := seeded(6)
		won, lost, drawn := match(t, pair[0].player(t, rng), pair[1].player(t, rng), 100)
		t.Logf("%s against %s: won %d, lost %d, drew %d", pair[0], pair[1], won, lost, drawn)
		if won < 2*lost {
			t.Errorf("%s is not clearly stronger than %s", pair[0], pair[1])
		}
	}
}

// BenchmarkChoose reports the time per move and positions visited per second.
func BenchmarkChoose(b *testing.B) {
	rng := seeded(7)
	var positions []game.Game
	for len(positions) < 100 {
		g := randomGame(1+rng.IntN(24), rng)
		pos := newPosition(g)
		_, win := winningColumn(pos, pos.turn)
		_, threat := winningColumn(pos, 1-pos.turn)
		if !win && !threat { // keep only positions that need a search
			positions = append(positions, g)
		}
	}
	for _, d := range difficulties {
		b.Run(string(d), func(b *testing.B) {
			var nodes uint64
			var slowest time.Duration
			moves := 0
			for b.Loop() {
				start := time.Now()
				nodes += choose(b, positions[moves%len(positions)], d, rng).Nodes
				slowest = max(slowest, time.Since(start))
				moves++
			}
			b.ReportMetric(float64(nodes)/b.Elapsed().Seconds(), "nodes/s")
			b.ReportMetric(b.Elapsed().Seconds()*1000/float64(moves), "ms/move")
			b.ReportMetric(slowest.Seconds()*1000, "ms/slowest")
		})
	}
}
