// Package agent provides the agent runtime infrastructure.
package agent

import (
	"context"
	"sync"

	"github.com/test-agent/backend/internal/logger"
)

// Runtime represents the agent runtime that manages agent execution.
type Runtime struct {
	mu            sync.RWMutex
	running       bool
	toolRegistry  *ToolRegistry
	llmClient     LLMClient
	maxIterations int
	stopCh        chan struct{}
}

// RuntimeOption configures the Runtime.
type RuntimeOption func(*Runtime)

// WithLLMClient sets the LLM client for the runtime.
func WithLLMClient(client LLMClient) RuntimeOption {
	return func(r *Runtime) {
		r.llmClient = client
	}
}

// WithMaxIterations sets the maximum number of iterations for the agent loop.
func WithMaxIterations(max int) RuntimeOption {
	return func(r *Runtime) {
		r.maxIterations = max
	}
}

// NewRuntime creates a new agent runtime.
func NewRuntime(opts ...RuntimeOption) *Runtime {
	r := &Runtime{
		running:       false,
		toolRegistry:  NewToolRegistry(),
		maxIterations: 10,
		stopCh:        make(chan struct{}),
	}

	for _, opt := range opts {
		opt(r)
	}

	return r
}

// Start starts the agent runtime.
func (r *Runtime) Start(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.running {
		return nil
	}

	r.running = true
	logger.Info(ctx, "Agent runtime started")

	return nil
}

// Stop stops the agent runtime.
func (r *Runtime) Stop(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.running {
		return nil
	}

	close(r.stopCh)
	r.stopCh = make(chan struct{})
	r.running = false

	logger.Info(ctx, "Agent runtime stopped")

	return nil
}

// IsRunning returns whether the runtime is running.
func (r *Runtime) IsRunning() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.running
}

// ToolRegistry returns the tool registry.
func (r *Runtime) ToolRegistry() *ToolRegistry {
	return r.toolRegistry
}

// LLMClient returns the LLM client.
func (r *Runtime) LLMClient() LLMClient {
	return r.llmClient
}

// RunAgent runs an agent with the given session.
func (r *Runtime) RunAgent(ctx context.Context, session *Session) error {
	if !r.running {
		return ErrRuntimeNotRunning
	}

	loop := NewLoop(r.llmClient, r.toolRegistry, WithLoopMaxIterations(r.maxIterations))
	return loop.Run(ctx, session)
}
