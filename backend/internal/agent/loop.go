// Package agent provides the agent runtime infrastructure.
package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/test-agent/backend/internal/logger"
)

// LLMClient is the interface for LLM clients.
type LLMClient interface {
	// Chat sends a chat request to the LLM and returns the response.
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
}

// ChatRequest represents a chat request to the LLM.
type ChatRequest struct {
	Messages []Message
	Tools    []ToolDefinition
}

// ChatResponse represents a chat response from the LLM.
type ChatResponse struct {
	Content      string
	ToolCall     *ToolCall
	FinishReason string
}

// ToolCall represents a tool call from the LLM.
type ToolCall struct {
	ID        string
	Name      string
	Arguments map[string]interface{}
}

// LoopOption configures the Loop.
type LoopOption func(*Loop)

// WithLoopMaxIterations sets the maximum number of iterations.
func WithLoopMaxIterations(max int) LoopOption {
	return func(l *Loop) {
		l.maxIterations = max
	}
}

// Loop represents the AI loop that handles LLM calls and tool execution.
type Loop struct {
	llmClient     LLMClient
	toolRegistry  *ToolRegistry
	maxIterations int
}

// NewLoop creates a new AI loop.
func NewLoop(client LLMClient, registry *ToolRegistry, opts ...LoopOption) *Loop {
	l := &Loop{
		llmClient:     client,
		toolRegistry:  registry,
		maxIterations: 10,
	}

	for _, opt := range opts {
		opt(l)
	}

	return l
}

// Run runs the AI loop for the given session.
func (l *Loop) Run(ctx context.Context, session *Session) error {
	logger.Info(ctx, "Starting agent loop", "session", session.ID)

	for i := 0; i < l.maxIterations; i++ {
		logger.Debug(ctx, "Loop iteration", "iteration", i+1)

		// Get available tools
		tools := l.toolRegistry.GetToolDefinitions()

		// Call LLM
		req := &ChatRequest{
			Messages: session.Messages,
			Tools:    tools,
		}

		resp, err := l.llmClient.Chat(ctx, req)
		if err != nil {
			return fmt.Errorf("LLM chat failed: %w", err)
		}

		// Add assistant response to session
		session.AddMessage("assistant", resp.Content)

		// Check if we should stop
		if resp.FinishReason == "stop" || resp.Content != "" && resp.ToolCall == nil {
			logger.Info(ctx, "Agent loop completed", "iteration", i+1)
			return nil
		}

		// Execute tool if needed
		if resp.ToolCall != nil {
			logger.Info(ctx, "Executing tool", "tool", resp.ToolCall.Name, "id", resp.ToolCall.ID)

			result, err := l.toolRegistry.Execute(ctx, resp.ToolCall.Name, resp.ToolCall.Arguments)
			if err != nil {
				errorMsg := fmt.Sprintf("Tool execution failed: %v", err)
				session.AddMessage("tool", errorMsg)
				logger.Error(ctx, "Tool execution failed", "error", err)
				continue
			}

			// Add tool result to session
			session.AddMessage("tool", result)
			logger.Debug(ctx, "Tool executed successfully", "tool", resp.ToolCall.Name)
		}
	}

	logger.Warn(ctx, "Max iterations reached", "max", l.maxIterations)
	return ErrMaxIterationsReached
}

// Common errors.
var (
	ErrRuntimeNotRunning    = errors.New("runtime is not running")
	ErrMaxIterationsReached = errors.New("max iterations reached")
)
