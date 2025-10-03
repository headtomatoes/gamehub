package main

import (
	//`bufio.NewReader` to read from the network connection and `bufio.NewScanner` to read from the user's keyboard
	"bufio"
	"fmt"
	// provides all the necessary tools to work with networking
	"net"
	// provides a way to interact with the operating system.
	"flag"
	"gamehub/internal/game"
	"gamehub/internal/user"
	"os"
	"strings"
	"time"
)

// TCP Server Implementation
func startServer() {
	fmt.Println("Starting TCP server on :8081...")

	// Create a TCP listener on port 8080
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
	defer conn.Close()

	// 1. Get some basic info from the player, like their name.
	conn.Write([]byte("Welcome! Please enter your name:\n"))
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

	// At this point, the FindMatch function will take over.
	// We can keep this goroutine alive to listen for "quit" messages or other non-game commands if needed.
	// For simplicity, this example ends the handleConnection here, as game logic
	// will be handled in a separate goroutine started by FindMatch.
	// In a real app, you might have a loop here listening for chat messages etc.
	// For now, we'll let the game goroutine manage the connection.

}

// TCP Client Implementation
func startClient() {
	fmt.Println("Connecting to TCP server at localhost:8081...")

	// Connect to the server
	conn, err := net.Dial("tcp", "localhost:8081")
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected to server!")
	fmt.Println("Type messages to send (or 'quit' to exit):")

	// Create goroutine to read server responses
	go readServerResponses(conn)

	// Read user input and send to server
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		message := scanner.Text()

		// Send message to server
		_, err := conn.Write([]byte(message + "\n"))
		if err != nil {
			fmt.Println("Error sending message:", err)
			return
		}

		if message == "quit" {
			fmt.Println("Disconnecting from server...")
			time.Sleep(500 * time.Millisecond) // Wait for final response
			return
		}
	}
}

func readServerResponses(conn net.Conn) {
	reader := bufio.NewReader(conn)
	for {
		response, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		fmt.Print("Server response: ", response)
	}
}

func main() {
	// Define a command-line flag to choose the mode
	// go run main.go -mode=server
	// go run main.go -mode=client
	mode := flag.String("mode", "server", "Start in 'server' or 'client' mode")
	flag.Parse()

	// Check the value of the 'mode' flag
	if *mode == "server" {
		startServer()
	} else if *mode == "client" {
		startClient()
	} else {
		fmt.Println("Invalid mode. Please use 'server' or 'client'.")
		os.Exit(1)
	}
}
