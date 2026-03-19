// Package gateway provides WebSocket server functionality.
package gateway

import (
	"encoding/json"
	"log"
)

// MessageHandler handles WebSocket message processing.
type MessageHandler struct {
	server *Server
}

// NewMessageHandler creates a new message handler.
func NewMessageHandler(server *Server) *MessageHandler {
	return &MessageHandler{
		server: server,
	}
}

// Handle processes an incoming message.
func (h *MessageHandler) Handle(conn *Connection, data []byte) {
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
		h.handleRequest(conn, msg)
	case MessageTypeEvent:
		h.handleEvent(conn, msg)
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
func (h *MessageHandler) handleRequest(conn *Connection, msg Message) {
	// TODO: Implement request handling based on method
	// For now, just echo back a response
	resp := NewResponse(msg.ID, map[string]string{
		"status": "ok",
		"method": msg.Method,
	})
	respData, _ := json.Marshal(resp)
	conn.Write(respData)
}

// handleEvent handles an event message.
func (h *MessageHandler) handleEvent(conn *Connection, msg Message) {
	// TODO: Implement event handling
	log.Printf("Event received: %s", msg.ID)
}
