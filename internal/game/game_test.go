package game

import (
	"fmt"
	"strings"
	"testing"
)

// TestNewGame verifies that a new game has the correct initial state.
func TestNewGame(t *testing.T) {
	g := NewGame()

	if g.Status != "waiting" {
		t.Errorf("expected status 'waiting', but got '%s'", g.Status)
	}

	if len(g.Players) != 0 {
		t.Errorf("expected 0 players, but got %d", len(g.Players))
	}

	for i, cell := range g.Board {
		if cell != "" {
			t.Errorf("expected board to be empty, but cell %d was '%s'", i, cell)
		}
	}
}

// TestAddPlayer checks the logic for adding players to a game.
func TestAddPlayer(t *testing.T) {
	g := NewGame()

	// Add first player
	err := g.AddPlayer("Alice")
	if err != nil {
		t.Fatalf("should be able to add the first player, but got error: %v", err)
	}
	if len(g.Players) != 1 || g.Players[0] != "Alice" {
		t.Errorf("expected players to be ['Alice'], but got %v", g.Players)
	}
	if g.Status != "waiting" {
		t.Errorf("status should still be 'waiting' with one player, but got '%s'", g.Status)
	}

	// Add second player
	err = g.AddPlayer("Bob")
	if err != nil {
		t.Fatalf("should be able to add the second player, but got error: %v", err)
	}
	if len(g.Players) != 2 || g.Players[1] != "Bob" {
		t.Errorf("expected players to be ['Alice', 'Bob'], but got %v", g.Players)
	}
	if g.Status != "playing" {
		t.Errorf("status should be 'playing' with two players, but got '%s'", g.Status)
	}

	// Try to add a third player (should fail)
	err = g.AddPlayer("Charlie")
	if err == nil {
		t.Errorf("expected an error when adding a third player, but got none")
	}
}

// TestMakeMove covers valid and invalid moves.
func TestMakeMove(t *testing.T) {
	// Setup a game that is ready to play
	g := NewGame()
	g.AddPlayer("Alice")
	g.AddPlayer("Bob") // Status is now "playing"

	// Test case 1: Valid move
	err := g.MakeMove(0, 4) // Player 0 (Alice) moves to center
	if err != nil {
		t.Errorf("expected valid move to succeed, but got error: %v", err)
	}
	if g.Board[4] != "x" {
		t.Errorf("expected board at pos 4 to be 'x', but got '%s'", g.Board[4])
	}

	// Test case 2: Move to an already taken spot
	err = g.MakeMove(1, 4) // Player 1 (Bob) tries to move to center
	if err == nil {
		t.Errorf("expected an error when moving to a taken spot, but got none")
	}

	// Test case 3: Move with invalid position (out of bounds)
	err = g.MakeMove(0, 9)
	if err == nil {
		t.Errorf("expected an error for out-of-bounds position, but got none")
	}

	// Test case 4: Move when game is not in 'playing' state
	finishedGame := NewGame()
	finishedGame.Status = "finished"
	err = finishedGame.MakeMove(0, 0)
	if err == nil {
		t.Errorf("expected an error when making a move on a finished game, but got none")
	}
}

// TestCheckWinner uses table-driven tests to check all winning conditions.
func TestCheckWinner(t *testing.T) {
	testCases := []struct {
		name           string
		board          [9]string
		expectedWinner string
	}{
		{
			name:           "No Winner Yet",
			board:          [9]string{"x", "o", "x", "", "", "", "", "", ""},
			expectedWinner: "",
		},
		{
			name:           "X wins - Top Row",
			board:          [9]string{"x", "x", "x", "o", "o", "", "", "", ""},
			expectedWinner: "x",
		},
		{
			name:           "O wins - Middle Row",
			board:          [9]string{"x", "x", "", "o", "o", "o", "x", "", ""},
			expectedWinner: "o",
		},
		{
			name:           "X wins - Bottom Row",
			board:          [9]string{"o", "o", "", "", "", "", "x", "x", "x"},
			expectedWinner: "x",
		},
		{
			name:           "X wins - Left Column",
			board:          [9]string{"x", "o", "", "x", "o", "", "x", "", ""},
			expectedWinner: "x",
		},
		{
			name:           "O wins - Middle Column",
			board:          [9]string{"x", "o", "", "x", "o", "", "", "o", ""},
			expectedWinner: "o",
		},
		{
			name:           "X wins - Right Column",
			board:          [9]string{"o", "o", "x", "", "", "x", "", "", "x"},
			expectedWinner: "x",
		},
		{
			name:           "X wins - Diagonal TopLeft to BottomRight",
			board:          [9]string{"x", "o", "o", "", "x", "", "", "", "x"},
			expectedWinner: "x",
		},
		{
			name:           "O wins - Diagonal TopRight to BottomLeft",
			board:          [9]string{"x", "x", "o", "", "o", "", "o", "", ""},
			expectedWinner: "o",
		},
		{
			name:           "Draw Game",
			board:          [9]string{"x", "o", "x", "x", "o", "o", "o", "x", "x"},
			expectedWinner: "", // No one wins in a draw
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g := &Game{Board: tc.board}
			winner := g.CheckWinner()
			if winner != tc.expectedWinner {
				t.Errorf("expected winner '%s', but got '%s'", tc.expectedWinner, winner)
			}
		})
	}
}

// TestStringMethod verifies the human-readable string output of the game state.
func TestStringMethod(t *testing.T) {
	// Case 1: New game, no players
	g := NewGame()
	g.ID = "game1"
	expected := "Game ID: game1 | Player 1 (x): none | Player 2 (o): none | Status: waiting"
	if g.String() != expected {
		t.Errorf("String() mismatch.\nExpected: %s\nGot:      %s", expected, g.String())
	}

	// Case 2: One player joined
	g.AddPlayer("Alice")
	expected = "Game ID: game1 | Player 1 (x): Alice | Player 2 (o): none | Status: waiting"
	if g.String() != expected {
		t.Errorf("String() mismatch.\nExpected: %s\nGot:      %s", expected, g.String())
	}

	// Case 3: Two players joined
	g.AddPlayer("Bob")
	expected = "Game ID: game1 | Player 1 (x): Alice | Player 2 (o): Bob | Status: playing"
	if g.String() != expected {
		t.Errorf("String() mismatch.\nExpected: %s\nGot:      %s", expected, g.String())
	}
}

// TestPrintBoard is a simple test to ensure the board prints without errors.
func TestPrintBoard(t *testing.T) {
	g := NewGame() // need player so the game can be start if not then the state dont change
	g.AddPlayer("Alice")
	g.AddPlayer("Bob")
	g.MakeMove(0, 0)
	g.MakeMove(1, 4)

	output := g.PrintBoard()
	fmt.Println(output)
	if !strings.Contains(output, " x ") {
		t.Error("Printed board should contain the 'x' move")
	}
	if !strings.Contains(output, " o ") {
		t.Error("Printed board should contain the 'o' move")
	}
	if !strings.Contains(output, "---+---+---") {
		t.Error("Printed board should contain the row separator")
	}
}
