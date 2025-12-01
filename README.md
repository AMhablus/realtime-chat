# Real-Time Chat System

A concurrent TCP chat server built with Go, featuring real-time message broadcasting and user notifications.

## Features

- 🚀 Real-time message broadcasting to all connected clients
- 👥 Multi-client support with unique user IDs
- 📢 Join/leave notifications
- 🔒 Thread-safe client management with Mutex
- ⚡ Non-blocking message delivery using goroutines and channels
- 🎯 No self-echo (clients don't receive their own messages)

## Architecture

- **Server**: Manages client connections, broadcasts messages using channels
- **Client**: Connects to server, sends/receives messages concurrently
- **Concurrency**: Uses goroutines for handling multiple clients and channels for communication

## Getting Started

### Prerequisites
- Go 1.16 or higher

### Running the Server
```bash
cd server
go run server.go
```
Server starts on `localhost:1234`

### Running Clients
Open multiple terminals and run:
```bash
cd client
go run client.go
```

## Usage

1. Start the server
2. Connect multiple clients
3. Type messages in any client - they broadcast to all others
4. Type `exit` to disconnect

### Example Session

**Client 1:**
```
Connected to chat server as user 0!
Type 'exit' to quit.
> hello everyone
>>> User 1 joined
User 1: hi there!
```

**Client 2:**
```
Connected to chat server as user 1!
Type 'exit' to quit.
>>> User 0 joined
User 0: hello everyone
> hi there!
```

## Technical Details

### Key Components

- **Broadcaster goroutine**: Distributes messages to all clients except sender
- **ServerReader**: Reads messages from client connections
- **ServerWriter**: Sends messages to client connections
- **Mutex**: Protects shared client map from race conditions
- **Buffered channels**: Prevents blocking on slow clients

### Concurrency Patterns

- Goroutines per client for concurrent read/write
- Channel-based message broadcasting
- Non-blocking sends with `select` statement
- Mutex for thread-safe map access

## Project Structure

```
.
├── server/
│   └── server.go    # Chat server implementation
└── client/
    └── client.go    # Chat client implementation
```
