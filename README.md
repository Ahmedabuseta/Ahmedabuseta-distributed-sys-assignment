# Distributed Chat System - Assignment 5

A real-time chat application built with Go RPC, featuring concurrent message broadcasting using goroutines and channels.

## Features

- **Real-time Broadcasting**: Messages are instantly broadcasted to all connected clients
- **User Notifications**: Automatic notifications when users join or leave the chat
- **Chat History**: New users receive the complete chat history upon joining
- **Concurrent Processing**: Uses Go goroutines and channels for efficient concurrent message handling
- **Thread-Safe**: Mutex-protected shared state for safe concurrent access

## Architecture

The system consists of three main components:

1. **Server** (`src/server/main.go`): Manages client connections, message history, and broadcasting
2. **Client** (`src/client/main.go`): Connects to the server and handles message sending/receiving
3. **Common** (`src/common/chat.go`): Shared data structures for communication

### How It Works

- Each client registers with the server by providing a unique user ID and callback address
- The server maintains a list of connected clients and their RPC connections
- When a message is sent, the server broadcasts it to all other clients (excluding the sender)
- Each client runs a local RPC server to receive incoming broadcasts
- Messages are sent asynchronously using channels to prevent blocking

## Prerequisites

- Go 1.25.1 or later
- A terminal/command line interface

## Installation

1. Clone the repository:
```bash
git clone https://github.com/Ahmedabuseta/distributed-sys-assignment.git
cd distributed-sys-assignment/assignment-5
```

2. Navigate to the source directory:
```bash
cd src
```

## Usage

### Starting the Server

In one terminal, start the server:
```bash
go run server/main.go
```

You should see:
```
Server running on port 1234...
```

### Starting Clients

In separate terminals, start multiple clients:
```bash
go run client/main.go
```

When prompted, enter a unique name for each client.

### Using the Chat

- Type messages and press Enter to send
- Messages will be broadcasted to all other connected clients
- Type `exit` to quit the client
- When a client joins or leaves, all other clients are notified

## Example Session

**Terminal 1 (Server):**
```
Server running on port 1234...
Alice: Hello everyone!
Bob: Hi Alice!
```

**Terminal 2 (Client - Alice):**
```
Enter your name: Alice
Welcome Alice! You've joined the chat room. Type a message to see chat history.
Enter message (or 'exit' to quit): Hello everyone!
Alice: Hello everyone!
------------------------

[Broadcast] Bob: Hi Alice!
Enter message (or 'exit' to quit): 
```

**Terminal 3 (Client - Bob):**
```
Enter your name: Bob
Welcome Bob! You've joined the chat room. Type a message to see chat history.
[Broadcast] Server: User Alice joined
Enter message (or 'exit' to quit): Hi Alice!
Bob: Hi Alice!
------------------------

[Broadcast] Alice: Hello everyone!
Enter message (or 'exit' to quit): 
```

## Technical Details

### Concurrency Model

- **Goroutines**: Each client connection has a dedicated goroutine for sending messages
- **Channels**: Buffered channels (capacity 50) are used for non-blocking message delivery
- **Mutex**: A mutex protects the shared client map and message history

### RPC Methods

- `Chat.Register`: Registers a new client with the server
- `Chat.SendMessage`: Sends a message and triggers broadcasting
- `Chat.GetHistory`: Retrieves the complete chat history
- `Client.Receive`: Called by the server to deliver messages to clients

### Error Handling

- Connection errors are logged but don't crash the server
- Failed message deliveries result in automatic client cleanup
- Duplicate user IDs are rejected during registration

## Project Structure

```
assignment-5/
├── README.md
└── src/
    ├── go.mod
    ├── client/
    │   └── main.go
    ├── server/
    │   └── main.go
    └── common/
        └── chat.go
```

## Improvements Over Previous Task

This implementation adds real-time broadcasting capabilities:
- Messages are instantly delivered to all clients without polling
- Users are notified when others join or leave
- Chat history is automatically sent to new users
- Efficient concurrent message handling using Go's concurrency primitives

## License

This project is part of a distributed systems course assignment.
