// Package storage provides session storage operations.
package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/test-agent/backend/internal/agent"
)

// SessionStorage provides operations for session persistence.
type SessionStorage struct{}

// NewSessionStorage creates a new SessionStorage instance.
func NewSessionStorage() *SessionStorage {
	return &SessionStorage{}
}

// Save saves a session to the database.
func (s *SessionStorage) Save(session *agent.Session) error {
	messagesJSON, err := json.Marshal(session.Messages)
	if err != nil {
		return fmt.Errorf("failed to marshal messages: %w", err)
	}

	query := `
		INSERT OR REPLACE INTO sessions (id, user_id, messages, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err = DB.Exec(query,
		session.ID,
		session.UserID,
		string(messagesJSON),
		session.CreatedAt.Format(time.RFC3339),
		session.UpdatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}
	return nil
}

// GetByID retrieves a session by its ID.
func (s *SessionStorage) GetByID(id string) (*agent.Session, error) {
	query := `SELECT id, user_id, messages, created_at, updated_at FROM sessions WHERE id = ?`
	row := DB.QueryRow(query, id)

	var session agent.Session
	var messagesJSON string
	var createdAtStr, updatedAtStr string

	err := row.Scan(&session.ID, &session.UserID, &messagesJSON, &createdAtStr, &updatedAtStr)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	if err := json.Unmarshal([]byte(messagesJSON), &session.Messages); err != nil {
		return nil, fmt.Errorf("failed to unmarshal messages: %w", err)
	}

	session.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
	session.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

	return &session, nil
}

// GetByUserID retrieves all sessions for a user.
func (s *SessionStorage) GetByUserID(userID string) ([]*agent.Session, error) {
	query := `SELECT id, user_id, messages, created_at, updated_at FROM sessions WHERE user_id = ? ORDER BY updated_at DESC`
	rows, err := DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query sessions: %w", err)
	}
	defer rows.Close()

	var sessions []*agent.Session
	for rows.Next() {
		var session agent.Session
		var messagesJSON string
		var createdAtStr, updatedAtStr string

		if err := rows.Scan(&session.ID, &session.UserID, &messagesJSON, &createdAtStr, &updatedAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan session: %w", err)
		}

		if err := json.Unmarshal([]byte(messagesJSON), &session.Messages); err != nil {
			return nil, fmt.Errorf("failed to unmarshal messages: %w", err)
		}

		session.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		session.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		sessions = append(sessions, &session)
	}

	return sessions, nil
}

// Delete deletes a session by its ID.
func (s *SessionStorage) Delete(id string) error {
	query := `DELETE FROM sessions WHERE id = ?`
	result, err := DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// List retrieves all sessions.
func (s *SessionStorage) List() ([]*agent.Session, error) {
	query := `SELECT id, user_id, messages, created_at, updated_at FROM sessions ORDER BY updated_at DESC`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query sessions: %w", err)
	}
	defer rows.Close()

	var sessions []*agent.Session
	for rows.Next() {
		var session agent.Session
		var messagesJSON string
		var createdAtStr, updatedAtStr string

		if err := rows.Scan(&session.ID, &session.UserID, &messagesJSON, &createdAtStr, &updatedAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan session: %w", err)
		}

		if err := json.Unmarshal([]byte(messagesJSON), &session.Messages); err != nil {
			return nil, fmt.Errorf("failed to unmarshal messages: %w", err)
		}

		session.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		session.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		sessions = append(sessions, &session)
	}

	return sessions, nil
}
