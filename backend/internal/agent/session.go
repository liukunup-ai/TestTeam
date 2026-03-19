// Package agent provides session management for the application.
package agent

import (
	"time"
)

// Message represents a single message in a session.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Time    int64  `json:"time"`
}

// Session represents a user session with messages.
type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Messages  []Message `json:"messages"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewSession creates a new session with the given user ID.
func NewSession(id, userID string) *Session {
	now := time.Now()
	return &Session{
		ID:        id,
		UserID:    userID,
		Messages:  make([]Message, 0),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// AddMessage adds a message to the session and updates the timestamp.
func (s *Session) AddMessage(role, content string) {
	msg := Message{
		Role:    role,
		Content: content,
		Time:    time.Now().UnixMilli(),
	}
	s.Messages = append(s.Messages, msg)
	s.UpdatedAt = time.Now()
}
