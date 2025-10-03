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
	newGame.AddPlayer(user2.Name) // user 2 is 'o'

	// In a real app, generate a unique ID. For now, use usernames.
	gameID := fmt.Sprintf("%s-vs-%s", user1.Name, user2.Name)
	newGame.ID = gameID

	// Store the game in our hub (important for reconnecting, spectating, etc.)
	m.mu.Lock()
	m.games[gameID] = newGame
	m.mu.Unlock()

	fmt.Printf("Game %s started.\n", gameID)

	// Create a GameSession to handle I/O for this specific game
	session := &Session{
		Game:  newGame,
		users: []*user.User{user1, user2},
	}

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
	s.broadcast("Game starting! You are '%s'. You are '%s'.\n", s.users[0].Name, s.users[1].Name)
	s.broadcast("It's %s's turn (x).\n", s.users[0].Name)
	s.broadcast(s.Game.PrintBoard() + "\n")

	turn := 0 // 0 for user1, 1 for user2

	for s.Game.Status == "playing" {
		currentUser := s.users[turn]

		// Tell the current user it's their turn
		currentUser.Conn.Write([]byte("Your move (enter 0-8): \n"))

		// Read the move from the current user
		reader := bufio.NewReader(currentUser.Conn)
		moveStr, err := reader.ReadString('\n')
		if err != nil {
			// Handle user disconnect during game
			s.broadcast("user %s disconnected. Game over.\n", currentUser.Name)
			return
		}
		// ... (Add logic to parse moveStr to int, validate it, and apply it to the game board) ...
		//parse moveStr
		moveStr = strings.TrimSpace(moveStr)

		move, _ := strconv.Atoi(moveStr)

		if move > 8 || move < 0 {
			fmt.Printf("Invalid move: %d.\n", move)
		} else {
			if turn%2 == 0 {
				s.Game.Board[move] = "x"
			} else {
				s.Game.Board[move] = "o"
			}
		}
		// ... (Check for a winner after the move) ...
		// ... (Announce winner or draw) ...
		if turn > 4 {
			switch s.Game.CheckWinner() {
			case "x":
				s.broadcast("Game end! You are the Winner: %s !" + s.users[0].Name + "\n")
			case "o":
				s.broadcast("Game end! You are the Winner: %s !" + s.users[1].Name + "\n")
			}
		}
		if turn == 8 && s.Game.CheckWinner() == "" {
			s.broadcast("Game end! Draw !" + "\n")
		}
		// ... (Broadcast the updated board to both users) ...
		s.broadcast(s.Game.PrintBoard() + "\n")
		// Switch turns
		turn++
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
