package main

import (
	"fmt"
	"net"
	"net/rpc"
	"sync"
)

type Client struct {
	ID   int
	Name string
	// Buffered channel to prevent blocking the sender
	Ch chan MessageArgs
}

type ChatService struct{}

var clients = make(map[int]Client)
var mu sync.Mutex
var idCounter = 0

// joinning chat
func (s *ChatService) Join(name string, reply *JoinReply) error {
	mu.Lock()
	defer mu.Unlock()

	idCounter++
	clientID := idCounter

	newClient := Client{
		ID:   clientID,
		Name: name,
		Ch:   make(chan MessageArgs, 10), // Buffer size 10
	}
	clients[clientID] = newClient

	// Notify others
	joinMsg := MessageArgs{
		SenderID: clientID,
		Name:     "Server",
		Content:  fmt.Sprintf("User [%d] (%s) joined the chat", clientID, name),
	}

	// Broadcast function
	broadcast(joinMsg)

	fmt.Printf("User %s (ID: %d) joined.\n", name, clientID)

	*reply = JoinReply{ID: clientID}
	return nil
}

// sending message to everyone
func (s *ChatService) SendMessage(args MessageArgs, ack *bool) error {
	mu.Lock()
	defer mu.Unlock()

	// Broadcast the message to everyone else
	broadcast(args)

	*ack = true
	return nil
}

func (s *ChatService) ReceiveMessage(id int, reply *MessageArgs) error {
	mu.Lock()
	client, ok := clients[id]
	mu.Unlock()

	if !ok {
		return fmt.Errorf("client not found")
	}

	msg := <-client.Ch

	*reply = msg
	return nil
}

func broadcast(msg MessageArgs) {
	for id, client := range clients {
		if id != msg.SenderID {
			select {
			case client.Ch <- msg:
			default:
			}
		}
	}
}

func main() {
	rpc.Register(new(ChatService))
	listener, _ := net.Listen("tcp", ":1234")
	fmt.Println("Real-time Chat Server started on :1234...")

	for {
		conn, _ := listener.Accept()
		go rpc.ServeConn(conn)
	}
}
