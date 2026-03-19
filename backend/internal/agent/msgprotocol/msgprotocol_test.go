// Package msgprotocol provides message types and serialization for multi-agent collaboration.
package msgprotocol

import (
	"strings"
	"testing"
	"time"
)

func TestNewBaseMessage(t *testing.T) {
	source := AgentInfo{
		ID:     "agent-1",
		Name:   "TestAgent",
		Role:   "worker",
		Status: AgentStatusIdle,
	}

	msg := NewBaseMessage(MsgTypeTaskAssign, "tenant-1", source)

	if msg.ID == "" {
		t.Error("expected non-empty message ID")
	}
	if msg.Type != MsgTypeTaskAssign {
		t.Errorf("expected type %s, got %s", MsgTypeTaskAssign, msg.Type)
	}
	if msg.TenantID != "tenant-1" {
		t.Errorf("expected tenant ID %s, got %s", "tenant-1", msg.TenantID)
	}
	if msg.Source.ID != "agent-1" {
		t.Errorf("expected source ID %s, got %s", "agent-1", msg.Source.ID)
	}
	if msg.Timestamp.IsZero() {
		t.Error("expected non-zero timestamp")
	}
}

func TestNewTaskAssign(t *testing.T) {
	source := AgentInfo{ID: "coordinator", Name: "Coordinator", Role: "coordinator", Status: AgentStatusIdle}
	target := AgentInfo{ID: "worker-1", Name: "Worker1", Role: "worker", Status: AgentStatusIdle}
	payload := TaskPayload{
		TaskID:      "task-1",
		Title:       "Test Task",
		Description: "Test task description",
		Priority:    PriorityHigh,
		Data:        map[string]interface{}{"key": "value"},
	}

	msg := NewTaskAssign("tenant-1", source, target, payload)

	if msg.Type != MsgTypeTaskAssign {
		t.Errorf("expected type %s, got %s", MsgTypeTaskAssign, msg.Type)
	}
	if msg.Payload.TaskID != "task-1" {
		t.Errorf("expected task ID %s, got %s", "task-1", msg.Payload.TaskID)
	}
	if msg.Payload.Priority != PriorityHigh {
		t.Errorf("expected priority %d, got %d", PriorityHigh, msg.Payload.Priority)
	}
	if msg.Target == nil || msg.Target.ID != "worker-1" {
		t.Error("expected target agent to be set")
	}
}

func TestNewTaskProgress(t *testing.T) {
	source := AgentInfo{ID: "worker-1", Name: "Worker1", Role: "worker", Status: AgentStatusBusy}
	payload := ProgressPayload{
		TaskID:   "task-1",
		Progress: 50,
		Status:   "running",
		Message:  "Processing...",
	}

	msg := NewTaskProgress("tenant-1", source, payload)

	if msg.Type != MsgTypeTaskProgress {
		t.Errorf("expected type %s, got %s", MsgTypeTaskProgress, msg.Type)
	}
	if msg.Payload.Progress != 50 {
		t.Errorf("expected progress %d, got %d", 50, msg.Payload.Progress)
	}
	if msg.Payload.TaskID != "task-1" {
		t.Errorf("expected task ID %s, got %s", "task-1", msg.Payload.TaskID)
	}
}

func TestNewTaskComplete(t *testing.T) {
	source := AgentInfo{ID: "worker-1", Name: "Worker1", Role: "worker", Status: AgentStatusIdle}
	payload := ResultPayload{
		TaskID:   "task-1",
		Success:  true,
		Result:   map[string]interface{}{"output": "done"},
		Duration: 1000,
	}

	msg := NewTaskComplete("tenant-1", source, payload)

	if msg.Type != MsgTypeTaskComplete {
		t.Errorf("expected type %s, got %s", MsgTypeTaskComplete, msg.Type)
	}
	if !msg.Payload.Success {
		t.Error("expected success to be true")
	}
	if msg.Payload.TaskID != "task-1" {
		t.Errorf("expected task ID %s, got %s", "task-1", msg.Payload.TaskID)
	}
}

