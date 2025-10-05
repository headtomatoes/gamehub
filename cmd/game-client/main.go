package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"time"
)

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
	startClient()
}
