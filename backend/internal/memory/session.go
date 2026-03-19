// Package memory provides in-memory storage capabilities for sessions.
package memory

import (
	"fmt"
	"sync"
)

// SessionMemory provides in-memory storage for session-specific data.
// It stores data keyed by session ID and then by memory key.
type SessionMemory struct {
	// sessions is a map of sessionID -> (key -> value)
	sessions map[string]map[string]string
	mu       sync.RWMutex
}

// NewSessionMemory creates a new SessionMemory instance.
func NewSessionMemory() *SessionMemory {
	return &SessionMemory{
		sessions: make(map[string]map[string]string),
	}
}

// Get retrieves the memory value for the given session and key.
func (s *SessionMemory) Get(sessionID, key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[sessionID]
	if !ok {
		return ""
	}
	return session[key]
}

// Set sets the memory value for the given session and key.
func (s *SessionMemory) Set(sessionID, key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.sessions[sessionID] == nil {
		s.sessions[sessionID] = make(map[string]string)
	}
	s.sessions[sessionID][key] = value
}

// Append appends content to an existing memory key for the given session.
// If the key doesn't exist, it creates a new entry with the content.
func (s *SessionMemory) Append(sessionID, key, content string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.sessions[sessionID] == nil {
		s.sessions[sessionID] = make(map[string]string)
	}
	s.sessions[sessionID][key] += content
}

// Clear removes the memory value for the given session and key.
func (s *SessionMemory) Clear(sessionID, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if session, ok := s.sessions[sessionID]; ok {
		delete(session, key)
	}
}

// ClearSession removes all memory data for a given session.
func (s *SessionMemory) ClearSession(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, sessionID)
}

// GetAll returns all memory key-value pairs for a given session.
// Returns nil if session doesn't exist.
func (s *SessionMemory) GetAll(sessionID string) map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[sessionID]
	if !ok {
		return nil
	}

	// Return a copy to prevent external mutation
	result := make(map[string]string)
	for k, v := range session {
		result[k] = v
	}
	return result
}

// GetSession retrieves a session-specific Memory interface.
// This provides a convenient way to work with individual session memory.
func (s *SessionMemory) GetSession(sessionID string) Memory {
	return &sessionMemoryAdapter{
		sessionID: sessionID,
		sm:        s,
	}
}

// sessionMemoryAdapter adapts SessionMemory to the Memory interface
// for a specific session.
type sessionMemoryAdapter struct {
	sessionID string
	sm        *SessionMemory
}

func (a *sessionMemoryAdapter) Get(key string) string {
	return a.sm.Get(a.sessionID, key)
}

func (a *sessionMemoryAdapter) Set(key, value string) {
	a.sm.Set(a.sessionID, key, value)
}

func (a *sessionMemoryAdapter) Append(key, content string) {
	a.sm.Append(a.sessionID, key, content)
}

func (a *sessionMemoryAdapter) Clear(key string) {
	a.sm.Clear(a.sessionID, key)
}

// Ensure SessionMemory implements Memory interface
var _ Memory = (*sessionMemoryAdapter)(nil)

// String returns a string representation of the session memory (for debugging).
func (s *SessionMemory) String() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return fmt.Sprintf("SessionMemory{sessions: %d}", len(s.sessions))
}