func TestNewTaskFail(t *testing.T) {
	source := AgentInfo{ID: "worker-1", Name: "Worker1", Role: "worker", Status: AgentStatusIdle}
	payload := ErrorPayload{
		TaskID:    "task-1",
		Error:     "Task failed",
		Code:      500,
		Retriable: true,
	}

	msg := NewTaskFail("tenant-1", source, payload)

	if msg.Type != MsgTypeTaskFail {
		t.Errorf("expected type %s, got %s", MsgTypeTaskFail, msg.Type)
	}
	if msg.Payload.Error != "Task failed" {
		t.Errorf("expected error %s, got %s", "Task failed", msg.Payload.Error)
	}
	if !msg.Payload.Retriable {
		t.Error("expected retriable to be true")
	}
}

func TestNewRegister(t *testing.T) {
	source := AgentInfo{ID: "agent-1", Name: "NewAgent", Role: "worker", Status: AgentStatusIdle}
	payload := RegisterPayload{
		Agent:        source,
		Capabilities: []string{"browser", "api"},
		Version:      "1.0.0",
	}

	msg := NewRegister("tenant-1", source, payload)

	if msg.Type != MsgTypeRegister {
		t.Errorf("expected type %s, got %s", MsgTypeRegister, msg.Type)
	}
	if len(msg.Payload.Capabilities) != 2 {
		t.Errorf("expected 2 capabilities, got %d", len(msg.Payload.Capabilities))
	}
	if msg.Payload.Version != "1.0.0" {
		t.Errorf("expected version %s, got %s", "1.0.0", msg.Payload.Version)
	}
}

func TestNewHeartbeat(t *testing.T) {
	source := AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusBusy}
	payload := HeartbeatPayload{
		Status:      AgentStatusBusy,
		Load:        75,
		ActiveTasks: []string{"task-1", "task-2"},
	}

	msg := NewHeartbeat("tenant-1", source, payload)

	if msg.Type != MsgTypeHeartbeat {
		t.Errorf("expected type %s, got %s", MsgTypeHeartbeat, msg.Type)
	}
	if msg.Payload.Status != AgentStatusBusy {
		t.Errorf("expected status %s, got %s", AgentStatusBusy, msg.Payload.Status)
	}
	if msg.Payload.Load != 75 {
		t.Errorf("expected load %d, got %d", 75, msg.Payload.Load)
	}
	if len(msg.Payload.ActiveTasks) != 2 {
		t.Errorf("expected 2 active tasks, got %d", len(msg.Payload.ActiveTasks))
	}
}

func TestNewStatusUpdate(t *testing.T) {
	source := AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle}
	payload := StatusPayload{
		Status:   AgentStatusOffline,
		Reason:   "Shutdown",
		Metadata: map[string]interface{}{"reason": "maintenance"},
	}

	msg := NewStatusUpdate("tenant-1", source, payload)

	if msg.Type != MsgTypeStatusUpdate {
		t.Errorf("expected type %s, got %s", MsgTypeStatusUpdate, msg.Type)
	}
	if msg.Payload.Status != AgentStatusOffline {
		t.Errorf("expected status %s, got %s", AgentStatusOffline, msg.Payload.Status)
	}
	if msg.Payload.Reason != "Shutdown" {
		t.Errorf("expected reason %s, got %s", "Shutdown", msg.Payload.Reason)
	}
}

func TestNewResponse(t *testing.T) {
	source := AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle}
	payload := ResponsePayload{
		RefID:   "msg-123",
		Success: true,
		Data:    map[string]interface{}{"result": "ok"},
	}

	msg := NewResponse("tenant-1", source, payload)

	if msg.Type != MsgTypeResponse {
		t.Errorf("expected type %s, got %s", MsgTypeResponse, msg.Type)
	}
	if msg.Payload.RefID != "msg-123" {
		t.Errorf("expected ref ID %s, got %s", "msg-123", msg.Payload.RefID)
	}
	if !msg.Payload.Success {
		t.Error("expected success to be true")
	}
}

