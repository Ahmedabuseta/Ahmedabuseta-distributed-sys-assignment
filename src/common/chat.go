package common

type ChatMessage struct {
	SenderName string
	Message    string
}

// What the client sends when registering
type RegisterArgs struct {
	ID   string
	Addr string
}
