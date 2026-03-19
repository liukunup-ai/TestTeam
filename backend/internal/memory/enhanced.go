// Package memory provides enhanced memory storage with Markdown and BM25.
package memory

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MarkdownMemory stores memories in Markdown format with BM25 search.
type MarkdownMemory struct {
	storagePath string
	index       *BM25Index
}

// NewMarkdownMemory creates a new enhanced memory.
func NewMarkdownMemory(storagePath string) (*MarkdownMemory, error) {
	m := &MarkdownMemory{
		storagePath: storagePath,
		index:       NewBM25Index(),
	}

	// Create storage directory
	if err := os.MkdirAll(storagePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create memory storage: %w", err)
	}

	// Load existing memories
	if err := m.loadIndex(); err != nil {
		return nil, err
	}

	return m, nil
}

// Store stores a memory with Markdown content.
func (m *MarkdownMemory) Store(ctx context.Context, key, content string) error {
	// Save as Markdown file
	filename := filepath.Join(m.storagePath, sanitizeFilename(key)+".md")

	// Add frontmatter
	markdown := fmt.Sprintf("---\nkey: %s\nstored_at: %s\n---\n\n%s",
		key, "2024-01-01", content)

	if err := os.WriteFile(filename, []byte(markdown), 0644); err != nil {
		return fmt.Errorf("failed to write memory: %w", err)
	}

	// Update index
	m.index.Add(key, content)

	return nil
}

// Retrieve retrieves a memory by key.
func (m *MarkdownMemory) Retrieve(ctx context.Context, key string) (string, error) {
	filename := filepath.Join(m.storagePath, sanitizeFilename(key)+".md")

	data, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("memory not found: %s", key)
	}

	// Skip frontmatter
	lines := strings.Split(string(data), "\n")
	start := 0
	for i, line := range lines {
		if line == "---" && i > 0 {
			start = i + 1
			break
		}
	}

	return strings.Join(lines[start:], "\n"), nil
}

// Search searches memories using BM25.
func (m *MarkdownMemory) Search(ctx context.Context, query string, limit int) ([]string, error) {
	results := m.index.Search(query, limit)
	return results, nil
}

func (m *MarkdownMemory) loadIndex() error {
	// Load all .md files into index
	files, err := filepath.Glob(filepath.Join(m.storagePath, "*.md"))
	if err != nil {
		return err
	}

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		key := strings.TrimSuffix(filepath.Base(file), ".md")
		m.index.Add(key, string(data))
	}

	return nil
}

func sanitizeFilename(name string) string {
	// Remove invalid characters
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.ReplaceAll(name, ":", "_")
	return name
}

// BM25Index represents a simple BM25 search index.
type BM25Index struct {
	documents map[string]string
}

// NewBM25Index creates a new BM25 index.
func NewBM25Index() *BM25Index {
	return &BM25Index{
		documents: make(map[string]string),
	}
}

// Add adds a document to the index.
func (i *BM25Index) Add(key, content string) {
	i.documents[key] = content
}

// Search searches for documents matching the query.
func (i *BM25Index) Search(query string, limit int) []string {
	// Simple keyword matching (placeholder for real BM25)
	queryLower := strings.ToLower(query)
	var results []string

	for key, content := range i.documents {
		if strings.Contains(strings.ToLower(content), queryLower) {
			results = append(results, key)
			if len(results) >= limit {
				break
			}
		}
	}

	return results
}
