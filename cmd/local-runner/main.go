package main

import (
	"fmt"
	"gamehub/internal/game" // <-- IMPORTANT: Change this to your actual module path
)

func main() {
	// --- Setup ---
	g := game.NewGame()
	fmt.Println("New game created!")
	fmt.Println(g) // This now safely calls your String() method

	g.AddPlayer("Alice")
	g.AddPlayer("Bob")
	fmt.Println("\nPlayers have joined!")
	fmt.Println(g)

	// --- Gameplay ---
	fmt.Println("\n--- Let's Play! ---")
	g.MakeMove(0, 0) // Alice (player 0) plays 'x' at top-left
	g.MakeMove(1, 4) // Bob (player 1) plays 'o' at center
	g.MakeMove(0, 1) // Alice plays 'x'
	g.MakeMove(1, 8) // Bob plays 'o'
	g.MakeMove(0, 2) // Alice plays 'x' to win!

	// --- Check Result ---
	fmt.Println("\nFinal Board:")
	fmt.Println(g.PrintBoard())

	winner := g.CheckWinner()
	if winner != "" {
		fmt.Printf("\nWinner is: %s!\n", winner)
	} else {
		fmt.Println("\nIt's a draw or the game is not over.")
	}

	fmt.Println(g) // Print final game state
}
