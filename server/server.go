package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"sync"
)

func main() {
	chatserver := NewChatServer()
	go chatserver.Broadcaster()
	chatserver.StartServer()
}

type ChatServer struct {
	clients   map[int]chan string
	broadcast chan BroadcastMsg
	mu        sync.Mutex
	nextID    int
}

type BroadcastMsg struct {
	senderID int
	message  string
}

func NewChatServer() *ChatServer {
	return &ChatServer{
		clients:   make(map[int]chan string),
		broadcast: make(chan BroadcastMsg, 10),
		nextID:    0,
	}
}

func (cs *ChatServer) StartServer() {
	listener, err := net.Listen("tcp", "localhost:1234")
	if err != nil {
		log.Fatal("Listener error:", err)
	}
	defer listener.Close()

	fmt.Println("Server running on port 1234...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Connection error:", err)
			continue
		}

		cs.mu.Lock()
		clientID := cs.nextID
		cs.nextID++
		clientChan := make(chan string, 10)
		cs.clients[clientID] = clientChan
		cs.mu.Unlock()

		// Send client ID
		fmt.Fprintf(conn, "YOUR_ID:%d\n", clientID)

		// Broadcast join message (exclude sender)
		cs.broadcast <- BroadcastMsg{
			senderID: clientID,
			message:  fmt.Sprintf("User %d joined", clientID),
		}

		log.Printf("Client %d connected from %s", clientID, conn.RemoteAddr())

		go cs.ServerReader(conn, clientID)
		go cs.ServerWriter(conn, clientChan)
	}
}

func (cs *ChatServer) ServerReader(conn net.Conn, clientID int) {
	defer func() {
		cs.mu.Lock()
		if ch, exists := cs.clients[clientID]; exists {
			delete(cs.clients, clientID)
			close(ch)
		}
		cs.mu.Unlock()

		// Broadcast leave message (exclude sender)
		cs.broadcast <- BroadcastMsg{
			senderID: clientID,
			message:  fmt.Sprintf("User %d left", clientID),
		}
		conn.Close()
		log.Printf("Client %d disconnected", clientID)
	}()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		message := fmt.Sprintf("User %d: %s", clientID, scanner.Text())
		cs.broadcast <- BroadcastMsg{
			senderID: clientID,
			message:  message,
		}
	}
}

func (cs *ChatServer) ServerWriter(conn net.Conn, ch chan string) {
	for msg := range ch {
		_, err := fmt.Fprintln(conn, msg)
		if err != nil {
			return
		}
	}
}

func (cs *ChatServer) Broadcaster() {
	for bMsg := range cs.broadcast {
		cs.mu.Lock()
		for id, channel := range cs.clients {
			// Don't send message back to sender (no self-echo)
			if id != bMsg.senderID {
				select {
				case channel <- bMsg.message:
				default:
					// Channel full, skip
				}
			}
		}
		cs.mu.Unlock()
	}
}
