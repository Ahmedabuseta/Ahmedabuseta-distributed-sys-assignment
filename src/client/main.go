package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"os"

	"github.com/Ahmedabuseta/distributed-sys-assignment/common"
)

type MessageReceiver struct{}

// This gets called when the server sends us a message
func (r *MessageReceiver) Receive(incoming common.ChatMessage, ok *bool) error {
	fmt.Printf("\n[Broadcast] %s: %s\nEnter message (or 'exit' to quit): ", incoming.SenderName, incoming.Message)
	*ok = true
	return nil
}

func main() {
	fmt.Print("Enter your name: ")
	var name string
	fmt.Scanln(&name)
	fmt.Printf("Welcome %s! You've joined the chat room. Type a message to see chat history.\n", name)

	// Set up our local server to receive messages
	receiver := &MessageReceiver{}
	rpc.Register(receiver)
	
	// Pick a random port for incoming messages
	localListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal("Couldn't start local listener:", err)
	}
	
	// Handle messages coming from the server
	go func() {
		for {
			conn, err := localListener.Accept()
			if err != nil {
				log.Println("Error accepting connection:", err)
				continue
			}
			go rpc.ServeConn(conn)
		}
	}()

	// Connect to the chat server
	serverConn, err := rpc.Dial("tcp", "127.0.0.1:1234")
	if err != nil {
		log.Fatal("Can't connect to server:", err)
	}
	defer serverConn.Close()

	// Tell the server who we are and where to send messages
	regInfo := common.RegisterArgs{
		ID:   name,
		Addr: localListener.Addr().String(),
	}
	var success bool
	if err := serverConn.Call("Chat.Register", regInfo, &success); err != nil || !success {
		log.Fatal("Couldn't register:", err)
	}

	// Main chat loop
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Enter message (or 'exit' to quit): ")
		scanner.Scan()
		text := scanner.Text()

		if text == "exit" {
			break
		}

		chatMsg := common.ChatMessage{
			SenderName: name,
			Message:    text,
		}

		var sent bool
		if err := serverConn.Call("Chat.SendMessage", chatMsg, &sent); err != nil {
			log.Println("Error sending message:", err)
			continue
		}

		// Get the latest chat history
		var messages []common.ChatMessage
		if err := serverConn.Call("Chat.GetHistory", 1, &messages); err != nil {
			log.Println("Error getting history:", err)
			continue
		}
		
		showMessages(messages)
	}
}

func showMessages(messages []common.ChatMessage) {
	for _, m := range messages {
		fmt.Printf("%s: %s\n", m.SenderName, m.Message)
	}
	fmt.Println("------------------------")
	fmt.Println()
}
