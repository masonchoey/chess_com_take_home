package bot

import "connect4/internal/game"

// What an undecided position is worth. A line counts only while the other
// player has no disc in it, because otherwise nobody can complete it.
const (
	openThree  = 50
	openTwo    = 10
	centreDisc = 3
)

const (
	centreColumn = game.Cols / 2
	lineCount    = 69 // places where four in a row fits on the board
)

// position is the board the search plays on. Instead of cells it keeps, for
// every possible line, how many discs each side has in it. One disc touches at
// most 13 lines, so playing, undoing, spotting a win and keeping the score up
// to date are all quick, and nothing is copied or rescanned.
//
// Sides are 0 for Red and 1 for Yellow.
type position struct {
	heights [game.Cols]int
	moves   int
	turn    int
	discs   [lineCount][2]uint8
	score   int // from Red's point of view
}

func newPosition(g game.Game) *position {
	p := &position{}
	for _, row := range g.Board() {
		for col, player := range row {
			if player != game.None {
				p.turn = sideOf(player)
				p.play(col)
			}
		}
	}
	p.turn = sideOf(g.Turn())
	return p
}

func sideOf(player game.Player) int {
	if player == game.Red {
		return 0
	}
	return 1
}

func (p *position) open(col int) bool {
	return p.heights[col] < game.Rows
}

// play drops a disc for the side to move. The column must be open.
func (p *position) play(col int) {
	p.change(p.heights[col], col, 1)
	p.heights[col]++
	p.moves++
	p.turn = 1 - p.turn
}

// undo takes back the last disc played, which must have been in col.
func (p *position) undo(col int) {
	p.turn = 1 - p.turn
	p.moves--
	p.heights[col]--
	p.change(p.heights[col], col, -1)
}

// change adds (by = 1) or removes (by = -1) a disc of the side in p.turn, and
// moves the score by however much each affected line changed in value.
func (p *position) change(row, col, by int) {
	for _, line := range linesThrough[row][col] {
		discs := &p.discs[line]
		before := lineValue[discs[0]][discs[1]]
		discs[p.turn] += uint8(by) // adding 255 to a uint8 subtracts one
		p.score += lineValue[discs[0]][discs[1]] - before
	}
	if col == centreColumn {
		if p.turn == 0 {
			p.score += by * centreDisc
		} else {
			p.score -= by * centreDisc
		}
	}
}

// wins reports whether a disc in col would complete a line for side. The
// column must be open.
func (p *position) wins(col, side int) bool {
	for _, line := range linesThrough[p.heights[col]][col] {
		if p.discs[line][side] == game.WinLength-1 {
			return true
		}
	}
	return false
}

func (p *position) scoreForTurn() int {
	if p.turn == 0 {
		return p.score
	}
	return -p.score
}

// lineValue is a line's worth to Red, by how many discs Red and Yellow have
// in it.
var lineValue = func() (value [game.WinLength + 1][game.WinLength + 1]int) {
	value[2][0], value[0][2] = openTwo, -openTwo
	value[3][0], value[0][3] = openThree, -openThree
	return value
}()

// linesThrough gives the lines that use each cell, as indexes from 0 to 68.
var linesThrough = func() (through [game.Rows][game.Cols][]int) {
	line := 0
	for row := range game.Rows {
		for col := range game.Cols {
			for _, step := range [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}} {
				const last = game.WinLength - 1
				endRow, endCol := row+last*step[0], col+last*step[1]
				if endRow >= game.Rows || endCol < 0 || endCol >= game.Cols {
					continue
				}
				for i := range game.WinLength {
					cell := &through[row+i*step[0]][col+i*step[1]]
					*cell = append(*cell, line)
				}
				line++
			}
		}
	}
	return through
}()
