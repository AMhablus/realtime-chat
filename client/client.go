package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:1234")
	if err != nil {
		log.Fatal("Connection error:", err)
	}
	defer conn.Close()

	var myID int

	// Read the ID from server
	scanner := bufio.NewScanner(conn)
	if scanner.Scan() {
		line := scanner.Text()
		// Use Sscanf instead of Scanf
		_, err := fmt.Sscanf(line, "YOUR_ID:%d", &myID)
		if err != nil {
			log.Fatal("Failed to parse client ID:", err)
		}
	} else {
		log.Fatal("Failed to receive client ID")
	}

	fmt.Printf("Connected to chat server as user %d!\n", myID)
	fmt.Println("Type 'exit' to quit.")
	fmt.Print("> ")

	// Receive messages from server
	go func() {
		for scanner.Scan() {
			msg := scanner.Text()

			// Clear the current input line and print the message
			fmt.Print("\r\033[K") // Clear line

			if strings.Contains(msg, "joined") || strings.Contains(msg, "left") {
				fmt.Println(">>>", msg)
			} else {
				fmt.Println(msg)
			}

			// Reprint the prompt
			fmt.Print("> ")
		}
	}()

	// Read messages from user and send to server
	reader := bufio.NewReader(os.Stdin)

	for {
		text, err := reader.ReadString('\n')
		if err != nil {
			log.Println("Error reading input:", err)
			break
		}
		text = strings.TrimSpace(text)

		if text == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		// Only send non-empty messages
		if text != "" {
			_, err = fmt.Fprintln(conn, text)
			if err != nil {
				log.Println("Error sending message:", err)
				break
			}
		}

		fmt.Print("> ")
	}
}
