// Package game holds the rules of Connect 4. It knows nothing about HTTP,
// storage or time, so every rule can be tested on its own.
package game

import "errors"

const (
	Rows      = 6
	Cols      = 7
	WinLength = 4
	MaxMoves  = Rows * Cols
)

// Player identifies who owns a cell. None marks an empty cell.
type Player uint8

const (
	None Player = iota
	Red
	Yellow
)

func (p Player) String() string {
	switch p {
	case Red:
		return "red"
	case Yellow:
		return "yellow"
	default:
		return ""
	}
}

// Opponent returns the other player.
func (p Player) Opponent() Player {
	switch p {
	case Red:
		return Yellow
	case Yellow:
		return Red
	default:
		return None
	}
}

// ParsePlayer is the reverse of String. Anything unknown is None.
func ParsePlayer(name string) Player {
	switch name {
	case "red":
		return Red
	case "yellow":
		return Yellow
	default:
		return None
	}
}

type Status string

const (
	InProgress Status = "in_progress"
	Won        Status = "won"
	Draw       Status = "draw"
)

var (
	ErrGameOver      = errors.New("game is already over")
	ErrInvalidColumn = errors.New("column is out of range")
	ErrColumnFull    = errors.New("column is full")
)

// Cell is a board position. Row 0 is the bottom row.
type Cell struct {
	Row, Col int
}

// Board is indexed [row][column], with row 0 at the bottom.
type Board [Rows][Cols]Player

// Game is a position reached by legal moves. It is a plain value: assigning it
// makes an independent copy. The zero value is a new game with Red to move.
type Game struct {
	board    Board
	moves    int
	lastMove Cell
	winner   Player
}

// Replay rebuilds a game from its columns, in the order they were played.
func Replay(columns []int) (Game, error) {
	var g Game
	for _, col := range columns {
		if err := g.Play(col); err != nil {
			return Game{}, err
		}
	}
	return g, nil
}

// Play drops the current player's disc into a column. If the move is illegal it
// returns an error and leaves the game unchanged.
func (g *Game) Play(col int) error {
	if g.Status() != InProgress {
		return ErrGameOver
	}
	if col < 0 || col >= Cols {
		return ErrInvalidColumn
	}
	row := g.landingRow(col)
	if row == Rows {
		return ErrColumnFull
	}

	player := g.Turn()
	g.board[row][col] = player
	g.lastMove = Cell{Row: row, Col: col}
	g.moves++
	if len(g.WinningCells()) > 0 {
		g.winner = player
	}
	return nil
}

// landingRow returns the lowest empty row in a column, or Rows if it is full.
func (g *Game) landingRow(col int) int {
	row := 0
	for row < Rows && g.board[row][col] != None {
		row++
	}
	return row
}

// Status reports a win before a draw, because the 42nd disc can win.
func (g *Game) Status() Status {
	switch {
	case g.winner != None:
		return Won
	case g.moves == MaxMoves:
		return Draw
	default:
		return InProgress
	}
}

// Turn returns the player to move, or None once the game is over.
func (g *Game) Turn() Player {
	if g.Status() != InProgress {
		return None
	}
	if g.moves%2 == 0 {
		return Red
	}
	return Yellow
}

func (g *Game) Board() Board   { return g.board }
func (g *Game) MoveCount() int { return g.moves }
func (g *Game) Winner() Player { return g.winner }

// LastMove returns the most recent landing cell; ok is false in a new game.
func (g *Game) LastMove() (cell Cell, ok bool) {
	return g.lastMove, g.moves > 0
}

// axes are the four directions a line can run in. Each is walked both ways.
var axes = [4]Cell{
	{Row: 0, Col: 1},  // horizontal
	{Row: 1, Col: 0},  // vertical
	{Row: 1, Col: 1},  // diagonal, rising
	{Row: 1, Col: -1}, // diagonal, falling
}

// WinningCells returns every cell in a line of four or more through the last
// disc, or nil if there is none. Only the last disc can have completed a line,
// so there is no need to scan the whole board. One disc can complete several
// lines; the shared cell is listed once.
func (g *Game) WinningCells() []Cell {
	if g.moves == 0 {
		return nil
	}
	var cells []Cell
	for _, axis := range axes {
		forward := g.run(axis.Row, axis.Col)
		backward := g.run(-axis.Row, -axis.Col)
		if forward+backward+1 < WinLength {
			continue
		}
		if cells == nil {
			cells = append(cells, g.lastMove)
		}
		for step := -backward; step <= forward; step++ {
			if step != 0 {
				cells = append(cells, Cell{
					Row: g.lastMove.Row + step*axis.Row,
					Col: g.lastMove.Col + step*axis.Col,
				})
			}
		}
	}
	return cells
}

// run counts consecutive discs matching the last one, moving away from it.
func (g *Game) run(dRow, dCol int) int {
	player := g.board[g.lastMove.Row][g.lastMove.Col]
	count := 0
	row, col := g.lastMove.Row+dRow, g.lastMove.Col+dCol
	for row >= 0 && row < Rows && col >= 0 && col < Cols && g.board[row][col] == player {
		count++
		row += dRow
		col += dCol
	}
	return count
}
