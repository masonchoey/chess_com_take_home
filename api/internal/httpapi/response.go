package httpapi

import (
	"connect4/internal/bot"
	"connect4/internal/game"
	"connect4/internal/store"
)

// gameResponse is the one shape every game endpoint returns. Players are
// "red", "yellow" or null. Row 0 is the bottom row.
type gameResponse struct {
	ID            string                        `json:"id"`
	Mode          store.Mode                    `json:"mode"`
	Difficulty    *bot.Difficulty               `json:"difficulty"`  // null between two people
	HumanPlayer   *string                       `json:"humanPlayer"` // null between two people
	Status        game.Status                   `json:"status"`
	CurrentPlayer *string                       `json:"currentPlayer"`
	Winner        *string                       `json:"winner"`
	MoveCount     int                           `json:"moveCount"`
	LastMove      *moveResponse                 `json:"lastMove"`
	WinningCells  [][2]int                      `json:"winningCells"`
	Board         [game.Rows][game.Cols]*string `json:"board"`
}

type moveResponse struct {
	Row    int     `json:"row"`
	Column int     `json:"column"`
	Player *string `json:"player"`
}

func toResponse(rec store.Record) gameResponse {
	g := rec.Game
	board := g.Board()
	res := gameResponse{
		ID:            rec.ID,
		Mode:          rec.Mode,
		HumanPlayer:   playerName(rec.HumanPlayer),
		Status:        g.Status(),
		CurrentPlayer: playerName(g.Turn()),
		Winner:        playerName(g.Winner()),
		MoveCount:     g.MoveCount(),
		WinningCells:  [][2]int{},
	}
	if rec.Mode == store.Computer {
		res.Difficulty = &rec.Difficulty
	}
	if last, ok := g.LastMove(); ok {
		res.LastMove = &moveResponse{Row: last.Row, Column: last.Col, Player: playerName(board[last.Row][last.Col])}
	}
	for _, cell := range g.WinningCells() {
		res.WinningCells = append(res.WinningCells, [2]int{cell.Row, cell.Col})
	}
	for row := range board {
		for col, player := range board[row] {
			res.Board[row][col] = playerName(player)
		}
	}
	return res
}

func playerName(p game.Player) *string {
	if p == game.None {
		return nil
	}
	name := p.String()
	return &name
}
