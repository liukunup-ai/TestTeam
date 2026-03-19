// Package queue provides Redis Stream-based task queue implementation.
// This is an in-memory implementation for testing - replace with Redis in production.
package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

const (
	// DefaultStreamKey is the default Redis stream key for tasks.
	DefaultStreamKey = "agent:tasks"
	// DefaultGroup is the default consumer group name.
	DefaultGroup = "agents"
	// DefaultConsumerPrefix is the prefix for consumer names.
	DefaultConsumerPrefix = "consumer-"
)

// Queue implements a Redis Stream-based task queue.
// This is an in-memory implementation for testing.
type Queue struct {
	mu             sync.RWMutex
	streamKey      string
	consumerGroup  string
	consumerPrefix string
	tasks          map[string]msgprotocol.TaskPayload
	pending        map[string][]string // consumer -> task IDs
}

// New creates a new Queue.
func New() *Queue {
	return &Queue{
		streamKey:      DefaultStreamKey,
		consumerGroup:  DefaultGroup,
		consumerPrefix: DefaultConsumerPrefix,
		tasks:          make(map[string]msgprotocol.TaskPayload),
		pending:        make(map[string][]string),
	}
}

// WithStreamKey sets the stream key.
func WithStreamKey(key string) func(*Queue) {
	return func(q *Queue) {
		q.streamKey = key
	}
}

// WithConsumerGroup sets the consumer group name.
func WithConsumerGroup(group string) func(*Queue) {
	return func(q *Queue) {
		q.consumerGroup = group
	}
}

// WithConsumerPrefix sets the consumer name prefix.
func WithConsumerPrefix(prefix string) func(*Queue) {
	return func(q *Queue) {
		q.consumerPrefix = prefix
	}
}

// EnsureGroup creates the consumer group if it doesn't exist.
func (q *Queue) EnsureGroup(ctx context.Context) error {
	// In-memory implementation - no group needed
	return nil
}

// Enqueue adds a task to the queue.
// Returns the task ID on success.
func (q *Queue) Enqueue(ctx context.Context, task msgprotocol.TaskPayload) (string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	taskData, err := json.Marshal(task)
	if err != nil {
		return "", fmt.Errorf("failed to marshal task: %w", err)
	}

	taskID := fmt.Sprintf("%d-%d", time.Now().UnixNano(), len(q.tasks))
	q.tasks[taskID] = task

	// Also store the raw data
	var taskCopy msgprotocol.TaskPayload
	if err := json.Unmarshal(taskData, &taskCopy); err != nil {
		return "", fmt.Errorf("failed to unmarshal task: %w", err)
	}
	q.tasks[taskID] = taskCopy

	return taskID, nil
}

// Dequeue retrieves a task from the queue for processing.
// Returns nil if no task is available.
func (q *Queue) Dequeue(ctx context.Context, consumer string) (*msgprotocol.TaskPayload, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	// Check pending tasks for this consumer
	if pending, ok := q.pending[consumer]; ok && len(pending) > 0 {
		taskID := pending[0]
		if task, ok := q.tasks[taskID]; ok {
			q.pending[consumer] = pending[1:]
			return &task, nil
		}
	}

	// Get first available task
	for taskID, task := range q.tasks {
		q.pending[consumer] = append(q.pending[consumer], taskID)
		taskCopy := task
		return &taskCopy, nil
	}

	return nil, nil
}

// Ack acknowledges a processed task.
func (q *Queue) Ack(ctx context.Context, taskID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	delete(q.tasks, taskID)
	return nil
}

// Len returns the number of messages in the queue.
func (q *Queue) Len(ctx context.Context) (int64, error) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return int64(len(q.tasks)), nil
}

// Pending returns the number of pending messages for a consumer.
func (q *Queue) Pending(ctx context.Context, consumer string) (int64, error) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return int64(len(q.pending[consumer])), nil
}

// Claim retries a pending message for a different consumer.
func (q *Queue) Claim(ctx context.Context, taskID string, consumer string, minIdleTime time.Duration) error {
	return errors.New("not implemented in in-memory queue")
}

// Close closes the queue.
func (q *Queue) Close() error {
	return nil
}