// Serializer tests

func TestSerializerMarshalTaskAssign(t *testing.T) {
	source := AgentInfo{ID: "coordinator", Name: "Coordinator", Role: "coordinator", Status: AgentStatusIdle}
	target := AgentInfo{ID: "worker-1", Name: "Worker1", Role: "worker", Status: AgentStatusIdle}
	payload := TaskPayload{
		TaskID:      "task-1",
		Title:       "Test Task",
		Description: "Test task description",
		Priority:    PriorityHigh,
	}

	msg := NewTaskAssign("tenant-1", source, target, payload)
	serializer := NewSerializer()

	data, err := serializer.MarshalTaskAssign(msg)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty data")
	}

	// Verify it's valid JSON
	if !strings.Contains(string(data), `"type":"task_assign"`) {
		t.Error("expected type field in JSON")
	}
	if !strings.Contains(string(data), `"task_id":"task-1"`) {
		t.Error("expected task_id field in JSON")
	}
}

func TestSerializerUnmarshalTaskAssign(t *testing.T) {
	jsonData := `{
		"id": "msg-123",
		"type": "task_assign",
		"timestamp": "2024-01-01T00:00:00Z",
		"source": {"id": "coordinator", "name": "Coordinator", "role": "coordinator", "status": "idle"},
		"tenant_id": "tenant-1",
		"payload": {
			"task_id": "task-1",
			"title": "Test Task",
			"description": "Test task description",
			"priority": 10
		}
	}`

	serializer := NewSerializer()
	msg, err := serializer.UnmarshalTaskAssign([]byte(jsonData))
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if msg.ID != "msg-123" {
		t.Errorf("expected ID %s, got %s", "msg-123", msg.ID)
	}
	if msg.Type != MsgTypeTaskAssign {
		t.Errorf("expected type %s, got %s", MsgTypeTaskAssign, msg.Type)
	}
	if msg.Payload.TaskID != "task-1" {
		t.Errorf("expected task ID %s, got %s", "task-1", msg.Payload.TaskID)
	}
	if msg.Payload.Priority != PriorityHigh {
		t.Errorf("expected priority %d, got %d", PriorityHigh, msg.Payload.Priority)
	}
}

func TestSerializerRoundTrip(t *testing.T) {
	source := AgentInfo{ID: "worker-1", Name: "Worker1", Role: "worker", Status: AgentStatusBusy}
	payload := ProgressPayload{
		TaskID:   "task-1",
		Progress: 50,
		Status:   "running",
		Message:  "Processing...",
		Details:  map[string]interface{}{"step": 2},
	}

	msg := NewTaskProgress("tenant-1", source, payload)
	serializer := NewSerializer()

	data, err := serializer.MarshalTaskProgress(msg)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	msg2, err := serializer.UnmarshalTaskProgress(data)
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if msg2.ID != msg.ID {
		t.Errorf("expected ID %s, got %s", msg.ID, msg2.ID)
	}
	if msg2.Type != msg.Type {
		t.Errorf("expected type %s, got %s", msg.Type, msg2.Type)
	}
	if msg2.Payload.TaskID != msg.Payload.TaskID {
		t.Errorf("expected task ID %s, got %s", msg.Payload.TaskID, msg2.Payload.TaskID)
	}
	if msg2.Payload.Progress != msg.Payload.Progress {
		t.Errorf("expected progress %d, got %d", msg.Payload.Progress, msg2.Payload.Progress)
	}
}

