package game

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

// drawnGame fills the board without either player making four in a row.
var drawnGame = []int{
	0, 1, 0, 1, 0, 1, 1, 0, 1, 0, 1, 0,
	2, 3, 2, 3, 2, 3, 3, 2, 3, 2, 3, 2,
	4, 5, 4, 5, 4, 5, 5, 4, 5, 4, 5, 4,
	6, 6, 6, 6, 6, 6,
}

func mustReplay(t *testing.T, columns ...int) Game {
	t.Helper()
	g, err := Replay(columns)
	if err != nil {
		t.Fatalf("Replay(%v): %v", columns, err)
	}
	return g
}

// allLines lists every possible line of four. It is written independently of
// the engine's win check so the tests can use it as a reference.
func allLines() [][4]Cell {
	var lines [][4]Cell
	for row := range Rows {
		for col := range Cols {
			for _, d := range [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}} {
				endRow, endCol := row+3*d[0], col+3*d[1]
				if endRow >= Rows || endCol < 0 || endCol >= Cols {
					continue
				}
				var line [4]Cell
				for i := range line {
					line[i] = Cell{row + i*d[0], col + i*d[1]}
				}
				lines = append(lines, line)
			}
		}
	}
	return lines
}

func bruteForceWinner(b Board) Player {
	for _, line := range allLines() {
		p := b[line[0].Row][line[0].Col]
		if p != None && p == b[line[1].Row][line[1].Col] &&
			p == b[line[2].Row][line[2].Col] && p == b[line[3].Row][line[3].Col] {
			return p
		}
	}
	return None
}

func TestNewGame(t *testing.T) {
	var g Game
	if g.Status() != InProgress || g.Turn() != Red || g.MoveCount() != 0 {
		t.Errorf("new game: status %v, turn %v, moves %d", g.Status(), g.Turn(), g.MoveCount())
	}
	if _, ok := g.LastMove(); ok {
		t.Error("new game should have no last move")
	}
	if g.WinningCells() != nil {
		t.Error("new game should have no winning cells")
	}
}

func TestDiscsStackAndPlayersAlternate(t *testing.T) {
	g := mustReplay(t, 3, 3, 3)
	board := g.Board()
	for row, want := range []Player{Red, Yellow, Red, None} {
		if got := board[row][3]; got != want {
			t.Errorf("row %d = %v, want %v", row, got, want)
		}
	}
	if g.Turn() != Yellow {
		t.Errorf("turn = %v, want yellow", g.Turn())
	}
	if last, _ := g.LastMove(); last != (Cell{2, 3}) {
		t.Errorf("last move = %v", last)
	}
}

// Every line of four must win, whichever of its cells is filled last.
func TestEveryLineWinsFromEveryCell(t *testing.T) {
	lines := allLines()
	if len(lines) != 69 {
		t.Fatalf("expected 69 lines, got %d", len(lines))
	}
	for _, player := range []Player{Red, Yellow} {
		for _, line := range lines {
			for _, last := range line {
				g := Game{lastMove: last, moves: 1}
				for _, cell := range line {
					g.board[cell.Row][cell.Col] = player
				}
				got := g.WinningCells()
				if len(got) != 4 {
					t.Fatalf("line %v ending at %v: winning cells %v", line, last, got)
				}
				for _, cell := range line {
					if !slices.Contains(got, cell) {
						t.Errorf("line %v ending at %v: missing %v", line, last, cell)
					}
				}
			}
		}
	}
}

