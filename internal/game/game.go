package game

import (
	"fmt"
	"strings"
)

type Game struct {
	ID      string
	Players []string
	Board   [9]string
	Status  string // "waiting", "playing", "finished"
}

// NewGame creates a new game
func NewGame() *Game {
	return &Game{
		ID:      "test_game_1", // In a real app, generate a unique ID
		Players: []string{},
		Board:   [9]string{},
		Status:  "waiting",
	}
}

// AddPlayer adds a player to the game
func (g *Game) AddPlayer(playerName string) error {
	if len(g.Players) >= 2 {
		return fmt.Errorf("game is already full")
	}
	g.Players = append(g.Players, playerName)
	if len(g.Players) == 2 {
		g.Status = "playing"
	}
	return nil
}

// MakeMove places a piece on the board
func (g *Game) MakeMove(playerIndex int, pos int) error {
	if g.Status != "playing" {
		return fmt.Errorf("game is not currently being played")
	}
	if playerIndex < 0 || playerIndex > 1 {
		return fmt.Errorf("invalid player index")
	}
	if pos < 0 || pos > 8 {
		return fmt.Errorf("invalid position: %d. must be between 0 and 8", pos)
	}
	if g.Board[pos] != "" {
		return fmt.Errorf("position %d is already taken", pos)
	}

	symbol := "x"
	if playerIndex == 1 {
		symbol = "o"
	}

	g.Board[pos] = symbol
	return nil
}

// CheckWinner checks for a winner and returns "x", "o", or ""
func (g *Game) CheckWinner() string {
	winConditions := [][]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // Rows
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // Columns
		{0, 4, 8}, {2, 4, 6}, // Diagonals
	}

	for _, combo := range winConditions {
		if g.Board[combo[0]] != "" && g.Board[combo[0]] == g.Board[combo[1]] && g.Board[combo[1]] == g.Board[combo[2]] {
			g.Status = "finished"
			return g.Board[combo[0]] // Return "x" or "o"
		}
	}
	return "" // No winner
}

// PrintBoard A helper to print the board visually
func (g *Game) PrintBoard() string {
	var boardStr strings.Builder
	for i := 0; i < 9; i++ {
		cell := g.Board[i]
		if cell == "" {
			cell = " " // Use a space for empty cells for better alignment
		}
		boardStr.WriteString(fmt.Sprintf(" %s ", cell))
		if (i+1)%3 == 0 {
			if i < 8 {
				boardStr.WriteString("\n---+---+---\n")
			}
		} else {
			boardStr.WriteString("|")
		}
	}
	return boardStr.String()
}

// The safe String() method
func (g *Game) String() string {
	player1 := "none"
	player2 := "none"
	if len(g.Players) > 0 {
		player1 = g.Players[0]
	}
	if len(g.Players) > 1 {
		player2 = g.Players[1]
	}
	return fmt.Sprintf("Game ID: %s | Player 1 (x): %s | Player 2 (o): %s | Status: %s", g.ID, player1, player2, g.Status)
}
