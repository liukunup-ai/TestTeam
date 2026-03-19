// Package agent provides the agent runtime infrastructure.
package agent

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/test-agent/backend/internal/logger"
)

// Tool is the interface that tools must implement.
type Tool interface {
	// Name returns the tool name.
	Name() string
	// Description returns the tool description.
	Description() string
	// Execute executes the tool with the given arguments.
	Execute(ctx context.Context, args map[string]interface{}) (string, error)
}

// ToolFunc is a function wrapper that implements Tool.
type ToolFunc struct {
	name        string
	description string
	fn          func(ctx context.Context, args map[string]interface{}) (string, error)
}

// Name returns the tool name.
func (t *ToolFunc) Name() string {
	return t.name
}

// Description returns the tool description.
func (t *ToolFunc) Description() string {
	return t.description
}

// Execute executes the tool.
func (t *ToolFunc) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	return t.fn(ctx, args)
}

// ToolDefinition represents a tool definition for LLM function calling.
type ToolDefinition struct {
	Type     string `json:"type"`
	Function struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Parameters  struct {
			Type       string `json:"type"`
			Properties map[string]struct {
				Type        string `json:"type"`
				Description string `json:"description"`
			} `json:"properties"`
			Required []string `json:"required"`
		} `json:"parameters"`
	} `json:"function"`
}

// ToolRegistry manages tool registration and execution.
type ToolRegistry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

// NewToolRegistry creates a new tool registry.
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]Tool),
	}
}

// Register registers a tool.
func (r *ToolRegistry) Register(tool Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if tool == nil {
		return errors.New("tool cannot be nil")
	}

	name := tool.Name()
	if name == "" {
		return errors.New("tool name cannot be empty")
	}

	if _, exists := r.tools[name]; exists {
		return fmt.Errorf("tool already registered: %s", name)
	}

	r.tools[name] = tool
	logger.Debug(context.Background(), "Tool registered", "name", name)

	return nil
}

// RegisterFunc registers a tool function.
func (r *ToolRegistry) RegisterFunc(name, description string, fn func(ctx context.Context, args map[string]interface{}) (string, error)) error {
	return r.Register(&ToolFunc{
		name:        name,
		description: description,
		fn:          fn,
	})
}

// Unregister unregisters a tool by name.
func (r *ToolRegistry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tools[name]; !exists {
		return fmt.Errorf("tool not found: %s", name)
	}

	delete(r.tools, name)
	logger.Debug(context.Background(), "Tool unregistered", "name", name)

	return nil
}

// Get returns a tool by name.
func (r *ToolRegistry) Get(name string) (Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tool, exists := r.tools[name]
	if !exists {
		return nil, fmt.Errorf("tool not found: %s", name)
	}

	return tool, nil
}

// Execute executes a tool by name with the given arguments.
func (r *ToolRegistry) Execute(ctx context.Context, name string, args map[string]interface{}) (string, error) {
	tool, err := r.Get(name)
	if err != nil {
		return "", err
	}

	return tool.Execute(ctx, args)
}

// List returns all registered tool names.
func (r *ToolRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}

	return names
}

// GetToolDefinitions returns tool definitions for LLM function calling.
func (r *ToolRegistry) GetToolDefinitions() []ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	defs := make([]ToolDefinition, 0, len(r.tools))
	for _, tool := range r.tools {
		def := ToolDefinition{}
		def.Type = "function"
		def.Function.Name = tool.Name()
		def.Function.Description = tool.Description()
		def.Function.Parameters.Type = "object"
		def.Function.Parameters.Properties = make(map[string]struct {
			Type        string `json:"type"`
			Description string `json:"description"`
		})
		def.Function.Parameters.Required = []string{}
		defs = append(defs, def)
	}

	return defs
}
