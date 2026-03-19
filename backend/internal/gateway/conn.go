package gateway

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)


// Connection represents a WebSocket connection.
type Connection struct {
	ID        string
	Conn      *websocket.Conn
	WriteChan chan []byte
	CloseChan chan struct{}
	IsClosed  bool
	mu        sync.RWMutex
}

// ConnectionManager manages all active WebSocket connections.
type ConnectionManager struct {
	connections map[string]*Connection
	mu          sync.RWMutex

	// Callbacks
	OnConnect    func(*Connection)
	OnDisconnect func(*Connection)
	OnMessage    func(*Connection, []byte)

	// Heartbeat settings
	HeartbeatInterval time.Duration
	HeartbeatTimeout  time.Duration

	// Internal
	hub  chan *Connection
	quit chan struct{}
}

// NewConnectionManager creates a new connection manager.
func NewConnectionManager() *ConnectionManager {
	return &ConnectionManager{
		connections:       make(map[string]*Connection),
		HeartbeatInterval: 30 * time.Second,
		HeartbeatTimeout:  60 * time.Second,
		hub:               make(chan *Connection, 1024),
		quit:              make(chan struct{}),
	}
}

// Add adds a new connection to the manager.
func (m *ConnectionManager) Add(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.connections[conn.ID] = conn
}

// Remove removes a connection from the manager.
func (m *ConnectionManager) Remove(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.connections[id]; ok {
		delete(m.connections, id)
	}
}

// Get returns a connection by ID.
func (m *ConnectionManager) Get(id string) (*Connection, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	conn, ok := m.connections[id]
	return conn, ok
}

// GetAll returns all connections.
func (m *ConnectionManager) GetAll() []*Connection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	conns := make([]*Connection, 0, len(m.connections))
	for _, conn := range m.connections {
		conns = append(conns, conn)
	}
	return conns
}

// Count returns the number of active connections.
func (m *ConnectionManager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.connections)
}

// Start starts the connection manager's event loop.
func (m *ConnectionManager) Start() {
	go m.runLoop()
}

// Stop stops the connection manager.
func (m *ConnectionManager) Stop() {
	close(m.quit)
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, conn := range m.connections {
		conn.Close()
	}
}

// Broadcast sends a message to all connections.
func (m *ConnectionManager) Broadcast(data []byte) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, conn := range m.connections {
		conn.Write(data)
	}
}

// Send sends a message to a specific connection.
func (m *ConnectionManager) Send(id string, data []byte) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if conn, ok := m.connections[id]; ok {
		conn.Write(data)
		return true
	}
	return false
}

func (m *ConnectionManager) runLoop() {
	for {
		select {
		case <-m.quit:
			return
		case conn := <-m.hub:
			m.addConnection(conn)
			if m.OnConnect != nil {
				go m.OnConnect(conn)
			}
			go m.handleConnection(conn)
		}
	}
}

func (m *ConnectionManager) addConnection(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.connections[conn.ID] = conn
}

func (m *ConnectionManager) handleConnection(conn *Connection) {
	defer func() {
		conn.Close()
		m.Remove(conn.ID)
		if m.OnDisconnect != nil {
			m.OnDisconnect(conn)
		}
	}()

	// Start heartbeat checker
	heartbeatChan := make(chan struct{})
	go m.startHeartbeat(conn, heartbeatChan)

	// Handle incoming messages
	for {
		_, message, err := conn.Conn.ReadMessage()
		if err != nil {
			return
		}
		if m.OnMessage != nil {
			m.OnMessage(conn, message)
		}
		// Reset heartbeat on received message
		select {
		case heartbeatChan <- struct{}{}:
		default:
		}
	}
}

func (m *ConnectionManager) startHeartbeat(conn *Connection, resetChan chan struct{}) {
	ticker := time.NewTicker(m.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-m.quit:
			return
		case <-resetChan:
			// Reset heartbeat timer on activity
			continue
		case <-ticker.C:
			// Send ping
			ping := NewPing()
			data, err := json.Marshal(ping)
			if err != nil {
				return
			}
			conn.Write(data)
		}
	}
}

// NewConnection creates a new connection.
func NewConnection(id string, conn *websocket.Conn) *Connection {
	return &Connection{
		ID:        id,
		Conn:      conn,
		WriteChan: make(chan []byte, 256),
		CloseChan: make(chan struct{}),
		IsClosed:  false,
	}
}

// Write writes data to the connection.
func (c *Connection) Write(data []byte) bool {
	select {
	case c.WriteChan <- data:
		return true
	default:
		return false
	}
}

// Close closes the connection.
func (c *Connection) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.IsClosed {
		return
	}
	c.IsClosed = true
	close(c.CloseChan)
	c.Conn.Close()
}

// StartWriter starts the write pump for the connection.
func (c *Connection) StartWriter() {
	go func() {
		defer c.Conn.Close()
		for {
			select {
			case <-c.CloseChan:
				return
			case data, ok := <-c.WriteChan:
				if !ok {
					return
				}
				if err := c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
					return
				}
			}
		}
	}()
}
