package queue

import (
	"context"
	"testing"

	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

func TestNewQueue(t *testing.T) {
	q := New()

	if q.streamKey != DefaultStreamKey {
		t.Errorf("expected stream key %s, got %s", DefaultStreamKey, q.streamKey)
	}
}

func TestEnqueue(t *testing.T) {
	q := New()
	ctx := context.Background()

	task := msgprotocol.TaskPayload{
		TaskID:   "test-task-1",
		Title:    "Test Task",
		Priority: msgprotocol.PriorityNormal,
	}

	taskID, err := q.Enqueue(ctx, task)
	if err != nil {
		t.Errorf("Enqueue failed: %v", err)
	}
	if taskID == "" {
		t.Error("expected non-empty task ID")
	}
}

func TestDequeue(t *testing.T) {
	q := New()
	ctx := context.Background()

	task := msgprotocol.TaskPayload{
		TaskID:   "test-task-1",
		Title:    "Test Task",
		Priority: msgprotocol.PriorityNormal,
	}

	_, _ = q.Enqueue(ctx, task)

	dequeued, err := q.Dequeue(ctx, "worker-1")
	if err != nil {
		t.Errorf("Dequeue failed: %v", err)
	}
	if dequeued == nil {
		t.Fatal("expected a task")
	}
}

func TestAck(t *testing.T) {
	q := New()
	ctx := context.Background()

	task := msgprotocol.TaskPayload{
		TaskID: "test-task-1",
		Title:  "Test Task",
	}

	taskID, _ := q.Enqueue(ctx, task)

	err := q.Ack(ctx, taskID)
	if err != nil {
		t.Errorf("Ack failed: %v", err)
	}
}

func TestLen(t *testing.T) {
	q := New()
	ctx := context.Background()

	q.Enqueue(ctx, msgprotocol.TaskPayload{TaskID: "1"})
	q.Enqueue(ctx, msgprotocol.TaskPayload{TaskID: "2"})

	length, _ := q.Len(ctx)
	if length != 2 {
		t.Errorf("expected 2, got %d", length)
	}
}
