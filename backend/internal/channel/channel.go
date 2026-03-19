// Package channel provides interfaces and implementations for different messaging channels.
package channel

import (
	"context"
	"time"
)

// MessageType represents the type of message
type MessageType string

const (
	MessageTypeText     MessageType = "text"
	MessageTypePhoto    MessageType = "photo"
	MessageTypeDocument MessageType = "document"
	MessageTypeVoice    MessageType = "voice"
	MessageTypeVideo    MessageType = "video"
	MessageTypeSticker  MessageType = "sticker"
)

// Message represents a unified message format across all channels
type Message struct {
	ID         string            // Unique message ID
	ChatID     string            // Chat/conversation ID
	SenderID   string            // Sender's unique ID
	SenderName string            // Sender's display name
	Type       MessageType       // Message type
	Content    string            // Message text content
	MediaURL   string            // URL for media content (photo, voice, etc.)
	Timestamp  time.Time         // Message timestamp
	Metadata   map[string]string // Additional metadata
}

// OutgoingMessage represents a message to be sent to a channel
type OutgoingMessage struct {
	ChatID   string            // Target chat ID
	Type     MessageType       // Message type
	Content  string            // Message text content
	MediaURL string            // URL for media content
	Metadata map[string]string // Additional metadata
}

// ChannelHandler is a function type for handling incoming messages
type ChannelHandler func(ctx context.Context, msg Message) error

// Channel is the interface that all channel implementations must satisfy
type Channel interface {
	// Name returns the channel implementation name
	Name() string

	// Start initializes the channel and begins receiving messages
	// Handlers are called when messages are received
	Start(ctx context.Context, handler ChannelHandler) error

	// Stop gracefully shuts down the channel
	Stop(ctx context.Context) error

	// Send sends a message through the channel
	Send(ctx context.Context, msg OutgoingMessage) error

	// IsConnected returns whether the channel is currently connected
	IsConnected() bool
}

// Factory creates channel instances based on configuration
type Factory interface {
	// Create creates a new channel instance
	Create(config map[string]string) (Channel, error)
}
