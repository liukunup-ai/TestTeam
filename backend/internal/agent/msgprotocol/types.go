// Package msgprotocol provides message types and serialization for multi-agent collaboration.
package msgprotocol

import (
	"time"

	"github.com/google/uuid"
)

// Message types for multi-agent collaboration
const (
	// Task messages
	MsgTypeTaskAssign   = "task_assign"
	MsgTypeTaskProgress = "task_progress"
	MsgTypeTaskComplete = "task_complete"
	MsgTypeTaskFail     = "task_fail"

	// Agent lifecycle messages
	MsgTypeRegister     = "register"
	MsgTypeHeartbeat    = "heartbeat"
	MsgTypeStatusUpdate = "status_update"

	// Generic message types
	MsgTypeResponse = "response"
	MsgTypeError    = "error"
)

// AgentStatus represents the status of an agent
type AgentStatus string

const (
	AgentStatusIdle    AgentStatus = "idle"
	AgentStatusBusy    AgentStatus = "busy"
	AgentStatusOffline AgentStatus = "offline"
)

// Priority levels for tasks
type Priority int

const (
	PriorityLow      Priority = 1
	PriorityNormal   Priority = 5
	PriorityHigh     Priority = 10
	PriorityCritical Priority = 20
)

// BaseMessage is the base message structure for all agent messages
type BaseMessage struct {
	ID        string     `json:"id"`               // Unique message ID
	Type      string     `json:"type"`             // Message type
	Timestamp time.Time  `json:"timestamp"`        // Message timestamp
	Source    AgentInfo  `json:"source"`           // Source agent
	Target    *AgentInfo `json:"target,omitempty"` // Target agent (optional for broadcast)
	TenantID  string     `json:"tenant_id"`        // Tenant ID for multi-tenancy
}

// AgentInfo contains information about an agent
type AgentInfo struct {
	ID       string      `json:"id"`                 // Agent ID
	Name     string      `json:"name"`               // Agent name
	Role     string      `json:"role"`               // Agent role (coordinator, worker, etc.)
	Status   AgentStatus `json:"status"`             // Agent status
	Endpoint string      `json:"endpoint,omitempty"` // Agent endpoint for direct communication
}

// TaskAssign represents a task assignment message
type TaskAssign struct {
	BaseMessage
	Payload TaskPayload `json:"payload"` // Task payload
}

// TaskPayload contains the actual task data
type TaskPayload struct {
	TaskID      string                 `json:"task_id"`              // Unique task ID
	Title       string                 `json:"title"`                // Task title
	Description string                 `json:"description"`          // Task description
	Data        map[string]interface{} `json:"data,omitempty"`       // Task-specific data
	Priority    Priority               `json:"priority"`             // Task priority
	Deadline    *time.Time             `json:"deadline,omitempty"`   // Task deadline
	DependsOn   []string               `json:"depends_on,omitempty"` // Task dependencies
}

// TaskProgress represents a task progress update message
type TaskProgress struct {
	BaseMessage
	Payload ProgressPayload `json:"payload"` // Progress payload
}

// ProgressPayload contains progress information
type ProgressPayload struct {
	TaskID   string                 `json:"task_id"`           // Task ID
	Progress int                    `json:"progress"`          // Progress percentage (0-100)
	Status   string                 `json:"status"`            // Status (running, waiting, blocked)
	Message  string                 `json:"message"`           // Progress message
	Details  map[string]interface{} `json:"details,omitempty"` // Additional details
}

// TaskComplete represents a task completion message
type TaskComplete struct {
	BaseMessage
	Payload ResultPayload `json:"payload"` // Result payload
}

// ResultPayload contains task result information
type ResultPayload struct {
	TaskID   string                 `json:"task_id"`          // Task ID
	Success  bool                   `json:"success"`          // Whether task succeeded
	Result   map[string]interface{} `json:"result,omitempty"` // Task result data
	Output   string                 `json:"output,omitempty"` // Task output
	Duration int64                  `json:"duration"`         // Task duration in milliseconds
}

// TaskFail represents a task failure message
type TaskFail struct {
	BaseMessage
	Payload ErrorPayload `json:"payload"` // Error payload
}

// ErrorPayload contains error information
type ErrorPayload struct {
	TaskID    string                 `json:"task_id"`           // Task ID
	Error     string                 `json:"error"`             // Error message
	Code      int                    `json:"code"`              // Error code
	Details   map[string]interface{} `json:"details,omitempty"` // Additional error details
	Retriable bool                   `json:"retriable"`         // Whether the error is retriable
}

// Register represents an agent registration message
type Register struct {
	BaseMessage
	Payload RegisterPayload `json:"payload"` // Registration payload
}

