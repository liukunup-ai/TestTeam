// Package worker provides the Worker Agent implementation for task execution.
package worker

import (
	"fmt"
	"time"

	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

// Worker represents a Worker Agent that executes tasks assigned by the Master.
type Worker struct {
	ID           string                  // Unique worker ID
	Name         string                  // Worker name
	Capabilities []string                // Worker capabilities (e.g., "browser", "api", "data")
	Status       msgprotocol.AgentStatus // Current worker status
	Endpoint     string                  // Worker endpoint for communication
	TenantID     string                  // Tenant ID for multi-tenancy
}

// NewWorker creates a new Worker Agent with the given parameters.
func NewWorker(id, name, endpoint, tenantID string, capabilities []string) *Worker {
	return &Worker{
		ID:           id,
		Name:         name,
		Capabilities: capabilities,
		Status:       msgprotocol.AgentStatusIdle,
		Endpoint:     endpoint,
		TenantID:     tenantID,
	}
}

// GetAgentInfo returns the worker as AgentInfo for communication.
func (w *Worker) GetAgentInfo() msgprotocol.AgentInfo {
	return msgprotocol.AgentInfo{
		ID:       w.ID,
		Name:     w.Name,
		Role:     "worker",
		Status:   w.Status,
		Endpoint: w.Endpoint,
	}
}

// ExecuteTask executes the given task and returns the result.
// This is a synchronous implementation that simulates task execution.
func (w *Worker) ExecuteTask(task msgprotocol.TaskPayload) *msgprotocol.ResultPayload {
	startTime := time.Now()

	// Update status to busy
	w.Status = msgprotocol.AgentStatusBusy

	// Simulate task execution
	// In a real implementation, this would delegate to actual task executors
	result := w.executeTaskLogic(task)

	// Update status back to idle
	w.Status = msgprotocol.AgentStatusIdle

	duration := time.Since(startTime).Milliseconds()
	result.Duration = duration

	return result
}

// executeTaskLogic contains the actual task execution logic.
// This is a placeholder that can be extended with real task execution.
func (w *Worker) executeTaskLogic(task msgprotocol.TaskPayload) *msgprotocol.ResultPayload {
	// Check for task-specific execution handler in data
	if handler, ok := task.Data["handler"]; ok {
		switch handler.(string) {
		case "error":
			return &msgprotocol.ResultPayload{
				TaskID:  task.TaskID,
				Success: false,
				Output:  "Task failed due to error handler",
			}
		case "success":
			return &msgprotocol.ResultPayload{
				TaskID:  task.TaskID,
				Success: true,
				Result:  map[string]interface{}{"message": "Task completed successfully"},
				Output:  "Task completed successfully",
			}
		}
	}

	// Default execution - simulate work based on task complexity
	output := fmt.Sprintf("Worker %s executed task: %s", w.Name, task.Title)

	return &msgprotocol.ResultPayload{
		TaskID:  task.TaskID,
		Success: true,
		Result: map[string]interface{}{
			"worker_id": w.ID,
			"title":     task.Title,
		},
		Output: output,
	}
}

// Register registers the worker with the master agent.
// Returns an error if registration fails.
func (w *Worker) Register() error {
	// Simulate registration logic
	// In a real implementation, this would send a registration message to the master
	if w.ID == "" {
		return fmt.Errorf("worker ID is required for registration")
	}
	if w.TenantID == "" {
		return fmt.Errorf("tenant ID is required for registration")
	}

	// Set status to idle upon successful registration
	w.Status = msgprotocol.AgentStatusIdle

	return nil
}

// Heartbeat sends a heartbeat message to the master.
// Returns an error if heartbeat fails.
func (w *Worker) Heartbeat() error {
	// Simulate heartbeat logic
	// In a real implementation, this would send a heartbeat message to the master
	if w.Status == msgprotocol.AgentStatusOffline {
		return fmt.Errorf("cannot send heartbeat when worker is offline")
	}

	return nil
}

// SetStatus updates the worker status.
func (w *Worker) SetStatus(status msgprotocol.AgentStatus) error {
	// Validate status transition
	if w.Status == msgprotocol.AgentStatusOffline && status != msgprotocol.AgentStatusOffline {
		return fmt.Errorf("cannot change status from offline to %s", status)
	}

	w.Status = status
	return nil
}

// HasCapability checks if the worker has the given capability.
func (w *Worker) HasCapability(capability string) bool {
	for _, c := range w.Capabilities {
		if c == capability {
			return true
		}
	}
	return false
}

// GetLoad returns the current load of the worker (0-100).
// In a real implementation, this would be dynamic based on active tasks.
func (w *Worker) GetLoad() int {
	if w.Status == msgprotocol.AgentStatusBusy {
		return 100
	}
	return 0
}

// SetOffline sets the worker status to offline.
func (w *Worker) SetOffline() {
	w.Status = msgprotocol.AgentStatusOffline
}

// SetOnline sets the worker status to idle (online).
func (w *Worker) SetOnline() {
	if w.Status != msgprotocol.AgentStatusOffline {
		w.Status = msgprotocol.AgentStatusIdle
	}
}