func TestSerializerAllMessageTypes(t *testing.T) {
	serializer := NewSerializer()

	testCases := []struct {
		name      string
		msg       interface{}
		serialize func(interface{}) ([]byte, error)
	}{
		{
			name:      "TaskComplete",
			msg:       NewTaskComplete("tenant-1", AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle}, ResultPayload{TaskID: "task-1", Success: true}),
			serialize: func(m interface{}) ([]byte, error) { return serializer.MarshalTaskComplete(m.(TaskComplete)) },
		},
		{
			name:      "TaskFail",
			msg:       NewTaskFail("tenant-1", AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle}, ErrorPayload{TaskID: "task-1", Error: "failed"}),
			serialize: func(m interface{}) ([]byte, error) { return serializer.MarshalTaskFail(m.(TaskFail)) },
		},
		{
			name:      "Register",
			msg:       NewRegister("tenant-1", AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle}, RegisterPayload{Agent: AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle}, Capabilities: []string{"test"}}),
			serialize: func(m interface{}) ([]byte, error) { return serializer.MarshalRegister(m.(Register)) },
		},
		{
			name:      "Heartbeat",
			msg:       NewHeartbeat("tenant-1", AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle}, HeartbeatPayload{Status: AgentStatusIdle, Load: 50}),
			serialize: func(m interface{}) ([]byte, error) { return serializer.MarshalHeartbeat(m.(Heartbeat)) },
		},
		{
			name:      "StatusUpdate",
			msg:       NewStatusUpdate("tenant-1", AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle}, StatusPayload{Status: AgentStatusBusy}),
			serialize: func(m interface{}) ([]byte, error) { return serializer.MarshalStatusUpdate(m.(StatusUpdate)) },
		},
		{
			name:      "Response",
			msg:       NewResponse("tenant-1", AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle}, ResponsePayload{RefID: "ref-1", Success: true}),
			serialize: func(m interface{}) ([]byte, error) { return serializer.MarshalResponse(m.(Response)) },
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.serialize(tc.msg)
			if err != nil {
				t.Fatalf("failed to serialize: %v", err)
			}
			if len(data) == 0 {
				t.Error("expected non-empty data")
			}
		})
	}
}

// Router tests

func TestRouterSubscribe(t *testing.T) {
	router := NewRouter()
	called := false

	handler := func(msg map[string]interface{}) error {
		called = true
		return nil
	}

	router.Subscribe("test-topic", handler)
	router.Publish("test-topic", map[string]interface{}{"test": "data"})

	if !called {
		t.Error("expected handler to be called")
	}
}

func TestRouterUnsubscribe(t *testing.T) {
	router := NewRouter()
	callCount := 0

	handler := func(msg map[string]interface{}) error {
		callCount++
		return nil
	}

	router.Subscribe("test-topic", handler)
	router.Publish("test-topic", map[string]interface{}{"test": "data"})
	router.Unsubscribe("test-topic", handler)
	router.Publish("test-topic", map[string]interface{}{"test": "data"})

	if callCount != 1 {
		t.Errorf("expected call count 1, got %d", callCount)
	}
}

func TestRouterMultipleHandlers(t *testing.T) {
	router := NewRouter()
	count1 := 0
	count2 := 0

	handler1 := func(msg map[string]interface{}) error {
		count1++
		return nil
	}
	handler2 := func(msg map[string]interface{}) error {
		count2++
		return nil
	}

	router.Subscribe("test-topic", handler1)
	router.Subscribe("test-topic", handler2)
	router.Publish("test-topic", map[string]interface{}{"test": "data"})

	if count1 != 1 {
		t.Errorf("expected count1 = 1, got %d", count1)
	}
	if count2 != 1 {
		t.Errorf("expected count2 = 1, got %d", count2)
	}
}

func TestRouterRegisterAgent(t *testing.T) {
	router := NewRouter()
	agent := AgentInfo{
		ID:     "agent-1",
		Name:   "TestAgent",
		Role:   "worker",
		Status: AgentStatusIdle,
	}

	router.RegisterAgent(agent)

	retrieved, ok := router.GetAgent("agent-1")
	if !ok {
		t.Error("expected agent to be found")
	}
	if retrieved.ID != "agent-1" {
		t.Errorf("expected agent ID %s, got %s", "agent-1", retrieved.ID)
	}
}