// RegisterPayload contains registration information
type RegisterPayload struct {
	Agent        AgentInfo `json:"agent"`        // Agent information
	Capabilities []string  `json:"capabilities"` // Agent capabilities
	Version      string    `json:"version"`      // Agent version
}

// Heartbeat represents a heartbeat message
type Heartbeat struct {
	BaseMessage
	Payload HeartbeatPayload `json:"payload"` // Heartbeat payload
}

// HeartbeatPayload contains heartbeat information
type HeartbeatPayload struct {
	Status      AgentStatus `json:"status"`       // Current agent status
	Load        int         `json:"load"`         // Agent load (0-100)
	ActiveTasks []string    `json:"active_tasks"` // Active task IDs
}

// StatusUpdate represents an agent status update message
type StatusUpdate struct {
	BaseMessage
	Payload StatusPayload `json:"payload"` // Status payload
}

// StatusPayload contains status information
type StatusPayload struct {
	Status   AgentStatus            `json:"status"`             // New status
	Metadata map[string]interface{} `json:"metadata,omitempty"` // Additional metadata
	Reason   string                 `json:"reason,omitempty"`   // Status change reason
}

// Response represents a generic response message
type Response struct {
	BaseMessage
	Payload ResponsePayload `json:"payload"` // Response payload
}

// ResponsePayload contains response information
type ResponsePayload struct {
	RefID   string                 `json:"ref_id"`          // Reference message ID
	Success bool                   `json:"success"`         // Whether operation succeeded
	Data    map[string]interface{} `json:"data,omitempty"`  // Response data
	Error   *ResponseError         `json:"error,omitempty"` // Error information
}

// ResponseError represents an error in a response
type ResponseError struct {
	Code    int         `json:"code"`           // Error code
	Message string      `json:"message"`        // Error message
	Data    interface{} `json:"data,omitempty"` // Additional error data
}

// NewBaseMessage creates a new base message with generated ID and timestamp
func NewBaseMessage(msgType, tenantID string, source AgentInfo) BaseMessage {
	return BaseMessage{
		ID:        uuid.New().String(),
		Type:      msgType,
		Timestamp: time.Now(),
		Source:    source,
		TenantID:  tenantID,
	}
}

// NewTaskAssign creates a new task assignment message
func NewTaskAssign(tenantID string, source, target AgentInfo, payload TaskPayload) TaskAssign {
	msg := NewBaseMessage(MsgTypeTaskAssign, tenantID, source)
	msg.Target = &target
	return TaskAssign{
		BaseMessage: msg,
		Payload:     payload,
	}
}

// NewTaskProgress creates a new task progress message
func NewTaskProgress(tenantID string, source AgentInfo, payload ProgressPayload) TaskProgress {
	return TaskProgress{
		BaseMessage: NewBaseMessage(MsgTypeTaskProgress, tenantID, source),
		Payload:     payload,
	}
}

// NewTaskComplete creates a new task complete message
func NewTaskComplete(tenantID string, source AgentInfo, payload ResultPayload) TaskComplete {
	return TaskComplete{
		BaseMessage: NewBaseMessage(MsgTypeTaskComplete, tenantID, source),
		Payload:     payload,
	}
}

// NewTaskFail creates a new task fail message
func NewTaskFail(tenantID string, source AgentInfo, payload ErrorPayload) TaskFail {
	return TaskFail{
		BaseMessage: NewBaseMessage(MsgTypeTaskFail, tenantID, source),
		Payload:     payload,
	}
}

// NewRegister creates a new registration message
func NewRegister(tenantID string, source AgentInfo, payload RegisterPayload) Register {
	return Register{
		BaseMessage: NewBaseMessage(MsgTypeRegister, tenantID, source),
		Payload:     payload,
	}
}

// NewHeartbeat creates a new heartbeat message
func NewHeartbeat(tenantID string, source AgentInfo, payload HeartbeatPayload) Heartbeat {
	return Heartbeat{
		BaseMessage: NewBaseMessage(MsgTypeHeartbeat, tenantID, source),
		Payload:     payload,
	}
}

// NewStatusUpdate creates a new status update message
func NewStatusUpdate(tenantID string, source AgentInfo, payload StatusPayload) StatusUpdate {
	return StatusUpdate{
		BaseMessage: NewBaseMessage(MsgTypeStatusUpdate, tenantID, source),
		Payload:     payload,
	}
}

// NewResponse creates a new response message
func NewResponse(tenantID string, source AgentInfo, payload ResponsePayload) Response {
	return Response{
		BaseMessage: NewBaseMessage(MsgTypeResponse, tenantID, source),
		Payload:     payload,
	}
}