func TestWinsThroughPlay(t *testing.T) {
	tests := []struct {
		name    string
		columns []int
		winner  Player
	}{
		{"horizontal", []int{0, 0, 1, 1, 2, 2, 3}, Red},
		{"horizontal, gap filled last", []int{0, 0, 1, 1, 3, 3, 2}, Red},
		{"vertical", []int{3, 4, 3, 4, 3, 4, 3}, Red},
		{"rising diagonal", []int{0, 1, 1, 2, 2, 3, 2, 3, 3, 6, 3}, Red},
		{"falling diagonal", []int{6, 5, 5, 4, 4, 3, 4, 3, 3, 0, 3}, Red},
		{"yellow wins", []int{0, 3, 0, 3, 1, 3, 1, 3}, Yellow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := mustReplay(t, tt.columns[:len(tt.columns)-1]...)
			if before.Status() != InProgress {
				t.Fatalf("game ended early: %v", before.Status())
			}
			g := mustReplay(t, tt.columns...)
			if g.Status() != Won || g.Winner() != tt.winner || g.Turn() != None {
				t.Errorf("status %v, winner %v, turn %v", g.Status(), g.Winner(), g.Turn())
			}
			if len(g.WinningCells()) != 4 {
				t.Errorf("winning cells = %v", g.WinningCells())
			}
		})
	}
}

func TestLinesDoNotWrapAroundEdges(t *testing.T) {
	// Red holds columns 4-6 on the bottom row and column 0 on the next one.
	g := mustReplay(t, 4, 0, 5, 1, 6, 1, 0)
	if g.Status() != InProgress {
		t.Errorf("status = %v, want in progress", g.Status())
	}
}

func TestOneDiscCompletesSeveralLines(t *testing.T) {
	// Red drops into (0,3), joining runs on both sides into a line of seven.
	var long Game
	for _, col := range []int{0, 1, 2, 4, 5, 6} {
		long.board[0][col] = Red
	}
	if err := long.Play(3); err != nil {
		t.Fatal(err)
	}
	if long.Winner() != Red || len(long.WinningCells()) != 7 {
		t.Errorf("line of seven: winner %v, cells %v", long.Winner(), long.WinningCells())
	}

	// Red drops into (3,3), finishing a horizontal and a vertical line.
	var cross Game
	for i := range 3 {
		cross.board[i][3] = Red
		cross.board[3][i] = Red
	}
	if err := cross.Play(3); err != nil {
		t.Fatal(err)
	}
	if len(cross.WinningCells()) != 7 {
		t.Errorf("two lines should share one cell: %v", cross.WinningCells())
	}
}

func TestIllegalMovesLeaveGameUnchanged(t *testing.T) {
	tests := []struct {
		name    string
		columns []int
		play    int
		want    error
	}{
		{"column below range", nil, -1, ErrInvalidColumn},
		{"column above range", nil, Cols, ErrInvalidColumn},
		{"full column", []int{2, 2, 2, 2, 2, 2}, 2, ErrColumnFull},
		{"after a win", []int{3, 4, 3, 4, 3, 4, 3}, 0, ErrGameOver},
		{"after a draw", drawnGame, 0, ErrGameOver},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := mustReplay(t, tt.columns...)
			before := g
			if err := g.Play(tt.play); !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if g != before {
				t.Error("illegal move changed the game")
			}
		})
	}
}

func TestFullBoardIsADraw(t *testing.T) {
	g := mustReplay(t, drawnGame...)
	if g.Status() != Draw || g.Winner() != None || g.Turn() != None {
		t.Errorf("status %v, winner %v, turn %v", g.Status(), g.Winner(), g.Turn())
	}
}

func TestLastDiscCanWin(t *testing.T) {
	// Take a drawn board, reopen the top-right cell and set up a line there.
	g := mustReplay(t, drawnGame[:MaxMoves-1]...)
	for _, col := range []int{3, 4, 5} {
		g.board[Rows-1][col] = Yellow
	}
	if err := g.Play(6); err != nil {
		t.Fatal(err)
	}
	if g.MoveCount() != MaxMoves || g.Status() != Won || g.Winner() != Yellow {
		t.Errorf("moves %d, status %v, winner %v", g.MoveCount(), g.Status(), g.Winner())
	}
}

// Random games must agree with the brute-force reference after every move.
func TestRandomGamesMatchBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 5000 {
		var g Game
		for g.Status() == InProgress {
			if err := g.Play(rng.IntN(Cols)); err != nil && !errors.Is(err, ErrColumnFull) {
				t.Fatal(err)
			}
			if want := bruteForceWinner(g.Board()); g.Winner() != want {
				t.Fatalf("winner = %v, want %v on %v", g.Winner(), want, g.Board())
			}
		}
	}
}
