package gateway

import (
	"encoding/json"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Server represents a WebSocket server.
type Server struct {
	addr      string
	upgrader  websocket.Upgrader
	manager   *ConnectionManager
	connected atomic.Int32

	// HTTP server
	httpServer *http.Server
}

// Option is a functional option for configuring the server.
type Option func(*Server)

// WithAddr sets the server address.
func WithAddr(addr string) Option {
	return func(s *Server) {
		s.addr = addr
	}
}

// WithHeartbeatInterval sets the heartbeat interval.
func WithHeartbeatInterval(interval time.Duration) Option {
	return func(s *Server) {
		s.manager.HeartbeatInterval = interval
	}
}

// WithHeartbeatTimeout sets the heartbeat timeout.
func WithHeartbeatTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.manager.HeartbeatTimeout = timeout
	}
}

// WithOnConnect sets the connection callback.
func WithOnConnect(cb func(*Connection)) Option {
	return func(s *Server) {
		s.manager.OnConnect = cb
	}
}

// WithOnDisconnect sets the disconnection callback.
func WithOnDisconnect(cb func(*Connection)) Option {
	return func(s *Server) {
		s.manager.OnDisconnect = cb
	}
}

// WithOnMessage sets the message callback.
func WithOnMessage(cb func(*Connection, []byte)) Option {
	return func(s *Server) {
		s.manager.OnMessage = cb
	}
}

// NewServer creates a new WebSocket server.
func NewServer(opts ...Option) *Server {
	s := &Server{
		addr:    ":8080",
		manager: NewConnectionManager(),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
	}

	for _, opt := range opts {
		opt(s)
	}

	s.httpServer = &http.Server{
		Addr: s.addr,
	}

	return s
}

// Start starts the WebSocket server.
func (s *Server) Start() error {
	// Start connection manager
	s.manager.Start()

	// Register HTTP handler
	http.HandleFunc("/ws", s.handleWebSocket)

	log.Printf("WebSocket server starting on %s", s.addr)

	// Start HTTP server in goroutine
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	return nil
}

// Stop stops the WebSocket server.
func (s *Server) Stop() error {
	s.manager.Stop()
	return s.httpServer.Close()
}

// handleWebSocket handles WebSocket upgrade requests.
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Upgrade connection
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}

	// Create connection ID
	id := uuid.New().String()

	// Create new connection
	connection := NewConnection(id, conn)

	// Add to manager
	s.manager.Add(connection)

	// Increment connected count
	s.connected.Add(1)

	// Start writer
	connection.StartWriter()

	log.Printf("New connection: %s from %s", id, r.RemoteAddr)

	// Handle connection (blocks until closed)
	s.handleConnection(connection)

	// Connection closed
	s.manager.Remove(connection.ID)
	s.connected.Add(-1)

	log.Printf("Connection closed: %s", id)
}

// handleConnection handles messages for a connection.
func (s *Server) handleConnection(conn *Connection) {
	defer conn.Close()

	for {
		// Set read deadline
		conn.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		_, message, err := conn.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Read error: %v", err)
			}
			break
		}

		// Handle message
		s.handleMessage(conn, message)
	}
}

// handleMessage handles an incoming message.
func (s *Server) handleMessage(conn *Connection, data []byte) {
	// Parse message
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		log.Printf("Failed to parse message: %v", err)
		// Send error response
		resp := NewErrorResponse("", NewError(ErrCodeParseError, "Invalid JSON"))
		respData, _ := json.Marshal(resp)
		conn.Write(respData)
		return
	}

	// Log message received
	log.Printf("Received message: type=%s, id=%s, method=%s", msg.Type, msg.ID, msg.Method)

	// Handle based on message type
	switch msg.Type {
	case MessageTypeReq:
		s.handleRequest(conn, msg)
	case MessageTypeEvent:
		s.handleEvent(conn, msg)
	case "ping":
		// Respond with pong
		pong := NewPong()
		pongData, _ := json.Marshal(pong)
		conn.Write(pongData)
	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

// handleRequest handles a request message.
func (s *Server) handleRequest(conn *Connection, msg Message) {
	// TODO: Implement request handling
	// For now, just echo back a response
	resp := NewResponse(msg.ID, map[string]string{
		"status": "ok",
		"method": msg.Method,
	})
	respData, _ := json.Marshal(resp)
	conn.Write(respData)
}

// handleEvent handles an event message.
func (s *Server) handleEvent(conn *Connection, msg Message) {
	// TODO: Implement event handling
	log.Printf("Event received: %s", msg.ID)
}

// Connected returns the number of connected clients.
func (s *Server) Connected() int {
	return int(s.connected.Load())
}

// Addr returns the server address.
func (s *Server) Addr() string {
	return s.addr
}

// Manager returns the connection manager.
func (s *Server) Manager() *ConnectionManager {
	return s.manager
}
