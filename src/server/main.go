package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
	"sync"

	"github.com/Ahmedabuseta/distributed-sys-assignment/common"
)

type User struct {
	name   string
	addr   string
	conn   *rpc.Client
	msgChan chan common.ChatMessage
}

type Chat struct {
	lock    sync.Mutex
	history []common.ChatMessage
	users   map[string]*User
}

func (chat *Chat) addUser(userID, address string, conn *rpc.Client) *User {
	if chat.users == nil {
		chat.users = make(map[string]*User)
	}

	user := &User{
		name:    userID,
		addr:    address,
		conn:    conn,
		msgChan: make(chan common.ChatMessage, 50),
	}
	chat.users[userID] = user

	// Start sending messages to this user
	go func(u *User) {
		for msg := range u.msgChan {
			var got bool
			if err := u.conn.Call("Client.Receive", msg, &got); err != nil {
				log.Printf("Couldn't send to %s: %v", u.name, err)
				chat.removeUser(u.name)
				goodbyeMsg := common.ChatMessage{
					SenderName: "Server",
					Message:    fmt.Sprintf("User %s left", u.name),
				}
				chat.sendToAll(goodbyeMsg, "")
				return
			}
		}
	}(user)

	return user
}

func (chat *Chat) removeUser(userID string) {
	chat.lock.Lock()
	defer chat.lock.Unlock()
	
	if user, found := chat.users[userID]; found {
		close(user.msgChan)
		if user.conn != nil {
			user.conn.Close()
		}
		delete(chat.users, userID)
	}
}

func (chat *Chat) Register(info common.RegisterArgs, result *bool) error {
	userConn, err := rpc.Dial("tcp", info.Addr)
	if err != nil {
		return err
	}

	chat.lock.Lock()
	if chat.users == nil {
		chat.users = make(map[string]*User)
	}
	
	// Don't allow duplicate userIDs
	if _, alreadyHere := chat.users[info.ID]; alreadyHere {
		chat.lock.Unlock()
		userConn.Close()
		*result = false
		return fmt.Errorf("user %s already registered", info.ID)
	}
	
	newUser := chat.addUser(info.ID, info.Addr, userConn)
	
	// Send them the chat history
	historyCopy := make([]common.ChatMessage, len(chat.history))
	copy(historyCopy, chat.history)
	chat.lock.Unlock()

	// Send history without waiting
	for _, msg := range historyCopy {
		select {
		case newUser.msgChan <- msg:
		default:
			// Channel is full, just skip it
		}
	}

	// Let everyone know someone joined
	joinMsg := common.ChatMessage{
		SenderName: "Server",
		Message:    fmt.Sprintf("User %s joined", info.ID),
	}
	chat.sendToAll(joinMsg, info.ID)

	*result = true
	return nil
}

func (chat *Chat) SendMessage(msg common.ChatMessage, result *bool) error {
	chat.lock.Lock()
	chat.history = append(chat.history, msg)
	chat.lock.Unlock()

	fmt.Printf("%s: %s\n", msg.SenderName, msg.Message)

	// Send to everyone except the person who sent it
	chat.sendToAll(msg, msg.SenderName)

	*result = true
	return nil
}

func (chat *Chat) GetHistory(_ int, result *[]common.ChatMessage) error {
	chat.lock.Lock()
	defer chat.lock.Unlock()
	*result = append([]common.ChatMessage(nil), chat.history...)
	return nil
}

func (chat *Chat) sendToAll(msg common.ChatMessage, skipUser string) {
	chat.lock.Lock()
	allUsers := make([]*User, 0, len(chat.users))
	for userID, user := range chat.users {
		if userID == skipUser {
			continue
		}
		allUsers = append(allUsers, user)
	}
	chat.lock.Unlock()

	// Send to everyone (non-blocking)
	for _, user := range allUsers {
		select {
		case user.msgChan <- msg:
		default:
			// Their channel is full, skip
		}
	}
}

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:1234")
	if err != nil {
		log.Fatal("Couldn't start server:", err)
	}
	fmt.Println("Server running on port 1234...")

	chat := &Chat{}

	rpc.Register(chat)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
