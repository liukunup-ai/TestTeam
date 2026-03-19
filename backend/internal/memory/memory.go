// Package memory provides in-memory storage capabilities for sessions.
package memory

// Memory defines the interface for in-memory storage operations.
type Memory interface {
	// Get retrieves the value for the given key.
	// Returns empty string if key doesn't exist.
	Get(key string) string

	// Set sets the value for the given key.
	Set(key, value string)

	// Append appends content to an existing key.
	// If key doesn't exist, it creates a new entry.
	Append(key, content string)

	// Clear removes the value for the given key.
	// Does nothing if key doesn't exist.
	Clear(key string)
}