func TestRouterUnregisterAgent(t *testing.T) {
	router := NewRouter()
	agent := AgentInfo{ID: "agent-1", Name: "TestAgent", Role: "worker", Status: AgentStatusIdle}

	router.RegisterAgent(agent)
	router.UnregisterAgent("agent-1")

	_, ok := router.GetAgent("agent-1")
	if ok {
		t.Error("expected agent to be not found after unregister")
	}
}

func TestRouterListAgents(t *testing.T) {
	router := NewRouter()
	router.RegisterAgent(AgentInfo{ID: "agent-1", Name: "Agent1", Role: "worker", Status: AgentStatusIdle})
	router.RegisterAgent(AgentInfo{ID: "agent-2", Name: "Agent2", Role: "coordinator", Status: AgentStatusBusy})

	agents := router.ListAgents()
	if len(agents) != 2 {
		t.Errorf("expected 2 agents, got %d", len(agents))
	}
}

func TestRouterPublishToAgent(t *testing.T) {
	router := NewRouter()
	called := false

	router.Subscribe("agent:worker-1", func(msg map[string]interface{}) error {
		called = true
		return nil
	})

	router.PublishToAgent("worker-1", map[string]interface{}{"test": "data"})

	if !called {
		t.Error("expected handler to be called")
	}
}

func TestRouterTenantSubscription(t *testing.T) {
	router := NewRouter()
	called := false

	router.SubscribeTenant("tenant-1", "task:assign")
	router.Subscribe("task:assign", func(msg map[string]interface{}) error {
		called = true
		return nil
	})

	router.PublishToTenant("tenant-1", map[string]interface{}{"test": "data"})

	if !called {
		t.Error("expected handler to be called for tenant")
	}
}

func TestRouterBroadcast(t *testing.T) {
	router := NewRouter()
	count := 0

	router.Subscribe("topic1", func(msg map[string]interface{}) error {
		count++
		return nil
	})
	router.Subscribe("topic2", func(msg map[string]interface{}) error {
		count++
		return nil
	})

	router.Broadcast(map[string]interface{}{"test": "data"})

	if count != 2 {
		t.Errorf("expected count 2, got %d", count)
	}
}

func TestRouterNoHandlerError(t *testing.T) {
	router := NewRouter()

	err := router.Publish("nonexistent-topic", map[string]interface{}{"test": "data"})
	if err == nil {
		t.Error("expected error for nonexistent topic")
	}
}

func TestGetTopicForMessageType(t *testing.T) {
	testCases := []struct {
		msgType  string
		expected string
	}{
		{MsgTypeTaskAssign, TopicTaskAssign},
		{MsgTypeTaskProgress, TopicTaskProgress},
		{MsgTypeTaskComplete, TopicTaskComplete},
		{MsgTypeTaskFail, TopicTaskFail},
		{MsgTypeHeartbeat, TopicHeartbeat},
		{MsgTypeRegister, TopicRegister},
		{MsgTypeStatusUpdate, TopicStatusUpdate},
		{"unknown_type", TopicBroadcast},
	}

	for _, tc := range testCases {
		result := GetTopicForMessageType(tc.msgType)
		if result != tc.expected {
			t.Errorf("expected topic %s for msgType %s, got %s", tc.expected, tc.msgType, result)
		}
	}
}

func TestHandlerForMessageType(t *testing.T) {
	router := NewRouter()
	callCount := 0

	handler := HandlerForMessageType("task_assign", func(msg map[string]interface{}) error {
		callCount++
		return nil
	})

	router.Subscribe("test", handler)

	// Should match
	handler(map[string]interface{}{"type": "task_assign", "data": "test"})
	// Should not match
	handler(map[string]interface{}{"type": "task_progress", "data": "test"})

	if callCount != 1 {
		t.Errorf("expected call count 1, got %d", callCount)
	}
}

