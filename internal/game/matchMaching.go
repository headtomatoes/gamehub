package game

import (
	"bufio"
	"fmt"
	"gamehub/internal/user"
	"strconv"
	"strings"
	"sync"
)

// Matchmaker is the central hub for managing users and games.
type Matchmaker struct {
	// We need a mutex to protect access to our shared data,
	// since multiple goroutines (for each user) will access it.
	mu sync.Mutex

	waitingUser *user.User       // Holds the user waiting for a match. nil if no one is waiting.
	games       map[string]*Game // Stores all active games, keyed by game ID.
}

func (m *Matchmaker) FindMatch(newUser *user.User) {
	// mutex to evade race cond
	m.mu.Lock()
	defer m.mu.Unlock()

	fmt.Printf("user '%s' is looking for a match.\n", newUser.Name)

	if m.waitingUser == nil {
		// 3a. No one is waiting. This user becomes the waiting user.
		m.waitingUser = newUser
		newUser.Conn.Write([]byte("You are in the queue. Waiting for an opponent...\n"))
		fmt.Printf("'%s' is now waiting.\n", newUser.Name)
	} else {
		// 3b. Someone is waiting! Create a game.
		user1 := m.waitingUser
		user2 := newUser

		// Clear the waiting slot
		m.waitingUser = nil

		fmt.Printf("Match found! '%s' vs '%s'. Starting game.\n", user1.Name, user2.Name)

		// Start the game in a new goroutine so it doesn't block the matchmaker.
		go m.startGame(user1, user2)
	}

}

// startGame initializes a new game and manages its lifecycle.
func (m *Matchmaker) startGame(user1, user2 *user.User) {
	// Create a new game instance from your game package
	newGame := NewGame()
	newGame.AddPlayer(user1.Name) // user 1 is 'x'
	fmt.Printf("Game '%s' is now playing!\n", user1.Name)
	newGame.AddPlayer(user2.Name) // user 2 is 'o'
	fmt.Printf("Game '%s' is now playing!\n", user2.Name)

	// In a real app, generate a unique ID. For now, use usernames.
	gameID := fmt.Sprintf("%s-vs-%s", user1.Name, user2.Name)
	newGame.ID = gameID

	// Store the game in our hub (important for reconnecting, spectating, etc.)
	m.mu.Lock()
	m.games[gameID] = newGame
	fmt.Printf("Game '%s' is now playing!\n", gameID)
	m.mu.Unlock()

	fmt.Printf("Game %s started.\n", gameID)

	// Create a GameSession to handle I/O for this specific game
	session := &Session{
		Game:  newGame,
		users: []*user.User{user1, user2},
	}

	fmt.Printf("Game session '%s' is now playing!\n", session)
	// Run the game loop
	session.Run()

	// Once the game is over, clean up
	m.mu.Lock()
	delete(m.games, gameID)
	m.mu.Unlock()
	fmt.Printf("Game %s finished and cleaned up.\n", gameID)
}

// Session GameSession manages a single game instance between two users.
type Session struct {
	Game  *Game
	users []*user.User
}

// Run is the main game loop for a session.
func (s *Session) Run() {
	// Notify users that the game has started
	// Send personalized messages
	s.users[0].Conn.Write([]byte(fmt.Sprintf("Game starting! You are '%s' (x).\n", s.users[0].Name)))
	s.users[1].Conn.Write([]byte(fmt.Sprintf("Game starting! You are '%s' (o).\n", s.users[1].Name)))

	turn := 0      // 0 for user1, 1 for user2
	movesMade := 0 // A separate counter for total moves

	// Main game loop
	for s.Game.Status == "playing" {
		// Broadcast the current board state before each turn
		s.broadcast("\n" + s.Game.PrintBoard() + "\n")

		currentPlayer := s.users[turn]
		otherPlayer := s.users[(turn+1)%2]

		// Tell the current user it's their turn
		msg := fmt.Sprintf("It's your turn, %s. Enter move (0-8):\n", currentPlayer.Name)
		currentPlayer.Conn.Write([]byte(msg))
		otherPlayer.Conn.Write([]byte(fmt.Sprintf("Waiting for %s to move...\n", currentPlayer.Name)))

		// Read and process the move
		reader := bufio.NewReader(currentPlayer.Conn)
		moveStr, err := reader.ReadString('\n')
		if err != nil {
			s.broadcast("Player %s disconnected. Game over.\n", currentPlayer.Name)
			s.Game.Status = "finished"
			return
		}

		// 1. Validate input format (is it a number?)
		pos, err := strconv.Atoi(strings.TrimSpace(moveStr))
		if err != nil {
			currentPlayer.Conn.Write([]byte("Invalid input. Please enter a number between 0 and 8.\n"))
			continue // Ask the same player for input again
		}

		// 2. Validate move logic (using your game method)
		err = s.Game.MakeMove(turn, pos)
		if err != nil {
			errorMsg := fmt.Sprintf("Invalid move: %v. Please try again.\n", err)
			currentPlayer.Conn.Write([]byte(errorMsg))
			continue // Ask the same player for input again
		}
		movesMade++

		// 3. Check for a winner
		if movesMade >= 5 { // No winner is possible before 5 moves
			winnerSymbol := s.Game.CheckWinner()
			if winnerSymbol != "" {
				s.Game.Status = "finished"
				s.broadcast("\n" + s.Game.PrintBoard() + "\n") // Show final board
				s.broadcast("Game Over!\n")

				winner := s.users[turn] // The current player must be the winner
				loser := s.users[(turn+1)%2]

				winner.Conn.Write([]byte(fmt.Sprintf("Congratulations %s, you won!\n", winner.Name)))
				loser.Conn.Write([]byte(fmt.Sprintf("Sorry %s, you lost.\n", loser.Name)))
				break // Exit the game loop
			}
		}

		// 4. Check for a draw
		if movesMade == 9 {
			s.Game.Status = "finished"
			s.broadcast("\n" + s.Game.PrintBoard() + "\n") // Show final board
			s.broadcast("Game Over! It's a draw.\n")
			break // Exit the game loop
		}

		// Switch turns
		turn = (turn + 1) % 2
	}
}

// broadcast sends a message to both users in the game.
func (s *Session) broadcast(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	for _, p := range s.users {
		p.Conn.Write([]byte(msg))
	}
}

// Hub Global instance of our matchmaker
var Hub = &Matchmaker{
	games: make(map[string]*Game),
}
