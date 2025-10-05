package main

import (
	"bufio" //`bufio.NewReader` to read from the network connection and `bufio.NewScanner` to read from the user's keyboard
	"fmt"
	pb "gamehub/api/proto"
	"gamehub/internal/game"
	"gamehub/internal/user"
	"io"
	"log"
	"net" // provides all the necessary tools to work with networking
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TCP Server Implementation
func startServer() {
	fmt.Println("Starting TCP server on :8081...")

	// Create a TCP listener on port 8081
	listener, err := net.Listen("tcp", ":8081")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Server listening on :8081")

	for {
		// Accept incoming connections
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		// Handle each connection in a separate goroutine
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	// defer conn.Close() premature end, after game.Hub.FindMatch(u) run then close which is not what we expected
	// one try to close, one try to connect and run => rac condition

	// 1. Get some basic info from the player, like their name.
	conn.Write([]byte("Welcome! Please enter your name:\n"))
	reqBytes, err := io.ReadAll(conn)
	if err != nil {
		log.Println("Error reading request:", err)
	}
	reader := bufio.NewReader(conn)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	u := &user.User{
		Conn: conn,
		Name: name,
	}
	fmt.Printf("Player '%s' connected from %s\n", u.Name, conn.RemoteAddr().String())

	// 2. Add the player to the matchmaking queue.
	game.Hub.FindMatch(u)

	// Keep the goroutine alive - block until connection closes
	// This prevents premature cleanup
	select {}
}

func main() {
	startServer()
}