func TestMessageTypes(t *testing.T) {
	// Verify message type constants
	if MsgTypeTaskAssign != "task_assign" {
		t.Errorf("unexpected MsgTypeTaskAssign: %s", MsgTypeTaskAssign)
	}
	if MsgTypeTaskProgress != "task_progress" {
		t.Errorf("unexpected MsgTypeTaskProgress: %s", MsgTypeTaskProgress)
	}
	if MsgTypeTaskComplete != "task_complete" {
		t.Errorf("unexpected MsgTypeTaskComplete: %s", MsgTypeTaskComplete)
	}
	if MsgTypeTaskFail != "task_fail" {
		t.Errorf("unexpected MsgTypeTaskFail: %s", MsgTypeTaskFail)
	}
	if MsgTypeHeartbeat != "heartbeat" {
		t.Errorf("unexpected MsgTypeHeartbeat: %s", MsgTypeHeartbeat)
	}
	if MsgTypeRegister != "register" {
		t.Errorf("unexpected MsgTypeRegister: %s", MsgTypeRegister)
	}
	if MsgTypeStatusUpdate != "status_update" {
		t.Errorf("unexpected MsgTypeStatusUpdate: %s", MsgTypeStatusUpdate)
	}
}

func TestAgentStatus(t *testing.T) {
	// Verify agent status constants
	if AgentStatusIdle != "idle" {
		t.Errorf("unexpected AgentStatusIdle: %s", AgentStatusIdle)
	}
	if AgentStatusBusy != "busy" {
		t.Errorf("unexpected AgentStatusBusy: %s", AgentStatusBusy)
	}
	if AgentStatusOffline != "offline" {
		t.Errorf("unexpected AgentStatusOffline: %s", AgentStatusOffline)
	}
}

func TestPriority(t *testing.T) {
	// Verify priority constants
	if PriorityLow != 1 {
		t.Errorf("unexpected PriorityLow: %d", PriorityLow)
	}
	if PriorityNormal != 5 {
		t.Errorf("unexpected PriorityNormal: %d", PriorityNormal)
	}
	if PriorityHigh != 10 {
		t.Errorf("unexpected PriorityHigh: %d", PriorityHigh)
	}
	if PriorityCritical != 20 {
		t.Errorf("unexpected PriorityCritical: %d", PriorityCritical)
	}
}

// Benchmark tests

func BenchmarkSerializerMarshal(b *testing.B) {
	source := AgentInfo{ID: "worker-1", Name: "Worker1", Role: "worker", Status: AgentStatusBusy}
	payload := ProgressPayload{
		TaskID:   "task-1",
		Progress: 50,
		Status:   "running",
		Message:  "Processing...",
	}
	msg := NewTaskProgress("tenant-1", source, payload)
	serializer := NewSerializer()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		serializer.MarshalTaskProgress(msg)
	}
}

func BenchmarkSerializerUnmarshal(b *testing.B) {
	jsonData := `{"id":"msg-123","type":"task_progress","timestamp":"2024-01-01T00:00:00Z","source":{"id":"worker-1","name":"Worker1","role":"worker","status":"busy"},"tenant_id":"tenant-1","payload":{"task_id":"task-1","progress":50,"status":"running","message":"Processing..."}}`
	serializer := NewSerializer()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		serializer.UnmarshalTaskProgress([]byte(jsonData))
	}
}

func BenchmarkRouterPublish(b *testing.B) {
	router := NewRouter()
	router.Subscribe("test-topic", func(msg map[string]interface{}) error {
		return nil
	})
	msg := map[string]interface{}{"type": "test", "data": "benchmark"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		router.Publish("test-topic", msg)
	}
}

// Ensure time package is used to avoid unused import
var _ = time.Now
