package main

import (
	"bufio"
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strings"
)

func main() {
	client, err := rpc.Dial("tcp", "localhost:1234")
	if err != nil {
		log.Fatal("Connection error:", err)
	}

	// 1. Join Step
	fmt.Print("Enter your name: ")
	var name string
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		name = strings.TrimSpace(scanner.Text())
	}

	var joinReply JoinReply
	err = client.Call("ChatService.Join", name, &joinReply)
	if err != nil {
		log.Fatal("Join error:", err)
	}

	myID := joinReply.ID
	fmt.Printf("You joined as %s (ID: %d)\n", name, myID)

	// 2. Background Listener (Goroutine) [cite: 29-30]
	go func() {
		for {
			var msg MessageArgs
			err := client.Call("ChatService.ReceiveMessage", myID, &msg)
			if err != nil {
				fmt.Println("Server disconnected or error:", err)
				os.Exit(1)
			}
			fmt.Printf("\n[%s]: %s\nEnter message: ", msg.Name, msg.Content)
		}
	}()

	// 3. Main Sender Loop
	for {
		fmt.Print("Enter message: ")
		if !scanner.Scan() {
			break
		}
		text := scanner.Text()

		if strings.ToLower(text) == "exit" {
			break
		}

		args := MessageArgs{
			SenderID: myID,
			Name:     name,
			Content:  text,
		}
		var ack bool
		client.Call("ChatService.SendMessage", args, &ack)
	}
}
