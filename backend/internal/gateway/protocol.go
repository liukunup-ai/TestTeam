// Package gateway provides WebSocket server functionality.
package gateway

// Message represents the JSON-RPC style message protocol.
type Message struct {
	Type    string      `json:"type"`              // "req"/"res"/"event"
	ID      string      `json:"id"`                // Unique message ID
	Method  string      `json:"method,omitempty"`  // RPC method name
	Params  interface{} `json:"params,omitempty"`  // Request parameters
	Payload interface{} `json:"payload,omitempty"` // Response payload
	Error   *Error      `json:"error,omitempty"`   // Error information
}

// Error represents an error in the message protocol.
type Error struct {
	Code    int         `json:"code"`           // Error code
	Message string      `json:"message"`        // Error message
	Data    interface{} `json:"data,omitempty"` // Additional error data
}

// Message types
const (
	MessageTypeReq   = "req"
	MessageTypeRes   = "res"
	MessageTypeEvent = "event"
)

// Error codes
const (
	ErrCodeParseError     = -32700
	ErrCodeInvalidRequest = -32600
	ErrCodeMethodNotFound = -32601
	ErrCodeInternalError  = -32603
)

// NewError creates a new Error with the given code and message.
func NewError(code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// NewRequest creates a new request message.
func NewRequest(id, method string, params interface{}) Message {
	return Message{
		Type:   MessageTypeReq,
		ID:     id,
		Method: method,
		Params: params,
	}
}

// NewResponse creates a new response message.
func NewResponse(id string, payload interface{}) Message {
	return Message{
		Type:    MessageTypeRes,
		ID:      id,
		Payload: payload,
	}
}

// NewErrorResponse creates a new error response message.
func NewErrorResponse(id string, err *Error) Message {
	return Message{
		Type:  MessageTypeRes,
		ID:    id,
		Error: err,
	}
}

// NewEvent creates a new event message.
func NewEvent(eventType string, payload interface{}) Message {
	return Message{
		Type:    MessageTypeEvent,
		ID:      eventType,
		Payload: payload,
	}
}

// HeartbeatMessage represents a ping/pong heartbeat message.
type HeartbeatMessage struct {
	Type string `json:"type"` // "ping"/"pong"
	Time int64  `json:"time"` // Timestamp
}

// NewPing creates a new ping heartbeat message.
func NewPing() HeartbeatMessage {
	return HeartbeatMessage{
		Type: "ping",
		Time: now(),
	}
}

// NewPong creates a new pong heartbeat message.
func NewPong() HeartbeatMessage {
	return HeartbeatMessage{
		Type: "pong",
		Time: now(),
	}
}

// now returns current timestamp in milliseconds.
func now() int64 {
	return currentTimeMillis()
}

// currentTimeMillis is a wrapper for time.Now().UnixMilli().
// Made as a variable to allow mocking in tests.
var currentTimeMillis = func() int64 {
	return 0 // Will be replaced with actual implementation
}
